package app.nammatn.feature.xaccountability

import androidx.annotation.StringRes
import app.nammatn.R
import app.nammatn.data.generated.XPost
import app.nammatn.data.generated.XStage
import app.nammatn.data.generated.XTracker
import java.net.URLEncoder
import java.text.Normalizer
import java.time.Instant
import java.time.OffsetDateTime

/**
 * Pure (JVM-testable) rules of the X accountability tracker, ported from the web
 * reference `src/app/shared/issues/issue-x-tracker.component.ts`. See
 * `docs/x-accountability-native-spec.md` for the contract both native apps follow.
 */
object XLogic {

    /** X's post budget, and the fixed weight of a t.co-wrapped link. */
    const val LIMIT = 280
    const val LINK_WEIGHT = 23

    /** Debounce before re-rendering the share image after a chip edit. */
    const val RERENDER_DEBOUNCE_MS = 400L

    /** Longest the reporter's link-preview card upload may block posting. */
    const val CARD_UPLOAD_TIMEOUT_MS = 8_000L

    /** Categories the server never prepares for X (mirrors report-issue.component.ts). */
    val EXCLUDED_CATEGORIES = setOf("women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying")

    private val HANDLE = Regex("^[A-Za-z0-9_]{1,15}$")

    /**
     * X's weighted length: NFC-normalise, then count Unicode code points (not
     * grapheme clusters or UTF-16 units). Code points ≤ U+10FF and a few
     * punctuation ranges weigh 1; everything else (emoji, CJK…) weighs 2.
     * Tamil (U+0B80–U+0BFF) therefore weighs 1 per code point.
     */
    fun weightedLength(text: String): Int =
        Normalizer.normalize(text, Normalizer.Form.NFC).codePoints().map { c ->
            if (c <= 0x10FF || c in 0x2000..0x200D || c in 0x2010..0x201F || c in 0x2032..0x2037) 1 else 2
        }.sum()

    /** The counter shown under the composer: text + one space + the 23-weight link. */
    fun postWeight(text: String): Int = weightedLength(text.trim()) + 1 + LINK_WEIGHT

    fun isOverLimit(text: String): Boolean = postWeight(text) > LIMIT

    private fun mentionRegex(handle: String, leadingSpace: Boolean) = Regex(
        (if (leadingSpace) "\\s*" else "") + "@" + Regex.escape(handle) + "(?![A-Za-z0-9_])",
        RegexOption.IGNORE_CASE,
    )

    /**
     * Inserts `@handle` right after the end of the last existing tag found in [text]
     * (case-insensitive), separated by a space; with no tag found, appends
     * `" @handle"` to the right-trimmed text.
     */
    fun insertMention(text: String, handle: String, existing: List<String>): String {
        var pos = -1
        for (e in existing) {
            val m = mentionRegex(e, leadingSpace = false).find(text) ?: continue
            pos = maxOf(pos, m.range.last + 1)
        }
        val tok = "@$handle"
        return if (pos >= 0) text.substring(0, pos) + " " + tok + text.substring(pos) else "${text.trimEnd()} $tok"
    }

    /** Removes the first `\s*@handle` (not followed by a handle character) from [text]. */
    fun removeMention(text: String, handle: String): String =
        mentionRegex(handle, leadingSpace = true).replaceFirst(text, "")

    /** Strips a leading `@` and surrounding whitespace from a typed handle. */
    fun normalizeHandle(input: String): String = input.trim().removePrefix("@")

    fun isValidHandle(handle: String): Boolean = HANDLE.matches(handle)

    /** Percent-encodes one query value (spaces as %20, never `+`). */
    fun encodeQueryValue(value: String): String =
        URLEncoder.encode(value, "UTF-8").replace("+", "%20")

    /**
     * X web-intent URL built from the citizen's *edited* text (never `draft.intentUrl`).
     * The X app handles it when installed, the browser otherwise.
     */
    fun intentUrl(text: String, url: String, inReplyTo: String?): String = buildString {
        append("https://x.com/intent/post?text=").append(encodeQueryValue(text.trim()))
        append("&url=").append(encodeQueryValue(url))
        inReplyTo?.takeIf { it.isNotBlank() }?.let { append("&in_reply_to=").append(encodeQueryValue(it)) }
    }

    /** "Post on X with image" / share-sheet text: the post, then the link on its own line. */
    fun shareText(text: String, url: String): String = "${text.trim()}\n$url"

    /** "Copy text": the post and the link separated by a space. */
    fun copyText(text: String, url: String): String = "${text.trim()} $url"

    /** Parses the backend's RFC 3339 timestamps; null when unparseable. */
    fun parseInstant(value: String?): Instant? {
        if (value.isNullOrBlank()) return null
        return runCatching { OffsetDateTime.parse(value).toInstant() }.getOrNull()
            ?: runCatching { Instant.parse(value) }.getOrNull()
    }

    enum class StageRowState { Posted, DueNow, Skipped, Day0, Date }

    /** A past step that was never posted because a later one came due. */
    fun isSkipped(t: XTracker, st: XStage, now: Instant): Boolean {
        val due = parseInstant(st.dueAt) ?: return false
        return !st.posted && t.dueStage != st.stage && st.days > 0 && due.isBefore(now)
    }

    /** The first state that applies to an escalation row (spec §2.2). */
    fun stageRowState(t: XTracker, st: XStage, now: Instant): StageRowState = when {
        st.posted -> StageRowState.Posted
        t.dueStage == st.stage -> StageRowState.DueNow
        isSkipped(t, st, now) -> StageRowState.Skipped
        st.days == 0 -> StageRowState.Day0
        else -> StageRowState.Date
    }

    /** Whether a post for [stage] has been linked. */
    fun posted(t: XTracker, stage: String): Boolean = t.posts.any { it.stage == stage }

    /** Escalation stage the share card shows (matches the server's link version). */
    fun cardStage(t: XTracker): String =
        t.dueStage?.takeIf { it.isNotEmpty() } ?: if (t.resolved) "resolution" else "initial"

    /** Whether the reporter must refresh the link-preview card for the current stage. */
    fun needsCardUpload(t: XTracker): Boolean = t.isReporter && t.cardStage != cardStage(t)

    enum class StepState { Done, Now, Next }

    /** Ladder steps drawn on the share card (stage keys; labels are resolved by the UI). */
    fun cardSteps(t: XTracker): List<Pair<String, StepState>> {
        val stage = cardStage(t)
        val steps = t.stages.map { st ->
            st.stage to when {
                st.stage == stage -> StepState.Now
                st.posted -> StepState.Done
                else -> StepState.Next
            }
        }
        return if (t.resolved) steps + ("resolution" to StepState.Now) else steps
    }

    enum class ComposeTitle { Supporter, Initial, Resolution, Escalate }

    fun composeTitle(t: XTracker): ComposeTitle = when {
        !t.isReporter -> ComposeTitle.Supporter
        t.draft?.stage == "initial" -> ComposeTitle.Initial
        t.draft?.stage == "resolution" -> ComposeTitle.Resolution
        else -> ComposeTitle.Escalate
    }

    /** Posts + official responses, oldest first. */
    fun timeline(t: XTracker): List<XPost> = (t.posts + t.responses).sortedBy { it.recordedAt }

    /** Path segment for DELETE /issues/{id}/x/{kind}/{itemId}. */
    fun removeKind(p: XPost): String = if (p.stage == "response") "responses" else "posts"

    /** Moderation flag target type for a timeline item. */
    fun flagTargetType(p: XPost): String = if (p.stage == "response") "x_response" else "x_post"

    /** Mirrors the server's X eligibility for the post-report invite (spec §8). */
    fun isShareable(isPublic: Boolean, categorySlug: String?): Boolean =
        isPublic && (categorySlug ?: "") !in EXCLUDED_CATEGORIES

    @StringRes
    fun stageLabelRes(stage: String): Int? = when (stage) {
        "initial" -> R.string.x_stage_initial
        "followup" -> R.string.x_stage_followup
        "escalation_minister" -> R.string.x_stage_minister
        "escalation_cm" -> R.string.x_stage_cm
        "resolution" -> R.string.x_stage_resolution
        "supporter" -> R.string.x_stage_supporter
        "response" -> R.string.x_stage_response
        else -> null
    }

    @StringRes
    fun roleLabelRes(role: String): Int? = when (role) {
        "institution" -> R.string.x_role_institution
        "district" -> R.string.x_role_district
        "mla" -> R.string.x_role_mla
        "minister" -> R.string.x_stage_minister
        "chief_minister" -> R.string.x_role_chief_minister
        "cm_office" -> R.string.x_stage_cm
        else -> null
    }

    /** Stable API error code → message; anything unknown gets the generic text. */
    @StringRes
    fun errorRes(code: String?): Int = when (code) {
        "x_post_not_found" -> R.string.x_err_post_not_found
        "x_bad_link" -> R.string.x_err_bad_link
        "x_unavailable" -> R.string.x_err_unavailable
        "x_duplicate" -> R.string.x_err_duplicate
        "x_ineligible" -> R.string.x_err_ineligible
        "x_forbidden" -> R.string.x_err_forbidden
        "x_unrelated" -> R.string.x_err_unrelated
        "x_not_official" -> R.string.x_err_not_official
        "x_no_thread" -> R.string.x_err_no_thread
        "x_wrong_author" -> R.string.x_err_wrong_author
        "x_stage_unavailable" -> R.string.x_err_stage_unavailable
        "x_bad_handle" -> R.string.x_err_bad_handle
        "x_bad_suggestion" -> R.string.x_err_bad_suggestion
        "x_unknown_tag" -> R.string.x_err_unknown_tag
        "x_duplicate_report" -> R.string.x_err_duplicate_report
        "x_too_many_reports" -> R.string.x_err_too_many_reports
        else -> R.string.x_err_generic
    }
}

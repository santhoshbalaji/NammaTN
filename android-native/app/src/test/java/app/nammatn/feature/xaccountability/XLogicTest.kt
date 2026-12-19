package app.nammatn.feature.xaccountability

import app.nammatn.R
import app.nammatn.core.di.DeepLinkTarget
import app.nammatn.core.di.DeepLinks
import app.nammatn.data.generated.XDraft
import app.nammatn.data.generated.XPost
import app.nammatn.data.generated.XStage
import app.nammatn.data.generated.XTracker
import app.nammatn.feature.xaccountability.XLogic.StageRowState
import app.nammatn.feature.xaccountability.XLogic.StepState
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant

class XLogicTest {

    // ── Weighted counter (spec §3 test vectors, = web xWeightedLength) ──────

    @Test
    fun weightedLengthMatchesWebVectors() {
        assertEquals(5, XLogic.weightedLength("hello"))
        assertEquals(7, XLogic.weightedLength("வணக்கம்"))
        assertEquals(2, XLogic.weightedLength("🙂"))
        assertEquals(3, XLogic.weightedLength("a—b"))
    }

    @Test
    fun weightedLengthNormalisesToNfc() {
        // "é" as e + combining acute is one code point after NFC.
        assertEquals(1, XLogic.weightedLength("é"))
    }

    @Test
    fun postWeightAddsSpaceAndLinkAndTrims() {
        assertEquals(5 + 1 + 23, XLogic.postWeight("  hello \n"))
        assertFalse(XLogic.isOverLimit("a".repeat(256)))
        assertTrue(XLogic.isOverLimit("a".repeat(257)))
    }

    // ── Tag editing ─────────────────────────────────────────────────────────

    @Test
    fun insertMentionGoesAfterLastExistingTag() {
        val text = "Pothole on Main Rd @GCC_Official @MLA_Perambur please fix. #NammaTN"
        assertEquals(
            "Pothole on Main Rd @GCC_Official @MLA_Perambur @new_one please fix. #NammaTN",
            XLogic.insertMention(text, "new_one", listOf("gcc_official", "mla_perambur")),
        )
    }

    @Test
    fun insertMentionAppendsWhenNoTagFound() {
        assertEquals("Fix this @abc", XLogic.insertMention("Fix this  \n", "abc", listOf("missing")))
        // A prefix of a longer handle is not a match.
        assertEquals("Hi @abcd @abc", XLogic.insertMention("Hi @abcd", "abc", listOf("ab")))
    }

    @Test
    fun removeMentionDropsFirstCaseInsensitiveMatchOnly() {
        assertEquals("Fix @abcd now @ABC", XLogic.removeMention("Fix @abc @abcd now @ABC", "ABC"))
        assertEquals("Fix now", XLogic.removeMention("Fix now", "abc"))
    }

    @Test
    fun handleValidation() {
        assertEquals("gcc_chennai", XLogic.normalizeHandle("  @gcc_chennai "))
        assertTrue(XLogic.isValidHandle("a"))
        assertTrue(XLogic.isValidHandle("A_b9".padEnd(15, 'x')))
        assertFalse(XLogic.isValidHandle("x".repeat(16)))
        assertFalse(XLogic.isValidHandle("bad-handle"))
        assertFalse(XLogic.isValidHandle(""))
    }

    // ── Intent URL ──────────────────────────────────────────────────────────

    @Test
    fun intentUrlEncodesEditedTextWithPercent20() {
        val url = XLogic.intentUrl("  Fix it @GCC & now + வணக்கம் ", "https://nammatn.in/i/42?s=initial", null)
        assertEquals(
            "https://x.com/intent/post?text=Fix%20it%20%40GCC%20%26%20now%20%2B%20" +
                "%E0%AE%B5%E0%AE%A3%E0%AE%95%E0%AF%8D%E0%AE%95%E0%AE%AE%E0%AF%8D" +
                "&url=https%3A%2F%2Fnammatn.in%2Fi%2F42%3Fs%3Dinitial",
            url,
        )
    }

    @Test
    fun intentUrlAddsReplyTarget() {
        assertTrue(XLogic.intentUrl("t", "u", "1789").endsWith("&in_reply_to=1789"))
        assertFalse(XLogic.intentUrl("t", "u", " ").contains("in_reply_to"))
    }

    @Test
    fun shareAndCopyText() {
        assertEquals("Hello\nhttps://nammatn.in/i/1", XLogic.shareText(" Hello ", "https://nammatn.in/i/1"))
        assertEquals("Hello https://nammatn.in/i/1", XLogic.copyText(" Hello ", "https://nammatn.in/i/1"))
    }

    // ── Escalation steps ────────────────────────────────────────────────────

    private val now = Instant.parse("2026-11-04T12:00:00Z")

    private fun stage(name: String, days: Int, dueAt: String, posted: Boolean = false) = XStage(name, days, dueAt, posted)

    private fun tracker(
        stages: List<XStage> = emptyList(),
        dueStage: String? = null,
        resolved: Boolean = false,
        isReporter: Boolean = true,
        cardStage: String? = null,
        posts: List<XPost> = emptyList(),
        responses: List<XPost> = emptyList(),
        draft: XDraft? = null,
    ) = XTracker(
        issueId = 1, eligible = true, resolved = resolved, ageDays = 20, isReporter = isReporter,
        dueStage = dueStage, stages = stages, draft = draft, missing = emptyList(), authorities = emptyList(), posts = posts,
        responses = responses, hashtag = "#NammaTN", cardStage = cardStage,
    )

    @Test
    fun stageRowStatesFollowSpecOrder() {
        val initial = stage("initial", 0, "2026-10-15T10:00:00Z", posted = true)
        val followup = stage("followup", 7, "2026-10-22T10:00:00+05:30")
        val minister = stage("escalation_minister", 14, "2026-10-29T10:00:00Z")
        val cm = stage("escalation_cm", 30, "2026-11-14T10:00:00Z")
        val notPostedDay0 = stage("initial", 0, "2026-10-15T10:00:00Z")
        val t = tracker(listOf(initial, followup, minister, cm), dueStage = "escalation_minister")
        assertEquals(StageRowState.Posted, XLogic.stageRowState(t, initial, now))
        assertEquals(StageRowState.Skipped, XLogic.stageRowState(t, followup, now))
        assertEquals(StageRowState.DueNow, XLogic.stageRowState(t, minister, now))
        assertEquals(StageRowState.Date, XLogic.stageRowState(t, cm, now))
        assertEquals(StageRowState.Day0, XLogic.stageRowState(t, notPostedDay0, now))
    }

    @Test
    fun cardStageFallsBackToResolutionOrInitial() {
        assertEquals("escalation_cm", XLogic.cardStage(tracker(dueStage = "escalation_cm")))
        assertEquals("resolution", XLogic.cardStage(tracker(dueStage = "", resolved = true)))
        assertEquals("initial", XLogic.cardStage(tracker()))
    }

    @Test
    fun cardUploadOnlyForReporterWhenStageMoved() {
        assertTrue(XLogic.needsCardUpload(tracker(dueStage = "followup", cardStage = "initial")))
        assertFalse(XLogic.needsCardUpload(tracker(dueStage = "followup", cardStage = "followup")))
        assertFalse(XLogic.needsCardUpload(tracker(dueStage = "followup", isReporter = false)))
    }

    @Test
    fun cardStepsMarkNowDoneNextAndResolved() {
        val t = tracker(
            stages = listOf(
                stage("initial", 0, "2026-10-15T10:00:00Z", posted = true),
                stage("followup", 7, "2026-10-22T10:00:00Z"),
                stage("escalation_minister", 14, "2026-10-29T10:00:00Z"),
            ),
            dueStage = "followup",
            resolved = true,
        )
        assertEquals(
            listOf(
                "initial" to StepState.Done,
                "followup" to StepState.Now,
                "escalation_minister" to StepState.Next,
                "resolution" to StepState.Now,
            ),
            XLogic.cardSteps(t),
        )
    }

    private fun post(id: Int, stage: String, at: String) = XPost(
        id = id, postId = "p$id", url = "https://x.com/a/status/$id", stage = stage, authorHandle = "a",
        authorName = "A", text = "t", mentions = emptyList(), byReporter = false, official = stage == "response",
        recordedAt = at, canRemove = false,
    )

    @Test
    fun timelineMergesAndSortsAscending() {
        val t = tracker(
            posts = listOf(post(1, "initial", "2026-10-15T10:00:00Z"), post(3, "followup", "2026-10-23T10:00:00Z")),
            responses = listOf(post(2, "response", "2026-10-20T10:00:00Z")),
        )
        assertEquals(listOf(1, 2, 3), XLogic.timeline(t).map { it.id })
        val response = XLogic.timeline(t)[1]
        assertEquals("responses", XLogic.removeKind(response))
        assertEquals("x_response", XLogic.flagTargetType(response))
        assertEquals("posts", XLogic.removeKind(XLogic.timeline(t)[0]))
        assertEquals("x_post", XLogic.flagTargetType(XLogic.timeline(t)[0]))
    }

    @Test
    fun composeTitleByRoleAndStage() {
        fun draft(stage: String) = XDraft(stage, "t", "u", emptyList(), null, "i", 1, emptyList())
        assertEquals(XLogic.ComposeTitle.Supporter, XLogic.composeTitle(tracker(isReporter = false, draft = draft("supporter"))))
        assertEquals(XLogic.ComposeTitle.Initial, XLogic.composeTitle(tracker(draft = draft("initial"))))
        assertEquals(XLogic.ComposeTitle.Resolution, XLogic.composeTitle(tracker(draft = draft("resolution"))))
        assertEquals(XLogic.ComposeTitle.Escalate, XLogic.composeTitle(tracker(draft = draft("escalation_cm"))))
    }

    // ── Errors, eligibility, labels ─────────────────────────────────────────

    @Test
    fun errorCodesMapToMessagesWithGenericFallback() {
        assertEquals(R.string.x_err_post_not_found, XLogic.errorRes("x_post_not_found"))
        assertEquals(R.string.x_err_wrong_author, XLogic.errorRes("x_wrong_author"))
        assertEquals(R.string.x_err_too_many_reports, XLogic.errorRes("x_too_many_reports"))
        assertEquals(R.string.x_err_generic, XLogic.errorRes("something_else"))
        assertEquals(R.string.x_err_generic, XLogic.errorRes(null))
    }

    @Test
    fun shareableExcludesPrivateAndSensitiveCategories() {
        assertTrue(XLogic.isShareable(true, "roads-potholes"))
        assertTrue(XLogic.isShareable(true, null))
        assertFalse(XLogic.isShareable(false, "roads-potholes"))
        for (slug in listOf("women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying")) {
            assertFalse(XLogic.isShareable(true, slug))
        }
    }

    @Test
    fun stageAndRoleLabels() {
        assertEquals(R.string.x_stage_followup, XLogic.stageLabelRes("followup"))
        assertEquals(R.string.x_stage_cm, XLogic.roleLabelRes("cm_office"))
        assertEquals(R.string.x_stage_minister, XLogic.roleLabelRes("minister"))
        assertNull(XLogic.stageLabelRes("unknown"))
    }

    @Test
    fun displayUrlDropsSchemeAndQuery() {
        assertEquals("nammatn.in/i/42", ShareCardRenderer.displayUrl("https://nammatn.in/i/42?s=followup"))
    }

    // ── Deep links / notifications aimed at the X section ──────────────────

    @Test
    fun xAnchorAndNotificationTypesOpenTheXSection() {
        assertEquals(DeepLinkTarget.Issue(42, "x"), DeepLinks.parse("https://nammatn.in/issues/42#x"))
        assertEquals(DeepLinkTarget.Issue(42), DeepLinks.parse("https://nammatn.in/issues/42#comments"))
        assertEquals("x", DeepLinks.sectionForNotificationType("x_escalation_due"))
        assertEquals("x", DeepLinks.sectionForNotificationType("x_official_response"))
        assertNull(DeepLinks.sectionForNotificationType("report_verified"))
        assertEquals(
            DeepLinkTarget.Issue(7, "x"),
            DeepLinks.resolve(null) { mapOf("issueId" to "7", "type" to "x_official_response")[it] },
        )
    }
}

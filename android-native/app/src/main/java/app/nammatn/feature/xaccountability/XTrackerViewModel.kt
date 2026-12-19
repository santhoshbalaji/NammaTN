package app.nammatn.feature.xaccountability

import android.content.Context
import android.graphics.Bitmap
import android.graphics.Typeface
import androidx.annotation.StringRes
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.R
import app.nammatn.core.di.AppContainer
import app.nammatn.core.network.ApiError
import app.nammatn.data.generated.XHandleSuggestion
import app.nammatn.data.generated.XPost
import app.nammatn.data.generated.XRecipient
import app.nammatn.data.generated.XTracker
import coil3.BitmapImage
import coil3.SingletonImageLoader
import coil3.request.ImageRequest
import coil3.request.SuccessResult
import coil3.request.allowHardware
import coil3.toBitmap
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File

/** An editable tag chip: a researched recipient, or a handle the citizen added. */
data class XTag(
    val handle: String,
    val role: String,
    val label: String,
    val sourceUrl: String?,
    val custom: Boolean,
)

/** The inline "suggest / report a handle" form (spec §6). [office] is `role|label`. */
data class XFeedbackForm(
    val kind: String,
    val currentHandle: String? = null,
    val office: String = "other|",
    val other: String = "",
    val handle: String = "",
    val source: String = "",
    val note: String = "",
) {
    val isOther: Boolean get() = office.startsWith("other|")
}

/** Localised copy + theme the share images need (resolved by the composable). */
data class XCardInputs(
    val issueId: Int,
    val title: String,
    val description: String?,
    val categoryName: String?,
    val statusLabel: String?,
    val statusColor: Int,
    val place: String?,
    val photoUrl: String?,
    val lang: String,
    val palette: ShareCardPalette,
    val strings: ShareCardStrings,
    val stageLabels: Map<String, String>,
    val day: String,
    val headlineInitial: String,
    val stillUnresolved: String,
    val escalatedMinister: String,
    val escalatedCm: String,
    val resolved: String,
)

/**
 * State + actions of the "Hold officials accountable on X" section (spec §1–§7).
 * Uses Compose snapshot state so text fields bind directly without cursor jumps.
 * NammaTN never posts: the citizen posts from their own account via X's composer,
 * then pastes the link back.
 */
class XTrackerViewModel(
    private val container: AppContainer,
    private val issueId: Int,
) : ViewModel() {

    private val service get() = container.xAccountabilityService

    var tracker by mutableStateOf<XTracker?>(null)
        private set
    var text by mutableStateOf("")
    var tags by mutableStateOf<List<XTag>>(emptyList())
        private set
    var newTag by mutableStateOf("")
    var tagError by mutableStateOf<Int?>(null)
        private set
    var lastCustom by mutableStateOf("")
        private set
    var feedback by mutableStateOf<XFeedbackForm?>(null)
    var busy by mutableStateOf(false)
        private set
    var error by mutableStateOf<Int?>(null)
        private set
    var notice by mutableStateOf<Int?>(null)
        private set
    var copied by mutableStateOf(false)
        private set
    var opened by mutableStateOf(false)
        private set
    var postUrl by mutableStateOf("")
    var responseUrl by mutableStateOf("")

    /** Portrait PNG (in the share cache) attached by "Post on X with image". */
    var imageFile by mutableStateOf<File?>(null)
        private set
    var imagePreview by mutableStateOf<ImageBitmap?>(null)
        private set

    /** False while the reporter's link-preview card uploads (≤ 8 s). */
    var cardReady by mutableStateOf(true)
        private set

    /** Timeline item being reported via the moderation sheet. */
    var flagTarget by mutableStateOf<XPost?>(null)
    var flagBusy by mutableStateOf(false)
        private set

    /** Bumped on each chip edit so the composable re-renders (debounced). */
    var tagsVersion by mutableIntStateOf(0)
        private set

    private var signedIn = false
    private var lang = "en"
    private var loadKey: String? = null
    private var loadJob: Job? = null
    private var renderJob: Job? = null
    private var renderKey: String? = null
    private var renderedTagsVersion = 0
    private var cardUploadedFor: String? = null
    private var copyJob: Job? = null

    // ── §1 Loading ────────────────────────────────────────────────────

    /**
     * Loads the tracker for the given language/session/issue fingerprint. A repeat
     * call with the same key (e.g. after rotation) keeps the citizen's edits.
     */
    fun load(lang: String, signedIn: Boolean, issueFingerprint: String) {
        val key = "$lang|$signedIn|$issueFingerprint"
        if (key == loadKey) return
        loadKey = key
        this.lang = lang
        this.signedIn = signedIn
        loadJob?.cancel()
        loadJob = viewModelScope.launch { refetch() }
    }

    private suspend fun refetch() {
        try {
            apply(service.tracker(issueId, lang))
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            // Additive section: on any load error hide it, never block the issue page.
            tracker = null
        }
    }

    private fun apply(t: XTracker) {
        tracker = t
        text = t.draft?.text.orEmpty()
        tags = t.draft?.recipients.orEmpty()
            .filter { !it.handle.isNullOrBlank() }
            .map { XTag(it.handle!!, it.role, it.label, it.sourceUrl, custom = false) }
        lastCustom = ""
        feedback = null
        tagError = null
    }

    // ── §3 Composer ───────────────────────────────────────────────────

    val weight: Int get() = XLogic.postWeight(text)
    val overLimit: Boolean get() = weight > XLogic.LIMIT

    fun removeTag(handle: String) {
        tags = tags.filterNot { it.handle.equals(handle, ignoreCase = true) }
        text = XLogic.removeMention(text, handle)
        if (lastCustom.equals(handle, ignoreCase = true)) lastCustom = ""
        tagsVersion++
    }

    fun addTag() {
        val h = XLogic.normalizeHandle(newTag)
        tagError = null
        // An empty submit (the keyboard's done key on a blank field) is a no-op,
        // not a validation error.
        if (h.isEmpty()) {
            newTag = ""
            return
        }
        if (!XLogic.isValidHandle(h)) {
            tagError = R.string.x_err_bad_handle
            return
        }
        if (tags.any { it.handle.equals(h, ignoreCase = true) }) {
            newTag = ""
            return
        }
        val existing = tags.map { it.handle }
        tags = tags + XTag(h, "custom", "", null, custom = true)
        text = XLogic.insertMention(text, h, existing)
        newTag = ""
        lastCustom = h
        tagsVersion++
    }

    /** Opens the X composer (or the share sheet completed): record the tags used. */
    fun onOpened() {
        opened = true
        logTagEdit()
    }

    fun markCopied() {
        copied = true
        copyJob?.cancel()
        copyJob = viewModelScope.launch {
            delay(2_000)
            copied = false
        }
    }

    private fun logTagEdit() {
        val t = tracker ?: return
        val d = t.draft ?: return
        if (!signedIn) return
        val used = tags.map { it.handle }
        viewModelScope.launch { runCatching { service.tagEdit(t.issueId, d.stage, used) } }
    }

    // ── §6 Handle suggestions ─────────────────────────────────────────

    /** [recipient] is a missing office or a researched chip; [handle] pre-fills the field. */
    fun openFeedback(kind: String, recipient: XRecipient? = null, chip: XTag? = null, handle: String = "") {
        val t = tracker
        val first = t?.missing?.firstOrNull()
        val office = when {
            kind == "missing" && recipient != null -> "${recipient.role}|${recipient.label}"
            first != null && handle.isEmpty() -> "${first.role}|${first.label}"
            else -> "other|"
        }
        feedback = XFeedbackForm(
            kind = kind,
            currentHandle = if (kind == "wrong") chip?.handle else null,
            office = office,
            handle = handle,
        )
    }

    fun sendFeedback() {
        val t = tracker ?: return
        val fb = feedback ?: return
        if (busy) return
        val role = fb.office.substringBefore('|')
        val label = if (role == "other") fb.other.trim() else fb.office.substringAfter('|', "")
        val body = if (fb.kind == "wrong") {
            XHandleSuggestion(
                kind = "wrong",
                currentHandle = fb.currentHandle.orEmpty(),
                handle = fb.handle,
                sourceUrl = fb.source.trim(),
                note = fb.note,
            )
        } else {
            XHandleSuggestion(
                kind = "missing",
                officeRole = role,
                officeLabel = label,
                handle = fb.handle,
                sourceUrl = fb.source.trim(),
                note = fb.note,
            )
        }
        busy = true
        error = null
        notice = null
        viewModelScope.launch {
            try {
                service.suggestHandle(t.issueId, body)
                feedback = null
                lastCustom = ""
                notice = R.string.x_ok_suggestion
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                error = XLogic.errorRes((e as? ApiError)?.code)
            } finally {
                busy = false
            }
        }
    }

    // ── §5 Writes ─────────────────────────────────────────────────────

    fun record() {
        val t = tracker ?: return
        val url = postUrl.trim()
        if (url.isEmpty() || busy) return
        run(R.string.x_ok_linked, after = { postUrl = "" }) {
            service.recordPost(t.issueId, url, t.draft?.stage ?: "initial")
        }
    }

    fun recordResponse() {
        val t = tracker ?: return
        val url = responseUrl.trim()
        if (url.isEmpty() || busy) return
        run(R.string.x_ok_response, after = { responseUrl = "" }) {
            service.recordResponse(t.issueId, url)
        }
    }

    fun remove(p: XPost) {
        val t = tracker ?: return
        if (busy) return
        run(R.string.x_ok_removed) { service.remove(t.issueId, XLogic.removeKind(p), p.id) }
    }

    /** Reports a timeline item through the existing moderation flow. */
    fun flag(reason: String, note: String?) {
        val p = flagTarget ?: return
        if (flagBusy) return
        flagBusy = true
        viewModelScope.launch {
            try {
                container.moderationService.flagContent(XLogic.flagTargetType(p), p.id.toString(), reason, note)
                flagTarget = null
                error = null
                notice = R.string.report_content_thanks
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                flagTarget = null
                error = R.string.x_err_generic
            } finally {
                flagBusy = false
            }
        }
    }

    private fun run(@StringRes ok: Int, after: () -> Unit = {}, action: suspend () -> Unit) {
        busy = true
        error = null
        notice = null
        viewModelScope.launch {
            try {
                action()
                after()
                opened = false
                notice = ok
                refetch()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                error = XLogic.errorRes((e as? ApiError)?.code)
            } finally {
                busy = false
            }
        }
    }

    // ── §7 Share images ───────────────────────────────────────────────

    private fun accountability(t: XTracker, i: XCardInputs): ShareCardAccountability {
        val stage = XLogic.cardStage(t)
        val day = "${i.day} ${t.ageDays}"
        val headline = when (stage) {
            "followup" -> "$day · ${i.stillUnresolved}"
            "escalation_minister" -> "$day · ${i.escalatedMinister}"
            "escalation_cm" -> "$day · ${i.escalatedCm}"
            "resolution" -> i.resolved
            else -> i.headlineInitial
        }
        val steps = XLogic.cardSteps(t).map { (s, state) -> (i.stageLabels[s] ?: s) to state }
        val tagged = tags.map { it.handle }.ifEmpty { t.draft?.mentions.orEmpty() }
        return ShareCardAccountability(headline, steps, tagged)
    }

    /**
     * Renders the post image (and, for the reporter, refreshes the link-preview card)
     * when the stage, chips, language or photo change, waiting 400 ms after chip edits.
     */
    fun render(context: Context, typeface: Typeface, inputs: XCardInputs) {
        val t = tracker ?: return
        val d = t.draft ?: return
        if (!t.eligible) return
        val stage = XLogic.cardStage(t)
        val key = listOf(t.issueId, stage, tags.joinToString(",") { it.handle }, inputs.lang, inputs.photoUrl.orEmpty(), d.url)
            .joinToString("|")
        if (key == renderKey) return
        val debounce = renderKey != null && tagsVersion != renderedTagsVersion
        renderKey = key
        renderedTagsVersion = tagsVersion
        renderJob?.cancel()
        val app = context.applicationContext
        renderJob = viewModelScope.launch {
            if (debounce) delay(XLogic.RERENDER_DEBOUNCE_MS)
            val renderer = ShareCardRenderer(typeface, inputs.palette, inputs.strings)
            val data = ShareCardData(
                issueId = inputs.issueId,
                title = inputs.title,
                description = inputs.description,
                categoryName = inputs.categoryName,
                statusLabel = inputs.statusLabel,
                statusColor = inputs.statusColor,
                place = inputs.place,
                url = d.url,
                accountability = accountability(t, inputs),
            )
            val photo = inputs.photoUrl?.let { loadPhoto(app, it) }
            val file = runCatching {
                withContext(Dispatchers.Default) {
                    val bmp = renderer.portrait(data, photo)
                    val dir = File(app.cacheDir, "share").apply { mkdirs() }
                    val out = File(dir, "nammatn-issue-${t.issueId}.png")
                    out.writeBytes(ShareCardRenderer.toPng(bmp))
                    out to bmp.asImageBitmap()
                }
            }.getOrNull()
            imageFile = file?.first
            imagePreview = file?.second

            // The reporter refreshes the link-preview card when the stage moves on.
            val uploadKey = "${t.issueId}|$stage"
            if (XLogic.needsCardUpload(t) && cardUploadedFor != uploadKey) {
                cardReady = false
                try {
                    withTimeoutOrNull(XLogic.CARD_UPLOAD_TIMEOUT_MS) {
                        runCatching {
                            val png = withContext(Dispatchers.Default) {
                                ShareCardRenderer.toPng(renderer.landscape(data, photo))
                            }
                            val url = service.uploadPng(png, "nammatn-card-${t.issueId}.png")
                            service.setCard(t.issueId, url, stage)
                            cardUploadedFor = uploadKey
                        }
                    }
                } finally {
                    // Failures are ignored: the server falls back to the photo card.
                    cardReady = true
                }
            }
        }
    }

    private suspend fun loadPhoto(context: Context, url: String): Bitmap? = runCatching {
        val request = ImageRequest.Builder(context)
            .data(container.api.localize(url))
            .allowHardware(false) // drawn onto a software Canvas
            .build()
        val image = (SingletonImageLoader.get(context).execute(request) as? SuccessResult)?.image
        (image as? BitmapImage)?.bitmap ?: image?.toBitmap()
    }.getOrNull()

    override fun onCleared() {
        renderJob?.cancel()
        super.onCleared()
    }
}

package app.nammatn.feature.report

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.core.di.ReportPrefill
import app.nammatn.core.media.PhotoProcessor
import app.nammatn.core.network.ApiError
import app.nammatn.data.model.isConfidentialIssueCategory
import app.nammatn.data.model.CategoryField
import app.nammatn.data.model.FallbackCategories
import app.nammatn.data.model.Issue
import app.nammatn.data.model.IssueCategory
import app.nammatn.data.model.ResolvedLocation
import app.nammatn.data.outbox.ReportOutboxWorker
import app.nammatn.data.service.IssuesService
import app.nammatn.feature.location.LocationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

data class ReportUiState(
    val categories: List<IssueCategory> = emptyList(),
    val categorySlug: String? = null,
    val title: String = "",
    val description: String = "",
    val isPublic: Boolean = true,
    val photoBytes: ByteArray? = null,
    val lat: Double? = null,
    val lng: Double? = null,
    val resolved: ResolvedLocation? = null,
    val similar: List<Issue> = emptyList(),
    val locating: Boolean = false,
    val resolving: Boolean = false,
    val submitting: Boolean = false,
    val locationError: String? = null,
    val submitError: String? = null,
    val submittedId: Int? = null,
    /** Set when the network was down and the report was queued for later delivery. */
    val queuedOffline: Boolean = false,
    /** Category-specific parameters keyed by [CategoryField.key]; reset on category change. */
    val attributes: Map<String, String> = emptyMap(),
    /** Quarry / lease this report is about (from a `/report?mineralAssetId=` link). */
    val mineralAssetId: Int? = null,
    /** Facility links from a map "Report an issue here" tap or a `/report` link. */
    val hospitalId: Int? = null,
    val policeStationId: Int? = null,
    /** Named place (facility) the report is about; sent as `locationText`. */
    val locationText: String? = null,
) {
    /**
     * Confidential categories, and any report tied to a mineral asset (web
     * `isMining`), are forced private: no community voting, no public feed.
     */
    val isSensitive: Boolean get() = isConfidentialIssueCategory(categorySlug) || mineralAssetId != null

    val hasPhoto: Boolean get() = photoBytes != null
    val hasLocation: Boolean get() = lat != null && lng != null

    /** The currently selected category's declared fields, if any. */
    val selectedCategoryFields: List<CategoryField>
        get() = categories.firstOrNull { it.resolvedSlug == categorySlug }?.fields ?: emptyList()

    private val requiredAttributesFilled: Boolean
        get() = selectedCategoryFields
            .filter { it.required && it.type != "checkbox" }
            .all { !attributes[it.key].isNullOrBlank() }

    fun canSubmit(isAnonymous: Boolean): Boolean =
            (isAnonymous || hasPhoto) &&
            !categorySlug.isNullOrBlank() &&
            title.isNotBlank() &&
            hasLocation &&
            resolved?.acId != null &&
            requiredAttributesFilled &&
            !submitting
}

class ReportViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(ReportUiState())
    val ui: StateFlow<ReportUiState> = _ui.asStateFlow()

    /** A pre-fill category waiting for the category list, so it can be validated against it. */
    private var pendingPrefillCategory: String? = null
    private var categoriesLoaded = false

    init {
        viewModelScope.launch {
            val cats = runCatching { container.issuesService.categories() }
                .getOrNull()
                ?.takeIf { it.isNotEmpty() }
                ?: FallbackCategories
            _ui.value = _ui.value.copy(categories = cats)
            categoriesLoaded = true
            pendingPrefillCategory?.let { slug ->
                pendingPrefillCategory = null
                if (cats.any { it.resolvedSlug == slug }) selectCategory(slug)
            }
        }
    }

    /**
     * Accepts freshly picked/captured photo bytes and stores a metadata-free, resized
     * copy. Stripping happens here (off the main thread) so BOTH the offline outbox
     * enqueue and the immediate upload in [submit] use the sanitized bytes — the
     * reporter's EXIF/GPS is never uploaded. Until stripping completes `photoBytes` stays
     * null, so the submit button remains disabled (no raw-bytes race).
     */
    fun setPhoto(bytes: ByteArray) {
        viewModelScope.launch {
            val stripped = withContext(Dispatchers.IO) { PhotoProcessor.stripAndResize(bytes) }
            _ui.value = _ui.value.copy(photoBytes = stripped)
        }
    }

    /**
     * Pre-selects the women-safety (sensitive) category, e.g. when the report flow was
     * opened from the women-safety App Shortcut. Idempotent and safe to call before the
     * category list has loaded — the slug stands on its own and flips the UI into
     * sensitive mode (hides voting, defaults to private).
     */
    fun prefillSensitive() {
        if (_ui.value.isSensitive) return
        selectCategory(WOMEN_SAFETY_SLUG)
    }

    /**
     * Applies a pre-fill from a `/report?…` App Link or a map facility tap: category
     * (a mineral-asset link implies `mining-quarrying`), facility / asset ids, place
     * name and — when coordinates came with it — the location, resolved to its
     * district / constituency / ward like a GPS fix.
     */
    fun applyPrefill(prefill: ReportPrefill) {
        val category = prefill.category
            ?: if (prefill.mineralAssetId != null) MINING_SLUG else null
        _ui.value = _ui.value.copy(
            mineralAssetId = prefill.mineralAssetId,
            hospitalId = prefill.hospitalId,
            policeStationId = prefill.policeStationId,
            locationText = prefill.locationText,
            // Mining reports are always private (also enforced by isSensitive).
            isPublic = if (prefill.mineralAssetId != null) false else _ui.value.isPublic,
        )
        // Like the web form, only pre-select a category the server actually offers
        // (a stale link must not submit an unknown slug).
        if (category != null) {
            if (!categoriesLoaded) pendingPrefillCategory = category
            else if (_ui.value.categories.any { it.resolvedSlug == category }) selectCategory(category)
        }
        val lat = prefill.latitude
        val lng = prefill.longitude
        if (lat != null && lng != null) resolveAt(lat, lng)
    }

    fun clearPhoto() {
        _ui.value = _ui.value.copy(photoBytes = null)
    }

    fun selectCategory(slug: String) {
        val sensitive = isConfidentialIssueCategory(slug) || _ui.value.mineralAssetId != null
        _ui.value = _ui.value.copy(
            categorySlug = slug,
            isPublic = if (sensitive) false else _ui.value.isPublic,
            similar = if (sensitive) emptyList() else _ui.value.similar,
            attributes = emptyMap(),
        )
        checkSimilar()
    }

    /** Updates one category-specific parameter (see [CategoryField.key]). */
    fun setAttribute(key: String, value: String) {
        _ui.value = _ui.value.copy(attributes = _ui.value.attributes + (key to value))
    }

    fun setTitle(value: String) {
        _ui.value = _ui.value.copy(title = value)
    }

    fun setDescription(value: String) {
        _ui.value = _ui.value.copy(description = value)
    }

    fun setPublic(value: Boolean) {
        if (_ui.value.isSensitive) return
        _ui.value = _ui.value.copy(isPublic = value)
    }

    fun fetchLocation() {
        if (_ui.value.locating || _ui.value.resolving) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(locating = true, locationError = null)
            val fix = runCatching { container.locationService.current() }
            fix.onFailure { e ->
                _ui.value = _ui.value.copy(
                    locating = false,
                    locationError = (e as? LocationException)?.message
                        ?: e.message
                        ?: "Could not get your location. Try again.",
                )
                return@launch
            }
            val loc = fix.getOrThrow()
            _ui.value = _ui.value.copy(locating = false)
            resolveAt(loc.latitude, loc.longitude)
        }
    }

    /** Sets the report point and resolves it to district / taluk / AC / ward. */
    private fun resolveAt(lat: Double, lng: Double) {
        _ui.value = _ui.value.copy(resolving = true, lat = lat, lng = lng, resolved = null, locationError = null)
        viewModelScope.launch {
            runCatching { container.profileService.resolveLocation(lat, lng) }
                .onSuccess { resolved ->
                    if (_ui.value.lat == lat && _ui.value.lng == lng) {
                        _ui.value = _ui.value.copy(resolving = false, resolved = resolved)
                    }
                    checkSimilar()
                }
                .onFailure { e ->
                    // We still have coordinates; resolution is best-effort.
                    _ui.value = _ui.value.copy(
                        resolving = false,
                        locationError = e.message ?: "Could not resolve your area.",
                    )
                    checkSimilar()
                }
        }
    }

    fun checkSimilar() {
        val s = _ui.value
        val slug = s.categorySlug
        val lat = s.lat
        val lng = s.lng
        if (s.isSensitive || slug.isNullOrBlank() || lat == null || lng == null) return
        viewModelScope.launch {
            val found = runCatching { container.issuesService.similar(slug, lat, lng) }
                .getOrDefault(emptyList())
            // Guard against a category/location change while the request was in flight.
            val cur = _ui.value
            if (cur.categorySlug == slug && cur.lat == lat && cur.lng == lng && !cur.isSensitive) {
                _ui.value = cur.copy(similar = found)
            }
        }
    }

    fun submit(isAnonymous: Boolean) {
        val s = _ui.value
        if (!s.canSubmit(isAnonymous)) return
        val photo = s.photoBytes
        val slug = s.categorySlug ?: return
        val lat = s.lat ?: return
        val lng = s.lng ?: return

        viewModelScope.launch {
            _ui.value = _ui.value.copy(submitting = true, submitError = null)
            val fields = buildMap {
                put("categorySlug", slug)
                put("title", s.title.trim())
                put("description", s.description.trim())
                put("latitude", lat.toString())
                put("longitude", lng.toString())
                put("isPublic", if (s.isSensitive) "false" else if (s.isPublic) "true" else "false")
                s.resolved?.districtId?.let { put("districtId", it.toString()) }
                s.resolved?.talukId?.let { put("talukId", it.toString()) }
                s.resolved?.villageId?.let { put("villageId", it.toString()) }
                s.resolved?.acId?.let { put("acId", it.toString()) }
                s.locationText?.let { put("locationText", it) }
                s.mineralAssetId?.let { put("mineralAssetId", it.toString()) }
                s.hospitalId?.let { put("hospitalId", it.toString()) }
                s.policeStationId?.let { put("policeStationId", it.toString()) }
                // Category-specific parameters, namespaced so createReport can pick
                // them back out into the "attributes" JSON object. Flattened into the
                // same string map (rather than a separate param) so the offline outbox
                // — which persists/replays this exact map — carries them for free.
                s.attributes.forEach { (key, value) ->
                    if (value.isNotBlank()) put("${IssuesService.ATTRIBUTE_PREFIX}$key", value)
                }
            }

            // Durability first: persist to the disk outbox BEFORE the network call so
            // the report can never be lost if the process dies mid-submit. We then
            // attempt an immediate send; on success we drop the queued copy, on a
            // network failure we leave it and let WorkManager replay it when
            // connectivity returns. Mirrors the iOS ReportOutbox semantics.
            if (isAnonymous) {
                runCatching { container.issuesService.createAnonymousReport(fields) }
                    .onSuccess { id ->
                        _ui.value = _ui.value.copy(submitting = false, submittedId = id)
                    }
                    .onFailure { e ->
                        _ui.value = _ui.value.copy(
                            submitting = false,
                            submitError = e.message ?: "Could not submit your anonymous report. Try again.",
                        )
                    }
                return@launch
            }

            val authenticatedPhoto = photo ?: run {
                _ui.value = _ui.value.copy(submitting = false)
                return@launch
            }
            val outboxId = runCatching {
                container.reportOutbox.enqueue(fields, authenticatedPhoto)
            }.getOrNull()

            // Send the immediate attempt with the SAME stable idempotency key the queued
            // copy carries, so if this submit reaches the server but the reply is lost
            // (and WorkManager later replays it), the backend collapses both into one
            // issue instead of duplicating.
            val idempotencyKey = outboxId?.let { id ->
                runCatching { container.reportOutbox.all().firstOrNull { it.id == id }?.idempotencyKey }
                    .getOrNull()
            }

            runCatching { container.issuesService.createReport(fields, authenticatedPhoto, idempotencyKey) }
                .onSuccess { id ->
                    outboxId?.let { container.reportOutbox.remove(it) }
                    _ui.value = _ui.value.copy(submitting = false, submittedId = id)
                }
                .onFailure { e ->
                    val offline = e is ApiError && e.statusCode == null
                    if (offline && outboxId != null) {
                        // Queued — guarantee a retry the moment the network is back.
                        ReportOutboxWorker.schedule(container.appContext)
                        _ui.value = _ui.value.copy(submitting = false, queuedOffline = true)
                    } else {
                        // Rejected by the server (or we couldn't even persist) — this
                        // report won't succeed on retry, so don't leave it queued.
                        outboxId?.let { container.reportOutbox.remove(it) }
                        _ui.value = _ui.value.copy(
                            submitting = false,
                            submitError = e.message ?: "Could not submit your report. Try again.",
                        )
                    }
                }
        }
    }

    fun dismissSubmitError() {
        _ui.value = _ui.value.copy(submitError = null)
    }

    private companion object {
        // The sensitive category slug the women-safety shortcut pre-selects; matches
        // the backend category and the confidential-category policy.
        const val WOMEN_SAFETY_SLUG = "women-safety"
        const val MINING_SLUG = "mining-quarrying"
    }
}

package app.nammatn.feature.detail

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.data.model.IssueDetail
import app.nammatn.data.model.IssueUpdate
import app.nammatn.data.model.ServiceState
import app.nammatn.data.service.PublicAssemblyRow
import app.nammatn.data.service.PublicMinisterRow
import app.nammatn.data.service.PublicRecordsService
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

data class IssueDetailUiState(
    val detail: IssueDetail? = null,
    val updates: List<IssueUpdate> = emptyList(),
    val serviceState: ServiceState? = null,
    val loading: Boolean = true,
    val error: String? = null,
    val voting: Boolean = false,
    val followBusy: Boolean = false,
    /** In-flight flag shared by mark-fixed / post-update / visibility mutations. */
    val actionBusy: Boolean = false,
    /** Transient error from an action, surfaced as a snackbar then cleared. */
    val actionError: String? = null,
    /** In-flight flag for the reporter's 1-5 satisfaction rating submit. */
    val ratingBusy: Boolean = false,
    /** In-flight flag for POST /flags (report-content). */
    val flagBusy: Boolean = false,
    /** Set to a confirmation message once a flag is accepted; consumed by the screen. */
    val flagSubmitted: Boolean = false,
    /** Public accountability records joined to this issue (assembly + portfolio ministers). */
    val publicRecords: PublicRecords = PublicRecords(),
) {
    /** The reporter may close their own still-open report. */
    val canMarkFixed: Boolean get() = detail?.isReporter == true && detail.fixStatus == "none"
}

/**
 * The public records an issue links to (web PR #163 "Related public records"): its
 * Assembly constituency and the Minister(s) whose portfolio covers its department.
 * The department dashboard link needs no lookup (it is keyed on the slug alone).
 */
data class PublicRecords(
    val assembly: PublicAssemblyRow? = null,
    val ministers: List<PublicMinisterRow> = emptyList(),
    val loading: Boolean = false,
)

class IssueDetailViewModel(
    private val container: AppContainer,
    private val issueId: Int,
) : ViewModel() {

    private val _ui = MutableStateFlow(IssueDetailUiState())
    val ui: StateFlow<IssueDetailUiState> = _ui.asStateFlow()

    init {
        load()
    }

    fun load() {
        viewModelScope.launch {
            _ui.value = _ui.value.copy(loading = _ui.value.detail == null, error = null)
            runCatching { container.issuesService.detail(issueId) }
                .onSuccess { detail ->
                    _ui.value = _ui.value.copy(detail = detail, loading = false, error = null)
                    loadPublicRecords(detail)
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        loading = false,
                        error = e.message ?: "Could not load this issue.",
                    )
                }
        }
        viewModelScope.launch {
            runCatching { container.issuesService.updates(issueId) }
                .onSuccess { list -> _ui.value = _ui.value.copy(updates = list) }
        }
        viewModelScope.launch {
            runCatching { container.issuesService.serviceStatus(issueId) }
                .onSuccess { state -> _ui.value = _ui.value.copy(serviceState = state) }
        }
    }

    /**
     * Joins the issue's exact AC id and department slug to the public directories.
     * Each lookup fails independently (an unavailable Minister list never hides a
     * valid Assembly link), and runs once per screen.
     */
    private var publicRecordsRequested = false

    private fun loadPublicRecords(detail: IssueDetail) {
        if (publicRecordsRequested) return
        val acId = detail.acId?.takeIf { it > 0 }
        val deptSlug = detail.accountabilityDepartmentSlug
        if (acId == null && deptSlug == null) return
        publicRecordsRequested = true
        _ui.value = _ui.value.copy(publicRecords = PublicRecords(loading = true))
        viewModelScope.launch {
            val records = coroutineScope {
                val assembly = async {
                    if (acId == null) null
                    else runCatching { container.publicRecordsService.assemblies() }.getOrNull()
                        ?.let { PublicRecordsService.findAssembly(it, acId) }
                }
                val ministers = async {
                    if (deptSlug == null) emptyList()
                    else runCatching { container.publicRecordsService.ministers() }.getOrNull()
                        ?.let { PublicRecordsService.findPortfolioMinisters(it, deptSlug) }
                        .orEmpty()
                }
                PublicRecords(assembly = assembly.await(), ministers = ministers.await(), loading = false)
            }
            _ui.value = _ui.value.copy(publicRecords = records)
        }
    }

    /** Reporter submits a 1-5 satisfaction rating once the service status is resolved. */
    fun submitServiceRating(rating: Int) {
        if (_ui.value.ratingBusy) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(ratingBusy = true)
            runCatching { container.issuesService.serviceFeedback(issueId, rating) }
                .onSuccess { state -> _ui.value = _ui.value.copy(serviceState = state, ratingBusy = false) }
                .onFailure { _ui.value = _ui.value.copy(ratingBusy = false) }
        }
    }

    /**
     * Casts a vote on the given gate ("report"/"fix") with the desired value
     * ("confirm"/"dispute"). If the user already holds that exact vote, this
     * retracts it (toggle-off) instead.
     */
    fun castVote(gate: String, desired: String) {
        if (_ui.value.voting) return
        val current = when (gate) {
            "fix" -> _ui.value.detail?.myFixVote
            else -> _ui.value.detail?.myReportVote
        } ?: ""
        viewModelScope.launch {
            _ui.value = _ui.value.copy(voting = true)
            runCatching {
                if (current == desired) {
                    container.issuesService.retractVote(issueId, gate)
                } else {
                    container.issuesService.vote(issueId, gate, desired)
                }
            }
                .onSuccess { detail -> _ui.value = _ui.value.copy(detail = detail, voting = false) }
                .onFailure { _ui.value = _ui.value.copy(voting = false) }
        }
    }

    fun toggleFollow() {
        val detail = _ui.value.detail ?: return
        if (_ui.value.followBusy) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(followBusy = true)
            runCatching { container.issuesService.setFollowing(issueId, !detail.isFollowing) }
                .onSuccess { updated -> _ui.value = _ui.value.copy(detail = updated, followBusy = false) }
                .onFailure { _ui.value = _ui.value.copy(followBusy = false) }
        }
    }

    /**
     * Reporter closes their own loop: submits an optional note + evidence photo and the
     * backend flips the fix gate to "pending" so the community can verify. The service
     * presigns + uploads the photo internally. Refreshes the thread so the new fix
     * evidence appears.
     */
    fun markFixed(note: String, photoBytes: ByteArray?) {
        if (_ui.value.actionBusy) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(actionBusy = true, actionError = null)
            runCatching { container.issuesService.markFixed(issueId, note.trim(), photoBytes) }
                .onSuccess { detail ->
                    _ui.value = _ui.value.copy(detail = detail, actionBusy = false)
                    reloadUpdates()
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        actionBusy = false,
                        actionError = e.message ?: "Could not mark this fixed. Try again.",
                    )
                }
        }
    }

    /** Any signed-in citizen can post a text update to the public thread. */
    fun postUpdate(body: String) {
        val text = body.trim()
        if (text.isEmpty() || _ui.value.actionBusy) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(actionBusy = true, actionError = null)
            runCatching { container.issuesService.postUpdate(issueId, text) }
                .onSuccess {
                    _ui.value = _ui.value.copy(actionBusy = false)
                    reloadUpdates()
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        actionBusy = false,
                        actionError = e.message ?: "Could not post your update. Try again.",
                    )
                }
        }
    }

    /** Reporter toggles their issue between public and anonymous/hidden. */
    fun setVisibility(isPublic: Boolean) {
        if (_ui.value.actionBusy) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(actionBusy = true, actionError = null)
            runCatching { container.issuesService.setVisibility(issueId, isPublic) }
                .onSuccess { detail -> _ui.value = _ui.value.copy(detail = detail, actionBusy = false) }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        actionBusy = false,
                        actionError = e.message ?: "Could not change visibility. Try again.",
                    )
                }
        }
    }

    /**
     * Flags this report for review (POST /flags, targetType="issue"). Reports are
     * anonymous, so this only carries the issue id + a reason (+ optional note for
     * "other") — never an author id. On success sets [IssueDetailUiState.flagSubmitted]
     * so the screen can show the "we'll review this" confirmation; on failure surfaces
     * the error via the shared [actionError] snackbar.
     */
    fun flagContent(reason: String, note: String?) {
        if (_ui.value.flagBusy) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(flagBusy = true, actionError = null)
            runCatching {
                container.moderationService.flagContent(
                    targetType = "issue",
                    targetId = issueId.toString(),
                    reason = reason,
                    note = note,
                )
            }
                .onSuccess { _ui.value = _ui.value.copy(flagBusy = false, flagSubmitted = true) }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        flagBusy = false,
                        actionError = e.message ?: "Could not submit your report. Try again.",
                    )
                }
        }
    }

    fun dismissFlagSubmitted() {
        if (_ui.value.flagSubmitted) _ui.value = _ui.value.copy(flagSubmitted = false)
    }

    fun dismissActionError() {
        if (_ui.value.actionError != null) _ui.value = _ui.value.copy(actionError = null)
    }

    private fun reloadUpdates() {
        viewModelScope.launch {
            runCatching { container.issuesService.updates(issueId) }
                .onSuccess { list -> _ui.value = _ui.value.copy(updates = list) }
        }
    }
}

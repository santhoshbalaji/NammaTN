package app.nammatn.feature.profile

import android.content.ContentValues
import android.content.Context
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.data.model.Issue
import app.nammatn.data.model.ResolvedLocation
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File

data class ProfileUiState(
    val myReports: List<Issue> = emptyList(),
    val reportsLoading: Boolean = true,
    val detecting: Boolean = false,
    val locationError: String? = null,
    val resolved: ResolvedLocation? = null,
    /** True while GET /me/data-export is downloading + saving. */
    val exporting: Boolean = false,
    /** True while DELETE /me is in flight. */
    val deletingAccount: Boolean = false,
)

/** Result of a data-export save, surfaced as a snackbar by the screen. */
sealed interface ExportResult {
    /** Saved to Downloads; [uri] can be opened/shared. */
    data class Saved(val uri: Uri, val fileName: String) : ExportResult
    data class Failed(val message: String?) : ExportResult
}

class ProfileViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(ProfileUiState())
    val ui: StateFlow<ProfileUiState> = _ui.asStateFlow()

    init {
        loadReports()
    }

    fun loadReports() {
        viewModelScope.launch {
            _ui.value = _ui.value.copy(reportsLoading = true)
            runCatching { container.issuesService.myReports() }
                .onSuccess { reports ->
                    _ui.value = _ui.value.copy(myReports = reports, reportsLoading = false)
                }
                .onFailure {
                    _ui.value = _ui.value.copy(reportsLoading = false)
                }
        }
    }

    /**
     * Detects the current location, resolves it to a TN jurisdiction, saves it
     * to the profile, then asks the caller to refresh the session user.
     */
    fun detectLocation(onSaved: () -> Unit) {
        if (_ui.value.detecting) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(detecting = true, locationError = null, resolved = null)
            runCatching {
                val loc = container.locationService.current()
                val resolved = container.profileService.resolveLocation(loc.latitude, loc.longitude)
                container.profileService.saveLocation(resolved)
                resolved
            }
                .onSuccess { resolved ->
                    _ui.value = _ui.value.copy(detecting = false, resolved = resolved, locationError = null)
                    onSaved()
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        detecting = false,
                        locationError = e.message ?: "Could not detect your location.",
                    )
                }
        }
    }

    /**
     * Downloads the user's full data export (GET /me/data-export) and writes it to the
     * public Downloads folder as a timestamped `.json` file. Reports the outcome via
     * [onResult] so the screen can show a snackbar and offer to share/open it.
     */
    fun exportData(onResult: (ExportResult) -> Unit) {
        if (_ui.value.exporting) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(exporting = true)
            val result = runCatching {
                val json = container.accountService.exportData()
                val fileName = "nammatn-data-export-${System.currentTimeMillis()}.json"
                val uri = withContext(Dispatchers.IO) {
                    saveToDownloads(container.appContext, fileName, json.toByteArray(Charsets.UTF_8))
                }
                ExportResult.Saved(uri, fileName)
            }.getOrElse { e -> ExportResult.Failed(e.message) }
            _ui.value = _ui.value.copy(exporting = false)
            onResult(result)
        }
    }

    /**
     * Permanently erases the account (DELETE /me). On success invokes [onDeleted] so
     * the screen can clear the local session and return to login; on failure surfaces
     * the error via [onError].
     */
    fun deleteAccount(onDeleted: () -> Unit, onError: (String?) -> Unit) {
        if (_ui.value.deletingAccount) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(deletingAccount = true)
            runCatching { container.accountService.deleteAccount() }
                .onSuccess {
                    _ui.value = _ui.value.copy(deletingAccount = false)
                    onDeleted()
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(deletingAccount = false)
                    onError(e.message)
                }
        }
    }

    /**
     * Writes [bytes] to the public Downloads collection. Uses MediaStore on API 29+
     * (no storage permission needed); on older devices writes straight to the legacy
     * external Downloads dir. Returns a content/file Uri for sharing.
     */
    private fun saveToDownloads(context: Context, fileName: String, bytes: ByteArray): Uri {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            val resolver = context.contentResolver
            val values = ContentValues().apply {
                put(MediaStore.Downloads.DISPLAY_NAME, fileName)
                put(MediaStore.Downloads.MIME_TYPE, "application/json")
                put(MediaStore.Downloads.IS_PENDING, 1)
            }
            val collection = MediaStore.Downloads.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY)
            val uri = resolver.insert(collection, values)
                ?: error("Could not create the download file.")
            resolver.openOutputStream(uri)?.use { it.write(bytes) }
                ?: error("Could not write the download file.")
            values.clear()
            values.put(MediaStore.Downloads.IS_PENDING, 0)
            resolver.update(uri, values, null, null)
            return uri
        }
        // Pre-Q: write to the legacy public Downloads dir, then expose via FileProvider.
        val downloads = Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS)
            .apply { mkdirs() }
        val file = File(downloads, fileName)
        file.writeBytes(bytes)
        return androidx.core.content.FileProvider.getUriForFile(
            context, "${context.packageName}.fileprovider", file,
        )
    }
}

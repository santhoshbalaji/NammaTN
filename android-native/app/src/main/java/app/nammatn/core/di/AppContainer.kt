package app.nammatn.core.di

import android.content.Context
import androidx.compose.runtime.staticCompositionLocalOf
import app.nammatn.core.auth.TokenStore
import app.nammatn.core.network.ApiClient
import app.nammatn.data.cache.FeedCache
import app.nammatn.data.generated.AppConfig
import app.nammatn.data.outbox.ReportOutboxRepository
import app.nammatn.data.service.AccountService
import app.nammatn.data.service.ActivityService
import app.nammatn.data.service.AppConfigService
import app.nammatn.data.service.AuthService
import app.nammatn.data.service.DevicesService
import app.nammatn.data.service.FacilitiesService
import app.nammatn.data.service.FeedbackService
import app.nammatn.data.service.PublicRecordsService
import app.nammatn.data.service.HomeService
import app.nammatn.data.service.IssuesService
import app.nammatn.data.service.ModerationService
import app.nammatn.data.service.NotificationsService
import app.nammatn.data.service.ProfileService
import app.nammatn.data.service.XAccountabilityService
import app.nammatn.feature.auth.GoogleSignInHelper
import app.nammatn.feature.location.LocationService
import kotlinx.coroutines.flow.MutableStateFlow

/**
 * Central dependency container — the Android analogue of the iOS `AppDependencies`.
 * Constructed once in [app.nammatn.NammaTNApplication] and exposed to Compose via
 * [LocalAppContainer].
 */
class AppContainer(context: Context) {

    /** Application context, for WorkManager scheduling and the like. */
    val appContext: Context = context.applicationContext

    val tokenStore = TokenStore(context)
    val api = ApiClient(tokenStore)

    val authService = AuthService(api, tokenStore)
    val issuesService = IssuesService(api)
    val profileService = ProfileService(api)
    val activityService = ActivityService(api)
    val notificationsService = NotificationsService(api)
    val appConfigService = AppConfigService(api)
    val devicesService = DevicesService(api)
    val accountService = AccountService(api)
    val homeService = HomeService(api)
    val moderationService = ModerationService(api)
    val feedbackService = FeedbackService(api)
    val publicRecordsService = PublicRecordsService(api)
    val facilitiesService = FacilitiesService(api)
    val xAccountabilityService = XAccountabilityService(api)

    /** Disk-backed queue that guarantees a report survives a weak-signal submit. */
    val reportOutbox = ReportOutboxRepository(context)

    /** Disk snapshot of the feed's first page, for instant cold-start + offline reads. */
    val feedCache = FeedCache(context)

    val locationService = LocationService(context)
    val googleSignIn = GoogleSignInHelper(context)

    /**
     * A pending issue id from an https://nammatn.in/issues/{id} App Link, set by
     * [app.nammatn.MainActivity] and consumed by the main navigation once the user
     * is authenticated. Held here (not in a ViewModel) so a link tapped while the
     * app is on the login screen survives until the session is ready.
     */
    val pendingDeepLinkIssueId = MutableStateFlow<Int?>(null)

    /**
     * The section of the pending issue to scroll to (e.g. [app.nammatn.core.di.DeepLinks.SECTION_X]
     * for an `/issues/{id}#x` link or an X notification). Set before
     * [pendingDeepLinkIssueId] and consumed with it.
     */
    val pendingDeepLinkSection = MutableStateFlow<String?>(null)

    /**
     * A pending navigation target from a launcher App Shortcut (long-press the icon)
     * or a share intent, set by [app.nammatn.MainActivity] and consumed by the main
     * navigation once authenticated — same survives-until-ready contract as
     * [pendingDeepLinkIssueId]. [PendingShortcut.ReportSensitive] pre-selects the
     * women-safety (sensitive) category; [PendingShortcut.Report] may also carry a
     * shared image (see [pendingSharedImage]).
     */
    val pendingShortcut = MutableStateFlow<PendingShortcut?>(null)

    /**
     * Image bytes shared into the app via an ACTION_SEND image intent, already read off
     * the incoming content Uri (and thus independent of any short-lived grant). Consumed
     * once by the report flow to pre-fill the photo, then cleared. Set alongside a
     * [PendingShortcut.Report] target.
     */
    val pendingSharedImage = MutableStateFlow<ByteArray?>(null)

    /**
     * Set when the user launched via the women-safety App Shortcut, so the report flow
     * opens with the sensitive category pre-selected. Consumed + cleared once by
     * ReportScreen (a dedicated flag rather than reading [pendingShortcut], which the
     * navigation effect clears as soon as it routes).
     */
    val pendingReportSensitive = MutableStateFlow(false)

    /**
     * A category slug pre-selected from Home's guided report-intent chips, e.g.
     * "Report a pothole" opens Report with `roads-potholes` already chosen.
     * Same "consume once, clear after" contract as [pendingReportSensitive].
     */
    val pendingReportCategory = MutableStateFlow<String?>(null)

    /**
     * A report pre-fill from a `https://nammatn.in/report?…` App Link or a "Report an
     * issue here" tap on a map facility (category, location, facility / mineral-asset
     * link). Same "consume once, clear after" contract as [pendingReportCategory].
     */
    val pendingReportPrefill = MutableStateFlow<ReportPrefill?>(null)

    /**
     * The latest `/app-config` response (null until first fetched). Drives the
     * blocking "Update required" gate (see RootNavHost) and exposes feature flags
     * to composables. Fetched once at app start via [refreshAppConfig].
     */
    val appConfig = MutableStateFlow<AppConfig?>(null)

    /** Convenience: a feature flag's value, defaulting to false when unset/absent. */
    fun featureEnabled(key: String): Boolean =
        appConfig.value?.featureFlags?.get(key) ?: false

    /** Fetches `/app-config` (best-effort: failures leave the gate open). */
    suspend fun refreshAppConfig() {
        runCatching { appConfigService.fetch() }.onSuccess { appConfig.value = it }
    }
}

val LocalAppContainer = staticCompositionLocalOf<AppContainer> {
    error("AppContainer not provided")
}

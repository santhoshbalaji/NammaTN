package app.nammatn

import android.app.Application
import android.os.StrictMode
import androidx.glance.appwidget.GlanceAppWidgetManager
import app.nammatn.core.di.AppContainer
import app.nammatn.core.fcm.NammaFirebaseMessagingService
import app.nammatn.data.outbox.ReportOutboxWorker
import app.nammatn.feature.wardalert.WardAlertWorker
import app.nammatn.feature.widget.HomeWidgetWorker
import app.nammatn.feature.widget.NammaWidget
import coil3.ImageLoader
import coil3.PlatformContext
import coil3.SingletonImageLoader
import coil3.disk.DiskCache
import coil3.disk.directory
import coil3.memory.MemoryCache
import coil3.network.okhttp.OkHttpNetworkFetcherFactory
import coil3.request.crossfade
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

class NammaTNApplication : Application(), SingletonImageLoader.Factory {
    lateinit var container: AppContainer
        private set

    private val appScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    override fun onCreate() {
        super.onCreate()
        // Debug-only: surfaces accidental main-thread disk/network hits (e.g. an
        // EncryptedSharedPreferences read done off a background thread) and leaked
        // closables in Logcat. Never enabled in release builds.
        if (BuildConfig.DEBUG) {
            StrictMode.setThreadPolicy(
                StrictMode.ThreadPolicy.Builder()
                    .detectDiskReads()
                    .detectDiskWrites()
                    .detectNetwork()
                    .penaltyLog()
                    .build()
            )
            StrictMode.setVmPolicy(
                StrictMode.VmPolicy.Builder()
                    .detectLeakedClosableObjects()
                    .penaltyLog()
                    .build()
            )
        }
        container = AppContainer(this)

        // Pre-create the push channel so FCM's default-channel meta-data resolves.
        NammaFirebaseMessagingService.ensureChannel(this)

        // Fetch the platform gate config (drives the "Update required" screen).
        appScope.launch { container.refreshAppConfig() }

        // Re-arm the opt-in ward-alert sweep if the user enabled it previously
        // (no-op when off — the feature is strictly opt-in, default disabled).
        WardAlertWorker.rescheduleIfEnabled(this)

        // Flush any reports queued on a previous (offline) session. WorkManager
        // applies the CONNECTED constraint; the count StateFlow lets the UI observe.
        if (container.reportOutbox.count.value > 0) {
            ReportOutboxWorker.schedule(this)
        }

        // If a home-screen widget is placed, (re)arm its periodic refresh and push a
        // fresh snapshot now. No widget → nothing scheduled (onEnabled handles the
        // first-add case). Best-effort; failures leave the last snapshot intact.
        appScope.launch {
            val hasWidget = runCatching {
                GlanceAppWidgetManager(this@NammaTNApplication)
                    .getGlanceIds(NammaWidget::class.java)
                    .isNotEmpty()
            }.getOrDefault(false)
            if (hasWidget) {
                HomeWidgetWorker.schedule(this@NammaTNApplication)
                HomeWidgetWorker.refresh(this@NammaTNApplication, this@NammaTNApplication)
            }
        }
    }

    // Bounded caches so a long-scrolling feed of report photos can't balloon
    // memory/storage: ~25% of app memory in RAM, capped at 100MB on disk.
    override fun newImageLoader(context: PlatformContext): ImageLoader =
        ImageLoader.Builder(context)
            .components { add(OkHttpNetworkFetcherFactory()) }
            .crossfade(true)
            .memoryCache {
                MemoryCache.Builder()
                    .maxSizePercent(context, 0.25)
                    .build()
            }
            .diskCache {
                DiskCache.Builder()
                    .directory(cacheDir.resolve("image_cache"))
                    .maxSizeBytes(100L * 1024 * 1024)
                    .build()
            }
            .build()
}

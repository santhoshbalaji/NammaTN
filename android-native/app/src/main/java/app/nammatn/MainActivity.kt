package app.nammatn

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.appcompat.app.AppCompatActivity
import androidx.compose.runtime.CompositionLocalProvider
import androidx.core.content.IntentCompat
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import app.nammatn.core.di.AppContainer
import app.nammatn.core.di.DeepLinkTarget
import app.nammatn.core.di.DeepLinks
import app.nammatn.core.di.LocalAppContainer
import app.nammatn.core.di.PendingShortcut
import app.nammatn.core.di.ShortcutActions
import app.nammatn.core.theme.NammaTNTheme
import app.nammatn.navigation.RootNavHost

// AppCompatActivity (a ComponentActivity subclass) so the per-app language switch
// works across API levels; setContent/Compose work unchanged underneath it.
class MainActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen()
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)

        val container = (application as NammaTNApplication).container

        // App Link / push-tap cold-start: capture the target; the main navigation
        // opens it once the session resolves (see MainScaffold). Skipped when the
        // activity is merely being recreated (rotation, language switch) — the
        // launching intent is redelivered then and must not re-open its target.
        if (savedInstanceState == null) handleDeepLink(intent, container)

        setContent {
            CompositionLocalProvider(LocalAppContainer provides container) {
                NammaTNTheme {
                    RootNavHost()
                }
            }
        }
    }

    // App Link tapped while the app is already running.
    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleDeepLink(intent, (application as NammaTNApplication).container)
    }

    private fun handleDeepLink(intent: Intent?, container: AppContainer) {
        if (intent == null) return
        when (intent.action) {
            // ── Launcher App Shortcuts (long-press the icon) ──────────────
            ShortcutActions.REPORT -> container.pendingShortcut.value = PendingShortcut.Report
            ShortcutActions.REPORT_SENSITIVE -> {
                container.pendingReportSensitive.value = true
                container.pendingShortcut.value = PendingShortcut.ReportSensitive
            }
            ShortcutActions.MY_REPORTS -> container.pendingShortcut.value = PendingShortcut.MyReports

            // ── Share-target: a photo shared into NammaTN starts a report ──
            Intent.ACTION_SEND -> handleSharedImage(intent, container)

            // ── App Links (/issues/{id}, /i/{id}, /report?…) and push taps ──
            // A background FCM push is shown by the system tray; tapping it starts
            // the LAUNCHER intent with the push data (issueId, type) in the extras
            // and no intent.data, so both sources are checked.
            else -> when (
                val target = DeepLinks.resolve(intent.dataString) { key ->
                    intent.extras?.let { b -> b.getString(key) ?: b.getInt(key, 0).takeIf { it > 0 } }
                }
            ) {
                is DeepLinkTarget.Issue -> {
                    container.pendingDeepLinkSection.value = target.section
                    container.pendingDeepLinkIssueId.value = target.id
                }
                is DeepLinkTarget.Report -> {
                    container.pendingReportPrefill.value = target.prefill.takeUnless { it.isEmpty }
                    container.pendingShortcut.value = PendingShortcut.Report
                }
                null -> Unit
            }
        }
    }

    /**
     * Reads the image shared via ACTION_SEND into memory (so it survives the
     * short-lived read grant) and routes to a pre-filled report. The bytes are picked
     * up once by the report flow; if the payload isn't a readable image we silently
     * ignore it rather than opening an empty report.
     */
    private fun handleSharedImage(intent: Intent, container: AppContainer) {
        if (intent.type?.startsWith("image/") != true) return
        val uri = IntentCompat.getParcelableExtra(intent, Intent.EXTRA_STREAM, Uri::class.java) ?: return
        val bytes = runCatching {
            contentResolver.openInputStream(uri)?.use { it.readBytes() }
        }.getOrNull()
        if (bytes != null && bytes.isNotEmpty()) {
            container.pendingSharedImage.value = bytes
            container.pendingShortcut.value = PendingShortcut.Report
        }
    }
}

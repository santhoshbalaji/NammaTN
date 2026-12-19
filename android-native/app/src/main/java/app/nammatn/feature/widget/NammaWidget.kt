package app.nammatn.feature.widget

import android.content.Context
import android.content.Intent
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.glance.GlanceId
import androidx.glance.GlanceModifier
import androidx.glance.GlanceTheme
import androidx.glance.Image
import androidx.glance.ImageProvider
import androidx.glance.LocalContext
import androidx.glance.action.clickable
import androidx.glance.appwidget.GlanceAppWidget
import androidx.glance.appwidget.GlanceAppWidgetReceiver
import androidx.glance.appwidget.action.actionStartActivity
import androidx.glance.appwidget.cornerRadius
import androidx.glance.appwidget.provideContent
import androidx.glance.background
import androidx.glance.layout.Alignment
import androidx.glance.layout.Box
import androidx.glance.layout.Column
import androidx.glance.layout.Row
import androidx.glance.layout.Spacer
import androidx.glance.layout.fillMaxSize
import androidx.glance.layout.fillMaxWidth
import androidx.glance.layout.height
import androidx.glance.layout.padding
import androidx.glance.layout.size
import androidx.glance.layout.width
import androidx.glance.text.FontWeight
import androidx.glance.text.Text
import androidx.glance.text.TextStyle
import androidx.glance.unit.ColorProvider
import app.nammatn.MainActivity
import app.nammatn.R
import app.nammatn.core.di.ShortcutActions

// Brand palette mirrored from core/theme/Color.kt — Glance composes outside the app's
// Compose theme, so the values are restated here as ColorProviders.
private val Primary = ColorProvider(Color(0xFFA00000))
private val PrimaryDeep = ColorProvider(Color(0xFF7A0000))
private val OnPrimary = ColorProvider(Color(0xFFFFFFFF))
private val OnPrimaryDim = ColorProvider(Color(0xCCFFFFFF))
private val AccentTint = ColorProvider(Color(0xFFCBD5E1))

/**
 * Home-screen Glance widget showing the citizen's "My reports" count and the number
 * of civic issues near them. It reads the snapshot [HomeWidgetRepository] keeps in
 * sync (written by the feed flow and a periodic [HomeWidgetWorker]); it never hits the
 * network itself, so it renders instantly and offline.
 *
 * Tapping "My reports" deep-links into the user's reports; tapping anywhere else opens
 * the app. A signed-out / no-data state invites the user to sign in and report. A
 * footer row of "Report" / "My reports" quick-action buttons is always shown so
 * either flow is one tap away, whether or not a snapshot has loaded yet.
 */
class NammaWidget : GlanceAppWidget() {

    override suspend fun provideGlance(context: Context, id: GlanceId) {
        // Read once, off Glance's own state, before composing. SharedPreferences reads
        // are cheap and provideContent re-runs whenever updateAll() is called.
        val snapshot = HomeWidgetRepository(context).read()
        provideContent {
            GlanceTheme {
                WidgetContent(snapshot)
            }
        }
    }
}

/** Builds an intent that opens [MainActivity] with the given shortcut [action]. */
private fun openAppIntent(context: Context, action: String? = null): Intent =
    Intent(context, MainActivity::class.java).apply {
        if (action != null) this.action = action
        flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
    }

@androidx.compose.runtime.Composable
private fun WidgetContent(snapshot: HomeWidgetSnapshot) {
    val context = LocalContext.current
    Column(
        modifier = GlanceModifier
            .fillMaxSize()
            .background(Primary)
            .cornerRadius(20.dp)
            .padding(16.dp)
            .clickable(actionStartActivity(openAppIntent(context))),
        verticalAlignment = Alignment.Top,
    ) {
        Header()
        Spacer(GlanceModifier.height(12.dp))
        if (snapshot.signedIn && snapshot.hasData) {
            SignedInBody(snapshot)
        } else {
            EmptyBody()
        }
        Spacer(GlanceModifier.height(10.dp))
        ActionRow()
    }
}

/**
 * Quick-action footer: "Report" launches a fresh report straight from the home
 * screen; "My reports" jumps to the citizen's own report list. Both bypass the
 * whole-widget tap-to-open behaviour with their own [actionStartActivity].
 */
@androidx.compose.runtime.Composable
private fun ActionRow() {
    val context = LocalContext.current
    Row(modifier = GlanceModifier.fillMaxWidth()) {
        ActionButton(
            icon = R.drawable.ic_widget_report,
            label = context.getString(R.string.widget_action_report),
            modifier = GlanceModifier.defaultWeight(),
            intent = openAppIntent(context, ShortcutActions.REPORT),
        )
        Spacer(GlanceModifier.width(8.dp))
        ActionButton(
            icon = R.drawable.ic_widget_my_reports,
            label = context.getString(R.string.widget_my_reports),
            modifier = GlanceModifier.defaultWeight(),
            intent = openAppIntent(context, ShortcutActions.MY_REPORTS),
        )
    }
}

@androidx.compose.runtime.Composable
private fun ActionButton(
    icon: Int,
    label: String,
    modifier: GlanceModifier,
    intent: Intent,
) {
    Row(
        modifier = modifier
            .background(PrimaryDeep)
            .cornerRadius(12.dp)
            .padding(horizontal = 10.dp, vertical = 8.dp)
            .clickable(actionStartActivity(intent)),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Image(
            provider = ImageProvider(icon),
            contentDescription = label,
            modifier = GlanceModifier.size(16.dp),
        )
        Spacer(GlanceModifier.width(6.dp))
        Text(
            text = label,
            maxLines = 1,
            style = TextStyle(color = OnPrimary, fontSize = 12.sp, fontWeight = FontWeight.Medium),
        )
    }
}

@androidx.compose.runtime.Composable
private fun Header() {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Image(
            provider = ImageProvider(R.drawable.ic_splash_logo),
            contentDescription = null,
            modifier = GlanceModifier.size(20.dp),
        )
        Spacer(GlanceModifier.width(8.dp))
        Text(
            text = "NammaTN",
            style = TextStyle(color = OnPrimary, fontSize = 15.sp, fontWeight = FontWeight.Bold),
        )
    }
}

@androidx.compose.runtime.Composable
private fun SignedInBody(snapshot: HomeWidgetSnapshot) {
    val context = LocalContext.current
    Row(modifier = GlanceModifier.fillMaxWidth()) {
        StatTile(
            value = snapshot.myReports,
            label = context.getString(R.string.widget_my_reports),
            modifier = GlanceModifier.defaultWeight(),
            onClick = openAppIntent(context, ShortcutActions.MY_REPORTS),
        )
        Spacer(GlanceModifier.width(10.dp))
        StatTile(
            value = snapshot.nearCount,
            label = snapshot.locationLabel
                ?.takeIf { it.isNotBlank() }
                ?.let { context.getString(R.string.widget_near_label, it) }
                ?: context.getString(R.string.widget_near_me),
            modifier = GlanceModifier.defaultWeight(),
            onClick = null,
        )
    }
}

@androidx.compose.runtime.Composable
private fun StatTile(
    value: Int,
    label: String,
    modifier: GlanceModifier,
    onClick: Intent?,
) {
    var box = GlanceModifier
        .background(PrimaryDeep)
        .cornerRadius(14.dp)
        .padding(horizontal = 12.dp, vertical = 12.dp)
    if (onClick != null) {
        box = box.clickable(actionStartActivity(onClick))
    }
    Column(modifier = modifier.then(box)) {
        Text(
            text = value.toString(),
            style = TextStyle(color = AccentTint, fontSize = 26.sp, fontWeight = FontWeight.Bold),
        )
        Spacer(GlanceModifier.height(2.dp))
        Text(
            text = label,
            maxLines = 1,
            style = TextStyle(color = OnPrimaryDim, fontSize = 12.sp),
        )
    }
}

@androidx.compose.runtime.Composable
private fun EmptyBody() {
    val context = LocalContext.current
    Box(
        modifier = GlanceModifier
            .fillMaxWidth()
            .background(PrimaryDeep)
            .cornerRadius(14.dp)
            .padding(14.dp),
        contentAlignment = Alignment.CenterStart,
    ) {
        Column {
            Text(
                text = context.getString(R.string.widget_signed_out),
                style = TextStyle(color = OnPrimary, fontSize = 14.sp, fontWeight = FontWeight.Medium),
            )
            Spacer(GlanceModifier.height(4.dp))
            Text(
                text = context.getString(R.string.widget_tap_to_report),
                style = TextStyle(color = OnPrimaryDim, fontSize = 13.sp),
            )
        }
    }
}

class NammaWidgetReceiver : GlanceAppWidgetReceiver() {
    override val glanceAppWidget: GlanceAppWidget = NammaWidget()

    override fun onEnabled(context: Context) {
        super.onEnabled(context)
        // Begin the periodic background refresh as soon as the first widget is added.
        HomeWidgetWorker.schedule(context)
    }

    override fun onDisabled(context: Context) {
        super.onDisabled(context)
        // No widgets left — stop the periodic refresh.
        HomeWidgetWorker.cancel(context)
    }
}

package app.nammatn.feature.xaccountability

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.ClipData
import android.content.ClipboardManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import androidx.core.content.FileProvider
import app.nammatn.MainActivity
import androidx.core.net.toUri
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import java.io.File

/**
 * Signals that the citizen picked a target in the "Post on X with image" share
 * sheet (Android's closest equivalent to a completed share), carrying the issue id.
 */
object XShareEvents {
    private val _chosen = MutableSharedFlow<Int>(extraBufferCapacity = 4)
    val chosen: SharedFlow<Int> = _chosen.asSharedFlow()

    internal fun emit(issueId: Int) {
        _chosen.tryEmit(issueId)
    }
}

/**
 * Receives the chooser's "target chosen" callback (an explicit, non-exported
 * receiver, so only our own PendingIntent can reach it).
 */
class XShareChosenReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val id = intent.getIntExtra(EXTRA_ISSUE_ID, 0)
        if (id > 0) XShareEvents.emit(id)
    }

    companion object {
        const val EXTRA_ISSUE_ID = "app.nammatn.extra.X_SHARE_ISSUE_ID"
    }
}

/** Platform glue for the X section: open links, share the image, copy text. */
object XShare {

    /**
     * Opens [url] with ACTION_VIEW: the X app handles x.com links when installed,
     * the browser otherwise.
     */
    fun openExternal(context: Context, url: String): Boolean = runCatching {
        context.startActivity(
            Intent(Intent.ACTION_VIEW, url.toUri()).addCategory(Intent.CATEGORY_BROWSABLE),
        )
    }.isSuccess

    /**
     * Opens the system share sheet with the PNG and `"{text}\n{url}"`; the citizen
     * picks X. [XShareEvents] fires when a target is chosen.
     */
    fun shareImage(context: Context, issueId: Int, file: File, text: String, chooserTitle: String): Boolean = runCatching {
        val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
        val send = Intent(Intent.ACTION_SEND).apply {
            type = "image/png"
            putExtra(Intent.EXTRA_STREAM, uri)
            putExtra(Intent.EXTRA_TEXT, text)
            clipData = ClipData.newRawUri(null, uri)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        }
        val callback = PendingIntent.getBroadcast(
            context,
            issueId,
            Intent(context, XShareChosenReceiver::class.java).putExtra(XShareChosenReceiver.EXTRA_ISSUE_ID, issueId),
            // Mutable so the chooser can attach EXTRA_CHOSEN_COMPONENT; the intent is explicit.
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE,
        )
        val chooser = Intent.createChooser(send, chooserTitle, callback.intentSender).apply {
            // NammaTN itself accepts shared images (to start a report); keep it out
            // of its own "Post on X" share sheet.
            putExtra(
                Intent.EXTRA_EXCLUDE_COMPONENTS,
                arrayOf(ComponentName(context, MainActivity::class.java)),
            )
        }
        context.startActivity(chooser)
    }.isSuccess

    fun copy(context: Context, label: String, text: String): Boolean = runCatching {
        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        cm.setPrimaryClip(ClipData.newPlainText(label, text))
    }.isSuccess
}

package app.nammatn.feature.profile

import android.Manifest
import android.content.Intent
import android.net.Uri
import android.os.Build
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.Logout
import androidx.compose.material.icons.filled.Block
import androidx.compose.material.icons.filled.Description
import androidx.compose.material.icons.filled.Download
import androidx.compose.material.icons.filled.Feedback
import androidx.compose.material.icons.filled.Gavel
import androidx.compose.material.icons.filled.Language
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.NotificationsActive
import androidx.compose.material.icons.filled.PrivacyTip
import androidx.compose.material.icons.outlined.DeleteForever
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SnackbarResult
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.annotation.StringRes
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.core.theme.Brand
import app.nammatn.data.model.AuthUser
import app.nammatn.feature.auth.SessionViewModel
import app.nammatn.feature.feed.IssueCard
import app.nammatn.feature.wardalert.WardAlertPreferences
import app.nammatn.feature.wardalert.WardAlertWorker
import app.nammatn.ui.EmptyState
import app.nammatn.ui.containerViewModel
import coil3.compose.AsyncImage
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.isGranted
import com.google.accompanist.permissions.rememberPermissionState
import kotlinx.coroutines.launch

@OptIn(ExperimentalMaterial3Api::class, ExperimentalPermissionsApi::class)
@Composable
fun ProfileScreen(
    session: SessionViewModel,
    onOpenIssue: (Int) -> Unit,
    onOpenBlockedAccounts: () -> Unit = {},
    /** Opens "Share feedback"; null hides the row (feature flag off). */
    onOpenFeedback: (() -> Unit)? = null,
) {
    val vm: ProfileViewModel = containerViewModel { ProfileViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()
    val user = session.currentUser
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val snackbar = remember { SnackbarHostState() }

    val locationPermission = rememberPermissionState(Manifest.permission.ACCESS_FINE_LOCATION)
    // POST_NOTIFICATIONS only exists on API 33+; pre-33 it's implicitly granted.
    val notificationsPermission = rememberPermissionState(
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            Manifest.permission.POST_NOTIFICATIONS
        } else {
            Manifest.permission.ACCESS_NETWORK_STATE
        },
    )

    var showDeleteDialog by remember { mutableStateOf(false) }
    // Ward-alert opt-in (default OFF, read from the persisted preference).
    var wardAlertsOn by remember { mutableStateOf(WardAlertPreferences(context).enabled) }

    fun requestLocation() {
        if (locationPermission.status.isGranted) {
            vm.detectLocation { session.refreshUser() }
        } else {
            locationPermission.launchPermissionRequest()
        }
    }

    /**
     * Handles the ward-alert switch. Enabling requires a saved district (so we know the
     * ward) and notification permission; both missing-prerequisite paths surface a
     * snackbar and leave the switch off. Disabling cancels the periodic work.
     */
    fun onToggleWardAlerts(enable: Boolean) {
        if (!enable) {
            WardAlertWorker.disable(context)
            wardAlertsOn = false
            return
        }
        if (user?.districtId == null) {
            scope.launch { snackbar.showSnackbar(context.getString(R.string.ward_alert_needs_location)) }
            return
        }
        if (!notificationsPermission.status.isGranted) {
            notificationsPermission.launchPermissionRequest()
            scope.launch { snackbar.showSnackbar(context.getString(R.string.ward_alert_needs_notifications)) }
            return
        }
        WardAlertWorker.enable(context)
        wardAlertsOn = true
        scope.launch { snackbar.showSnackbar(context.getString(R.string.ward_alert_enabled_toast)) }
    }

    // Download my data → save to Downloads, then offer to share via a snackbar action.
    fun onDownloadData() {
        vm.exportData { result ->
            scope.launch {
                when (result) {
                    is ExportResult.Saved -> {
                        val outcome = snackbar.showSnackbar(
                            message = context.getString(R.string.profile_export_saved, result.fileName),
                            actionLabel = context.getString(R.string.profile_export_share),
                        )
                        if (outcome == SnackbarResult.ActionPerformed) {
                            shareExport(context, result.uri)
                        }
                    }
                    is ExportResult.Failed -> snackbar.showSnackbar(
                        result.message ?: context.getString(R.string.profile_export_failed),
                    )
                }
            }
        }
    }

    if (showDeleteDialog) {
        DeleteAccountDialog(
            deleting = ui.deletingAccount,
            onConfirm = {
                vm.deleteAccount(
                    onDeleted = {
                        showDeleteDialog = false
                        // Account is gone server-side — wipe the local session and
                        // drop back to login (RootNavHost swaps to the auth flow).
                        session.clearSessionAfterAccountDeletion()
                    },
                    onError = { msg ->
                        showDeleteDialog = false
                        scope.launch {
                            snackbar.showSnackbar(msg ?: context.getString(R.string.profile_delete_failed))
                        }
                    },
                )
            },
            onDismiss = { if (!ui.deletingAccount) showDeleteDialog = false },
        )
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.profile_title), fontWeight = FontWeight.Bold) },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = MaterialTheme.colorScheme.background,
                ),
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .background(MaterialTheme.colorScheme.background)
                .padding(padding),
            contentPadding = PaddingValues(start = 16.dp, end = 16.dp, bottom = 96.dp, top = 8.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            item { HeaderCard(user) }

            // Re-register the push token after a language switch so the server sends
            // push copy in the new language (DeviceRegistration.locale).
            item { LanguageCard(onToggled = session::registerPushToken) }

            item {
                LocationCard(
                    user = user,
                    detecting = ui.detecting,
                    resolvedSummary = ui.resolved?.summary,
                    error = ui.locationError,
                    onDetect = { requestLocation() },
                )
            }

            item {
                WardAlertCard(
                    enabled = wardAlertsOn,
                    onToggle = ::onToggleWardAlerts,
                )
            }

            item {
                Text(
                    stringResource(R.string.profile_my_reports),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                    modifier = Modifier.padding(top = 4.dp),
                )
            }

            when {
                ui.reportsLoading -> item {
                    Box(Modifier.fillMaxWidth().padding(vertical = 32.dp), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator(color = Brand.Primary)
                    }
                }
                ui.myReports.isEmpty() -> item {
                    EmptyState(
                        icon = Icons.Filled.Description,
                        title = stringResource(R.string.profile_no_reports_title),
                        message = stringResource(R.string.profile_no_reports_message),
                    )
                }
                else -> items(ui.myReports, key = { it.id }) { issue ->
                    IssueCard(issue = issue, onClick = { onOpenIssue(issue.id) })
                }
            }

            item {
                Text(
                    stringResource(R.string.profile_about_legal),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                    modifier = Modifier.padding(top = 8.dp),
                )
            }

            item {
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(18.dp),
                    colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
                    elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
                ) {
                    Column {
                        LegalRow(Icons.Filled.PrivacyTip, stringResource(R.string.profile_privacy)) {
                            openUrl(context, "https://nammatn.in/privacy")
                        }
                        LegalRow(Icons.Filled.Description, stringResource(R.string.profile_terms)) {
                            openUrl(context, "https://nammatn.in/terms")
                        }
                        LegalRow(Icons.Filled.Gavel, stringResource(R.string.profile_disclaimer)) {
                            openUrl(context, "https://nammatn.in/disclaimer")
                        }
                        if (onOpenFeedback != null) {
                            LegalRow(Icons.Filled.Feedback, stringResource(R.string.feedback_entry), onClick = onOpenFeedback)
                        }
                    }
                }
            }

            // What NammaTN is (and is not): an independent platform, not a
            // government grievance channel — same line as the web landing page.
            item {
                Text(
                    stringResource(R.string.platform_disclaimer),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(horizontal = 4.dp),
                )
            }

            item {
                Text(
                    stringResource(R.string.profile_data_account),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                    modifier = Modifier.padding(top = 8.dp),
                )
            }

            item {
                DataAndAccountCard(
                    exporting = ui.exporting,
                    deleting = ui.deletingAccount,
                    onDownload = ::onDownloadData,
                    onBlockedAccounts = onOpenBlockedAccounts,
                    onDelete = { showDeleteDialog = true },
                )
            }

            item {
                OutlinedButton(
                    onClick = { session.logout() },
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(top = 8.dp),
                    shape = RoundedCornerShape(14.dp),
                    colors = ButtonDefaults.outlinedButtonColors(contentColor = Brand.Primary),
                ) {
                    Icon(Icons.AutoMirrored.Filled.Logout, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.size(8.dp))
                    Text(stringResource(R.string.profile_sign_out), fontWeight = FontWeight.SemiBold)
                }
            }
        }
    }
}

/**
 * DPDP data-rights surface: download a full copy of the user's data, or permanently
 * delete the account. Delete is rendered in the error colour to signal it's
 * destructive; both rows show a spinner while their request is in flight.
 */
@Composable
private fun DataAndAccountCard(
    exporting: Boolean,
    deleting: Boolean,
    onDownload: () -> Unit,
    onBlockedAccounts: () -> Unit,
    onDelete: () -> Unit,
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column {
            ActionRow(
                icon = Icons.Filled.Download,
                title = stringResource(R.string.profile_download_data),
                subtitle = stringResource(R.string.profile_download_data_desc),
                busy = exporting,
                enabled = !exporting,
                tint = MaterialTheme.colorScheme.onSurface,
                onClick = onDownload,
            )
            ActionRow(
                icon = Icons.Filled.Block,
                title = stringResource(R.string.profile_blocked_accounts),
                subtitle = stringResource(R.string.profile_blocked_accounts_desc),
                busy = false,
                enabled = true,
                tint = MaterialTheme.colorScheme.onSurface,
                onClick = onBlockedAccounts,
            )
            ActionRow(
                icon = Icons.Outlined.DeleteForever,
                title = stringResource(R.string.profile_delete_account),
                subtitle = stringResource(R.string.profile_delete_account_desc),
                busy = deleting,
                enabled = !deleting,
                tint = MaterialTheme.colorScheme.error,
                onClick = onDelete,
            )
        }
    }
}

@Composable
private fun ActionRow(
    icon: ImageVector,
    title: String,
    subtitle: String,
    busy: Boolean,
    enabled: Boolean,
    tint: Color,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(enabled = enabled, onClick = onClick)
            .padding(16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.size(24.dp), contentAlignment = Alignment.Center) {
            if (busy) {
                CircularProgressIndicator(
                    modifier = Modifier.size(20.dp),
                    strokeWidth = 2.dp,
                    color = tint,
                )
            } else {
                Icon(icon, contentDescription = null, tint = tint, modifier = Modifier.size(22.dp))
            }
        }
        Spacer(Modifier.size(14.dp))
        Column(Modifier.weight(1f)) {
            Text(
                title,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
                color = tint,
            )
            Spacer(Modifier.size(2.dp))
            Text(
                subtitle,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun DeleteAccountDialog(
    deleting: Boolean,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        icon = {
            Icon(
                Icons.Outlined.DeleteForever,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.error,
            )
        },
        title = { Text(stringResource(R.string.profile_delete_dialog_title)) },
        text = { Text(stringResource(R.string.profile_delete_dialog_body)) },
        confirmButton = {
            TextButton(onClick = onConfirm, enabled = !deleting) {
                if (deleting) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(18.dp),
                        strokeWidth = 2.dp,
                        color = MaterialTheme.colorScheme.error,
                    )
                } else {
                    Text(
                        stringResource(R.string.profile_delete_confirm),
                        color = MaterialTheme.colorScheme.error,
                        fontWeight = FontWeight.SemiBold,
                    )
                }
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss, enabled = !deleting) {
                Text(stringResource(R.string.profile_delete_cancel))
            }
        },
    )
}

/** Shares the saved data-export file via the system share sheet. */
private fun shareExport(context: android.content.Context, uri: Uri) {
    runCatching {
        val intent = Intent(Intent.ACTION_SEND).apply {
            type = "application/json"
            putExtra(Intent.EXTRA_STREAM, uri)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        }
        context.startActivity(Intent.createChooser(intent, null))
    }
}

@Composable
private fun HeaderCard(user: AuthUser?) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Row(
            modifier = Modifier.padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            val avatar = user?.avatarUrl
            if (avatar != null) {
                AsyncImage(
                    model = avatar,
                    contentDescription = null,
                    contentScale = ContentScale.Crop,
                    modifier = Modifier
                        .size(64.dp)
                        .clip(CircleShape)
                        .background(MaterialTheme.colorScheme.surfaceVariant),
                )
            } else {
                Box(
                    modifier = Modifier
                        .size(64.dp)
                        .clip(CircleShape)
                        .background(Brand.Primary),
                    contentAlignment = Alignment.Center,
                ) {
                    Text(
                        user?.initials ?: "?",
                        color = Color.White,
                        fontSize = 24.sp,
                        fontWeight = FontWeight.Bold,
                    )
                }
            }

            Spacer(Modifier.size(14.dp))

            Column(Modifier.weight(1f)) {
                Text(
                    user?.displayName?.takeIf { it.isNotBlank() } ?: stringResource(R.string.profile_citizen),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                if (!user?.email.isNullOrBlank()) {
                    Spacer(Modifier.size(2.dp))
                    Text(
                        user!!.email,
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                val role = roleLabelRes(user)
                if (role != null) {
                    Spacer(Modifier.size(8.dp))
                    RoleChip(role)
                }
            }
        }
    }
}

@StringRes
private fun roleLabelRes(user: AuthUser?): Int? = when {
    user == null -> null
    user.isAdmin -> R.string.profile_role_admin
    user.roles.contains("official") -> R.string.profile_role_official
    user.roles.contains("representative") -> R.string.profile_role_representative
    else -> null
}

@Composable
private fun RoleChip(@StringRes label: Int) {
    Box(
        modifier = Modifier
            .clip(RoundedCornerShape(8.dp))
            .background(Brand.AccentSoft)
            .padding(horizontal = 10.dp, vertical = 4.dp),
    ) {
        Text(
            stringResource(label),
            style = MaterialTheme.typography.labelMedium,
            color = Brand.AccentHover,
            fontWeight = FontWeight.SemiBold,
        )
    }
}

/**
 * Language toggle (English ⇄ தமிழ்). Tapping flips the app locale via AppCompat's
 * per-app locales, which persists the choice and recreates the activity so every
 * string re-resolves. Wired here because Profile is the natural "settings" surface.
 */
@Composable
private fun LanguageCard(onToggled: () -> Unit = {}) {
    val tamil = LocaleManager.isTamil()
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .clickable {
                    LocaleManager.toggle()
                    onToggled()
                }
                .padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                Icons.Filled.Language,
                contentDescription = null,
                tint = Brand.Primary,
                modifier = Modifier.size(20.dp),
            )
            Spacer(Modifier.size(12.dp))
            Text(
                stringResource(R.string.profile_language),
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
                modifier = Modifier.weight(1f),
            )
            Text(
                stringResource(if (tamil) R.string.language_tamil else R.string.language_english),
                style = MaterialTheme.typography.bodyMedium,
                color = Brand.Primary,
                fontWeight = FontWeight.SemiBold,
            )
        }
    }
}

@Composable
private fun LocationCard(
    user: AuthUser?,
    detecting: Boolean,
    resolvedSummary: String?,
    error: String?,
    onDetect: () -> Unit,
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(16.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    Icons.Filled.LocationOn,
                    contentDescription = null,
                    tint = Brand.Primary,
                    modifier = Modifier.size(18.dp),
                )
                Spacer(Modifier.size(6.dp))
                Text(
                    stringResource(R.string.profile_your_location),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                )
            }

            Spacer(Modifier.size(8.dp))
            Text(
                user?.locationLabel ?: stringResource(R.string.profile_no_location),
                style = MaterialTheme.typography.bodyLarge,
                color = if (user?.locationLabel != null) MaterialTheme.colorScheme.onSurface
                else MaterialTheme.colorScheme.onSurfaceVariant,
            )
            if (!user?.assemblyConstituencyName.isNullOrBlank()) {
                Spacer(Modifier.size(2.dp))
                Text(
                    stringResource(R.string.profile_location_ac, user!!.assemblyConstituencyName!!),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }

            if (resolvedSummary != null) {
                Spacer(Modifier.size(8.dp))
                Text(
                    stringResource(R.string.profile_location_saved, resolvedSummary),
                    style = MaterialTheme.typography.labelMedium,
                    color = Brand.Primary,
                    fontWeight = FontWeight.SemiBold,
                )
            }
            if (error != null) {
                Spacer(Modifier.size(8.dp))
                Text(
                    error,
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.error,
                )
            }

            Spacer(Modifier.size(14.dp))
            Button(
                onClick = onDetect,
                enabled = !detecting,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Brand.Primary,
                    contentColor = Color.White,
                ),
            ) {
                if (detecting) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(18.dp),
                        strokeWidth = 2.dp,
                        color = Color.White,
                    )
                    Spacer(Modifier.size(8.dp))
                    Text(stringResource(R.string.profile_detecting), fontWeight = FontWeight.SemiBold)
                } else {
                    Icon(Icons.Filled.MyLocation, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.size(8.dp))
                    Text(stringResource(R.string.profile_detect_location), fontWeight = FontWeight.SemiBold)
                }
            }
        }
    }
}

/**
 * Opt-in ward-alert toggle. Strictly off by default; a clear rationale explains that
 * NammaTN checks for new nearby issues in the background. The actual prerequisite
 * checks (saved district + notification permission) live in the screen's handler so
 * they can surface a snackbar and keep the switch honest.
 */
@Composable
private fun WardAlertCard(
    enabled: Boolean,
    onToggle: (Boolean) -> Unit,
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(16.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    Icons.Filled.NotificationsActive,
                    contentDescription = null,
                    tint = Brand.Primary,
                    modifier = Modifier.size(20.dp),
                )
                Spacer(Modifier.size(10.dp))
                Text(
                    stringResource(R.string.ward_alert_title),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                    modifier = Modifier.weight(1f),
                )
                Switch(
                    checked = enabled,
                    onCheckedChange = onToggle,
                    colors = SwitchDefaults.colors(
                        checkedThumbColor = Color.White,
                        checkedTrackColor = Brand.Primary,
                    ),
                )
            }
            Spacer(Modifier.size(8.dp))
            Text(
                stringResource(R.string.ward_alert_desc),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Spacer(Modifier.size(6.dp))
            Text(
                stringResource(R.string.ward_alert_rationale),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.outline,
            )
        }
    }
}

@Composable
private fun LegalRow(icon: ImageVector, label: String, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = 16.dp)
            .height(52.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(
            icon,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.size(20.dp),
        )
        Spacer(Modifier.size(14.dp))
        Text(
            label,
            style = MaterialTheme.typography.bodyLarge,
            modifier = Modifier.weight(1f),
        )
    }
}

private fun openUrl(context: android.content.Context, url: String) {
    runCatching {
        context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
    }
}

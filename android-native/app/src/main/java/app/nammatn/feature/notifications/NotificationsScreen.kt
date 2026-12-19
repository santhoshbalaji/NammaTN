package app.nammatn.feature.notifications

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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.NotificationsNone
import androidx.compose.material.icons.filled.TaskAlt
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.di.DeepLinks
import app.nammatn.core.theme.Brand
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.data.model.NotificationItem
import app.nammatn.data.model.localizedBody
import app.nammatn.data.model.localizedTitle
import app.nammatn.ui.EmptyState
import app.nammatn.ui.ErrorState
import app.nammatn.ui.LoadingState
import app.nammatn.ui.containerViewModel
import app.nammatn.ui.relativeTime

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun NotificationsScreen(onOpenIssue: (id: Int, section: String?) -> Unit) {
    val vm: NotificationsViewModel = containerViewModel { NotificationsViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.notifications_title), fontWeight = FontWeight.Bold) },
                actions = {
                    if (ui.unreadCount > 0) {
                        TextButton(onClick = vm::markAllRead) {
                            Text(stringResource(R.string.notifications_mark_all_read), color = Brand.Primary, fontWeight = FontWeight.SemiBold)
                        }
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = MaterialTheme.colorScheme.surface,
                    titleContentColor = Brand.Ink,
                ),
            )
        },
    ) { padding ->
        PullToRefreshBox(
            isRefreshing = ui.refreshing,
            onRefresh = vm::refresh,
            modifier = Modifier
                .fillMaxSize()
                .padding(padding),
        ) {
            when {
                ui.loading -> LoadingState(Modifier.fillMaxSize())

                ui.error != null && ui.items.isEmpty() -> ErrorState(
                    message = ui.error!!,
                    modifier = Modifier.fillMaxSize(),
                    onRetry = { vm.load() },
                )

                ui.items.isEmpty() -> EmptyState(
                    icon = Icons.Filled.NotificationsNone,
                    title = stringResource(R.string.notifications_empty_title),
                    message = stringResource(R.string.notifications_empty_message),
                    modifier = Modifier.fillMaxSize(),
                )

                else -> LazyColumn(
                    modifier = Modifier.fillMaxSize(),
                    contentPadding = PaddingValues(vertical = 8.dp, horizontal = 12.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    items(ui.items, key = { it.id }) { item ->
                        NotificationRow(
                            item = item,
                            onClick = {
                                if (!item.read) vm.markRead(item.id)
                                // X notifications open the issue at its X section.
                                item.issueId?.let { onOpenIssue(it, DeepLinks.sectionForNotificationType(item.type)) }
                            },
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun NotificationRow(item: NotificationItem, onClick: () -> Unit) {
    val unread = !item.read
    val tamil = LocaleManager.isTamil()
    val title = item.localizedTitle(tamil)
    val body = item.localizedBody(tamil)
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.medium)
            .background(if (unread) Brand.PrimarySoft else MaterialTheme.colorScheme.surface)
            .clickable(onClick = onClick)
            .padding(14.dp),
        verticalAlignment = Alignment.Top,
    ) {
        IconBadge(type = item.type)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                title,
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.Bold,
                color = Brand.Ink,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            if (body.isNotBlank()) {
                Spacer(Modifier.size(2.dp))
                Text(
                    body,
                    style = MaterialTheme.typography.bodyMedium,
                    color = Brand.Ink2,
                    maxLines = 3,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Spacer(Modifier.size(4.dp))
            Text(
                relativeTime(item.createdAt, stringResource(R.string.time_just_now)),
                style = MaterialTheme.typography.labelSmall,
                color = Brand.Ink2,
            )
        }
        if (unread) {
            Spacer(Modifier.width(8.dp))
            Box(
                Modifier
                    .padding(top = 6.dp)
                    .size(9.dp)
                    .clip(CircleShape)
                    .background(Brand.Primary),
            )
        }
    }
}

@Composable
private fun IconBadge(type: String) {
    Box(
        Modifier
            .size(40.dp)
            .clip(CircleShape)
            .background(Brand.PrimarySoft),
        contentAlignment = Alignment.Center,
    ) {
        if (type == "x_official_response") {
            // An official replied on X: the plain "𝕏" glyph (not the X logo asset).
            Text(
                "𝕏",
                color = Brand.Primary,
                fontSize = 18.sp,
                fontWeight = FontWeight.Black,
            )
        } else {
            Icon(
                iconFor(type),
                contentDescription = null,
                tint = Brand.Primary,
                modifier = Modifier.size(22.dp),
            )
        }
    }
}

private fun iconFor(type: String): ImageVector {
    val t = type.lowercase()
    return when {
        // Time to post the next escalation on X: a megaphone.
        t == "x_escalation_due" -> Icons.Filled.Campaign
        "vote" in t || "confirm" in t -> Icons.Filled.CheckCircle
        "fix" in t || "resolv" in t -> Icons.Filled.TaskAlt
        else -> Icons.Filled.Notifications
    }
}

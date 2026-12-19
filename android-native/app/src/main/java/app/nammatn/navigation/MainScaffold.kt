package app.nammatn.navigation

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ListAlt
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Insights
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.Icon
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import android.os.Build
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.isGranted
import com.google.accompanist.permissions.rememberPermissionState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.nammatn.R
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import androidx.navigation.NavType
import app.nammatn.core.di.DeepLinks
import app.nammatn.core.di.LocalAppContainer
import app.nammatn.core.di.PendingShortcut
import app.nammatn.core.theme.Brand
import app.nammatn.feature.activity.ActivityScreen
import app.nammatn.feature.auth.SessionViewModel
import app.nammatn.feature.auth.SessionState
import app.nammatn.feature.detail.IssueDetailScreen
import app.nammatn.feature.feed.FeedScreen
import app.nammatn.feature.feedback.FeedbackScreen
import app.nammatn.feature.map.IssuesMapScreen
import app.nammatn.feature.moderation.BlockedAccountsScreen
import app.nammatn.feature.notifications.NotificationsScreen
import app.nammatn.feature.profile.ProfileScreen
import app.nammatn.feature.report.ReportScreen

@OptIn(ExperimentalPermissionsApi::class)
@Composable
fun MainScaffold(session: SessionViewModel) {
    val sessionState by session.state.collectAsStateWithLifecycle()
    val isAuthenticated = sessionState is SessionState.Authed
    val nav = rememberNavController()
    val backStack by nav.currentBackStackEntryAsState()
    val currentRoute = backStack?.destination?.route
    val showBars = currentRoute in Routes.topLevel

    fun openDetail(id: Int) = nav.navigate(Routes.issueDetail(id))
    fun openDetailAt(id: Int, section: String?) = nav.navigate(Routes.issueDetail(id, section))

    // Push setup (once authenticated): on Android 13+ ask for POST_NOTIFICATIONS,
    // then register the FCM token. Both are no-ops without push configured.
    if (isAuthenticated && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
        val notifPermission = rememberPermissionState(
            android.Manifest.permission.POST_NOTIFICATIONS,
        ) { session.registerPushToken() }
        LaunchedEffect(Unit) {
            if (notifPermission.status.isGranted) session.registerPushToken()
            else notifPermission.launchPermissionRequest()
        }
    } else if (isAuthenticated) {
        LaunchedEffect(Unit) { session.registerPushToken() }
    }

    // Open an issue from an https://nammatn.in/issues/{id} App Link. MainScaffold
    // only exists once authenticated, so a link captured on the login screen is
    // applied here the moment the session is ready. The LaunchedEffect body runs
    // after the NavHost graph is attached, so the navigate call is always safe.
    val container = LocalAppContainer.current
    val pendingDeepLink by container.pendingDeepLinkIssueId.collectAsStateWithLifecycle()
    LaunchedEffect(pendingDeepLink) {
        val id = pendingDeepLink ?: return@LaunchedEffect
        openDetailAt(id, container.pendingDeepLinkSection.value)
        container.pendingDeepLinkSection.value = null
        container.pendingDeepLinkIssueId.value = null
    }

    // Launcher App Shortcuts + share-target: route to the report flow (the report
    // screen itself consumes any pre-selected sensitive category / shared image) or
    // to the user's reports. Same "survives until session ready" contract as the App
    // Link above, since MainScaffold only exists once authenticated.
    // Private product feedback (PR #167) is behind the server's `productFeedback`
    // flag (fail-closed by default), exactly like the web footer link.
    val appConfig by container.appConfig.collectAsStateWithLifecycle()
    val feedbackEnabled = appConfig?.featureFlags?.get("productFeedback") == true

    val pendingShortcut by container.pendingShortcut.collectAsStateWithLifecycle()
    LaunchedEffect(pendingShortcut) {
        when (pendingShortcut) {
            PendingShortcut.Report, PendingShortcut.ReportSensitive -> nav.navigate(Routes.REPORT)
            PendingShortcut.MyReports -> nav.navigate(Routes.PROFILE) {
                popUpTo(nav.graph.findStartDestination().id) { saveState = true }
                launchSingleTop = true
                restoreState = true
            }
            null -> {}
        }
        // ReportSensitive / the shared image are still needed by ReportScreen, so we
        // only clear the navigation token here; ReportScreen clears what it consumes.
        if (pendingShortcut != null) container.pendingShortcut.value = null
    }

    Box(
        Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background),
    ) {
        NavHost(
            navController = nav,
            startDestination = Routes.FEED,
            modifier = Modifier.fillMaxSize(),
            // No transition animations: the issue-detail screen embeds a Google Map
            // (a SurfaceView), and Compose's transition graphics-layer can retain a
            // stale snapshot of it ("ghost" of the detail bleeding into the feed).
            // Instant transitions avoid creating that snapshot layer entirely.
            enterTransition = { EnterTransition.None },
            exitTransition = { ExitTransition.None },
            popEnterTransition = { EnterTransition.None },
            popExitTransition = { ExitTransition.None },
        ) {
            composable(Routes.FEED) {
                FeedScreen(
                    isAuthenticated = isAuthenticated,
                    onOpenIssue = ::openDetail,
                    onOpenMap = { nav.navigate(Routes.MAP) },
                    onReportCategory = { slug ->
                        container.pendingReportCategory.value = slug
                        nav.navigate(Routes.REPORT)
                    },
                    onOpenProfile = { nav.navigate(Routes.PROFILE) },
                    onOpenActivity = { nav.navigate(Routes.ACTIVITY) },
                )
            }
            composable(Routes.NOTIFICATIONS) {
                if (isAuthenticated) NotificationsScreen(onOpenIssue = ::openDetailAt)
                else GuestGateScreen(onSignIn = session::requireSignIn)
            }
            composable(Routes.ACTIVITY) {
                if (isAuthenticated) ActivityScreen(onOpenIssue = ::openDetail)
                else GuestGateScreen(onSignIn = session::requireSignIn)
            }
            composable(Routes.PROFILE) {
                if (isAuthenticated) ProfileScreen(
                    session = session,
                    onOpenIssue = ::openDetail,
                    onOpenBlockedAccounts = { nav.navigate(Routes.BLOCKED_ACCOUNTS) },
                    onOpenFeedback = { nav.navigate(Routes.FEEDBACK) }.takeIf { feedbackEnabled },
                )
                else GuestGateScreen(
                    onSignIn = session::requireSignIn,
                    // Product feedback is open to guests (anonymous) too.
                    onOpenFeedback = { nav.navigate(Routes.FEEDBACK) }.takeIf { feedbackEnabled },
                )
            }
            composable(Routes.FEEDBACK) {
                FeedbackScreen(isAuthenticated = isAuthenticated, onBack = { nav.popBackStack() })
            }
            composable(Routes.BLOCKED_ACCOUNTS) {
                if (isAuthenticated) BlockedAccountsScreen(onBack = { nav.popBackStack() })
                else GuestGateScreen(onSignIn = session::requireSignIn)
            }
            composable(Routes.REPORT) {
                ReportScreen(
                    isAnonymous = !isAuthenticated,
                    onClose = { nav.popBackStack() },
                    onSubmitted = { id ->
                        nav.popBackStack()
                        // Flag the new report so detail can invite "Share on X" (spec §8).
                        nav.navigate(Routes.issueDetail(id, created = true))
                    },
                )
            }
            composable(Routes.MAP) {
                IssuesMapScreen(
                    onClose = { nav.popBackStack() },
                    onOpenIssue = ::openDetail,
                    onReportAt = { prefill ->
                        container.pendingReportPrefill.value = prefill
                        nav.navigate(Routes.REPORT)
                    },
                )
            }
            composable(
                Routes.ISSUE_DETAIL,
                arguments = listOf(
                    navArgument("id") { type = NavType.IntType },
                    navArgument("section") {
                        type = NavType.StringType
                        nullable = true
                        defaultValue = null
                    },
                    navArgument("created") {
                        type = NavType.BoolType
                        defaultValue = false
                    },
                ),
            ) { entry ->
                val id = entry.arguments?.getInt("id") ?: return@composable
                IssueDetailScreen(
                    issueId = id,
                    isAuthenticated = isAuthenticated,
                    onBack = { nav.popBackStack() },
                    onOpenIssue = ::openDetail,
                    initialSection = entry.arguments?.getString("section"),
                    justReported = entry.arguments?.getBoolean("created") ?: false,
                    onSignIn = {
                        // Return to this issue's X section once signed in: MainScaffold
                        // is rebuilt after login and consumes the pending link.
                        container.pendingDeepLinkSection.value = DeepLinks.SECTION_X
                        container.pendingDeepLinkIssueId.value = id
                        session.requireSignIn()
                    },
                )
            }
        }

        AnimatedVisibility(
            visible = showBars,
            enter = slideInVertically { it },
            exit = slideOutVertically { it },
            modifier = Modifier.align(Alignment.BottomCenter),
        ) {
            NammaBottomBar(
                currentRoute = currentRoute,
                onSelect = { route ->
                    nav.navigate(route) {
                        popUpTo(nav.graph.findStartDestination().id) { saveState = true }
                        launchSingleTop = true
                        restoreState = true
                    }
                },
                onReport = { nav.navigate(Routes.REPORT) },
            )
        }
    }
}

@Composable
private fun GuestGateScreen(onSignIn: () -> Unit, onOpenFeedback: (() -> Unit)? = null) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 28.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(
            stringResource(R.string.guest_gate_title),
            style = MaterialTheme.typography.headlineSmall,
            fontWeight = FontWeight.Bold,
        )
        Text(
            stringResource(R.string.guest_gate_body),
            modifier = Modifier.padding(vertical = 14.dp),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Button(onClick = onSignIn) {
            Text(stringResource(R.string.guest_gate_action))
        }
        if (onOpenFeedback != null) {
            TextButton(onClick = onOpenFeedback, modifier = Modifier.padding(top = 8.dp)) {
                Text(stringResource(R.string.feedback_entry))
            }
        }
    }
}

private data class TabItem(val route: String, val icon: ImageVector, val label: String)

@Composable
private fun NammaBottomBar(
    currentRoute: String?,
    onSelect: (String) -> Unit,
    onReport: () -> Unit,
) {
    val left = listOf(
        TabItem(Routes.FEED, Icons.AutoMirrored.Filled.ListAlt, stringResource(R.string.tab_feed)),
        TabItem(Routes.NOTIFICATIONS, Icons.Filled.Notifications, stringResource(R.string.tab_alerts)),
    )
    val right = listOf(
        TabItem(Routes.ACTIVITY, Icons.Filled.Insights, stringResource(R.string.tab_activity)),
        TabItem(Routes.PROFILE, Icons.Filled.Person, stringResource(R.string.tab_profile)),
    )

    Box(contentAlignment = Alignment.TopCenter) {
        Surface(
            tonalElevation = 3.dp,
            shadowElevation = 12.dp,
            color = MaterialTheme.colorScheme.surface,
        ) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .navigationBarsPadding()
                    .height(64.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                left.forEach { TabButton(it, currentRoute == it.route, Modifier.weight(1f)) { onSelect(it.route) } }
                Box(Modifier.weight(1f)) // space for the FAB
                right.forEach { TabButton(it, currentRoute == it.route, Modifier.weight(1f)) { onSelect(it.route) } }
            }
        }

        // Raised central Report FAB
        Box(
            modifier = Modifier
                .offset(y = (-22).dp)
                .size(60.dp)
                .shadow(10.dp, CircleShape)
                .clip(CircleShape)
                .background(Brush.verticalGradient(listOf(Brand.Primary, Brand.PrimaryDeep)))
                .clickable(onClick = onReport),
            contentAlignment = Alignment.Center,
        ) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                Icon(Icons.Filled.Add, contentDescription = stringResource(R.string.report_an_issue), tint = Color.White, modifier = Modifier.size(28.dp))
            }
        }
    }
}

@Composable
private fun TabButton(
    item: TabItem,
    selected: Boolean,
    modifier: Modifier = Modifier,
    onClick: () -> Unit,
) {
    val color = if (selected) Brand.Primary else MaterialTheme.colorScheme.onSurfaceVariant
    Column(
        modifier = modifier
            .clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                onClick = onClick,
            )
            .padding(vertical = 6.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Icon(item.icon, contentDescription = item.label, tint = color, modifier = Modifier.size(24.dp))
        Text(item.label, color = color, fontSize = 11.sp, fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal)
    }
}

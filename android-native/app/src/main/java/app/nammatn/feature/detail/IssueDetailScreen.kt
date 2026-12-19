package app.nammatn.feature.detail

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.content.Intent
import android.net.Uri
import android.view.WindowManager
import android.graphics.Typeface
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.core.content.res.ResourcesCompat
import app.nammatn.core.di.DeepLinks
import app.nammatn.feature.xaccountability.XInviteBanner
import app.nammatn.feature.xaccountability.XLogic
import app.nammatn.feature.xaccountability.XShareEvents
import app.nammatn.feature.xaccountability.XTrackerSection
import app.nammatn.feature.xaccountability.XTrackerViewModel
import app.nammatn.feature.xaccountability.rememberXCardInputs
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.clickable
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Bookmark
import androidx.compose.material.icons.filled.BookmarkBorder
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Gavel
import androidx.compose.material.icons.filled.Flag
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MoreVert
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Phone
import androidx.compose.material.icons.filled.PhotoLibrary
import androidx.compose.material.icons.filled.Shield
import androidx.compose.material.icons.filled.Share
import androidx.compose.material.icons.filled.AccountBalance
import androidx.compose.material.icons.filled.Apartment
import androidx.compose.material.icons.filled.Badge
import androidx.compose.material.icons.filled.Build
import androidx.compose.material.icons.filled.Event
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.automirrored.filled.OpenInNew
import androidx.compose.material.icons.filled.Star
import androidx.compose.material.icons.filled.ThumbUp
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material.icons.outlined.StarBorder
import androidx.compose.material.icons.outlined.ThumbDown
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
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
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.core.net.toUri
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import app.nammatn.data.generated.XRecipient
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.media.PhotoProcessor
import app.nammatn.core.theme.Brand
import app.nammatn.core.theme.StatusColors
import app.nammatn.data.model.IssueDetail
import app.nammatn.data.model.IssueUpdate
import app.nammatn.data.model.ClassificationLines
import app.nammatn.data.model.RoutedTo
import app.nammatn.data.model.VerifyMeter
import app.nammatn.data.model.isConfidentialIssueCategory
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.feature.feed.VerifyMeterRow
import app.nammatn.ui.absoluteDate
import app.nammatn.data.model.ServiceState
import app.nammatn.feature.moderation.ReportContentDialog
import app.nammatn.ui.ErrorState
import app.nammatn.ui.LoadingState
import app.nammatn.ui.StatusPill
import app.nammatn.ui.containerViewModel
import app.nammatn.ui.localBodyKindLabel
import app.nammatn.ui.relativeTime
import coil3.compose.AsyncImage
import com.google.android.gms.maps.model.CameraPosition
import com.google.android.gms.maps.model.LatLng
import com.google.android.gms.maps.GoogleMapOptions
import com.google.maps.android.compose.GoogleMap
import com.google.maps.android.compose.MapProperties
import com.google.maps.android.compose.MapUiSettings
import com.google.maps.android.compose.Marker
import com.google.maps.android.compose.MarkerState
import com.google.maps.android.compose.rememberCameraPositionState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** LazyColumn key of the X accountability section (the spec's `x` anchor). */
private const val X_SECTION_KEY = "x"

/**
 * Scrolls until the item with [key] is laid out, then brings it to the top. Needed
 * because a lazy list only knows the keys of items it has composed.
 */
private suspend fun LazyListState.scrollToKey(key: Any) {
    repeat(40) {
        layoutInfo.visibleItemsInfo.firstOrNull { it.key == key }?.let {
            animateScrollToItem(it.index)
            return
        }
        if (!canScrollForward) return
        scrollBy(layoutInfo.viewportSize.height * 0.8f)
    }
}

/** Walks the [ContextWrapper] chain to find the hosting [Activity] (Compose contexts are often wrapped). */
private fun Context.findActivity(): Activity? {
    var ctx = this
    while (ctx is ContextWrapper) {
        if (ctx is Activity) return ctx
        ctx = ctx.baseContext
    }
    return null
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun IssueDetailScreen(
    issueId: Int,
    isAuthenticated: Boolean,
    onBack: () -> Unit,
    onOpenIssue: (Int) -> Unit,
    /** Anchor to scroll to once loaded (e.g. "x" from a deep link or notification). */
    initialSection: String? = null,
    /** True right after the citizen filed this report: shows the "Share on X" invite. */
    justReported: Boolean = false,
    /** Sign-in prompt that returns to this issue's X section. */
    onSignIn: () -> Unit = {},
) {
    val vm: IssueDetailViewModel = containerViewModel(key = "issue-$issueId") {
        IssueDetailViewModel(it, issueId)
    }
    val ui by vm.ui.collectAsStateWithLifecycle()
    val detail = ui.detail

    // ── X accountability (docs/x-accountability-native-spec.md) ──────────
    val xVm: XTrackerViewModel = containerViewModel(key = "x-$issueId") { XTrackerViewModel(it, issueId) }
    val lang = LocaleManager.currentTag()
    val xTracker = xVm.tracker
    if (detail != null) {
        // Refetch when the issue, UI language or session changes (spec §1).
        val fingerprint = "${detail.displayStatusRaw}|${detail.isPublic}|${detail.fixStatus}|${detail.reportStatus}"
        LaunchedEffect(lang, isAuthenticated, fingerprint) { xVm.load(lang, isAuthenticated, fingerprint) }
        // Share images re-render on stage / chips / language / photo changes (§7).
        val cardInputs = rememberXCardInputs(detail, lang)
        val xContext = LocalContext.current
        val typeface = remember {
            runCatching { ResourcesCompat.getFont(xContext, R.font.noto_sans_tamil) }.getOrNull() ?: Typeface.DEFAULT
        }
        LaunchedEffect(xTracker, xVm.tagsVersion, cardInputs) {
            if (xTracker != null) xVm.render(xContext, typeface, cardInputs)
        }
    }
    // A completed "Post on X with image" share counts as opened (§3).
    LaunchedEffect(issueId) {
        XShareEvents.chosen.collect { id -> if (id == issueId) xVm.onOpened() }
    }
    val listState = rememberLazyListState()
    var scrollTarget by rememberSaveable { mutableStateOf(initialSection) }
    LaunchedEffect(scrollTarget, xTracker != null) {
        if (scrollTarget == DeepLinks.SECTION_X && xTracker != null) {
            listState.scrollToKey(X_SECTION_KEY)
            scrollTarget = null
        }
    }
    var inviteDismissed by rememberSaveable { mutableStateOf(false) }
    val snackbar = remember { SnackbarHostState() }
    var showReportDialog by remember { mutableStateOf(false) }
    val reportThanks = stringResource(R.string.report_content_thanks)

    LaunchedEffect(ui.actionError) {
        ui.actionError?.let {
            snackbar.showSnackbar(it)
            vm.dismissActionError()
        }
    }

    LaunchedEffect(ui.flagSubmitted) {
        if (ui.flagSubmitted) {
            showReportDialog = false
            snackbar.showSnackbar(reportThanks)
            vm.dismissFlagSubmitted()
        }
    }

    if (showReportDialog) {
        ReportContentDialog(
            busy = ui.flagBusy,
            onDismiss = { if (!ui.flagBusy) showReportDialog = false },
            onSubmit = { reason, note -> vm.flagContent(reason, note) },
        )
    }

    // Sensitive reports (e.g. women & child safety) must not be screenshotted or
    // captured in the recent-apps thumbnail while this screen is on top.
    val context = LocalContext.current
    DisposableEffect(detail?.sensitive) {
        val activity = context.findActivity()
        if (detail?.sensitive == true) {
            activity?.window?.setFlags(
                WindowManager.LayoutParams.FLAG_SECURE,
                WindowManager.LayoutParams.FLAG_SECURE,
            )
        }
        onDispose {
            activity?.window?.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        snackbarHost = { SnackbarHost(snackbar) },
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.detail_title), fontWeight = FontWeight.SemiBold) },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.action_back))
                    }
                },
                actions = {
                    if (detail != null && detail.isShareable) {
                        val shareChooserTitle = stringResource(R.string.detail_share)
                        IconButton(onClick = { shareIssue(context, detail, shareChooserTitle) }) {
                            Icon(
                                Icons.Filled.Share,
                                contentDescription = stringResource(R.string.detail_share),
                                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                    if (detail != null && isAuthenticated) {
                        IconButton(onClick = vm::toggleFollow, enabled = !ui.followBusy) {
                            Icon(
                                if (detail.isFollowing) Icons.Filled.Bookmark else Icons.Filled.BookmarkBorder,
                                contentDescription = if (detail.isFollowing) stringResource(R.string.detail_unfollow) else stringResource(R.string.detail_follow),
                                tint = if (detail.isFollowing) Brand.Primary else MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        var menuOpen by remember { mutableStateOf(false) }
                        IconButton(onClick = { menuOpen = true }) {
                            Icon(
                                Icons.Filled.MoreVert,
                                contentDescription = stringResource(R.string.detail_more_actions),
                                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        DropdownMenu(expanded = menuOpen, onDismissRequest = { menuOpen = false }) {
                            DropdownMenuItem(
                                text = { Text(stringResource(R.string.report_content_action)) },
                                leadingIcon = {
                                    Icon(Icons.Filled.Flag, contentDescription = null)
                                },
                                onClick = {
                                    menuOpen = false
                                    showReportDialog = true
                                },
                            )
                        }
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = MaterialTheme.colorScheme.surface,
                ),
            )
        },
    ) { padding ->
        when {
            ui.loading && detail == null -> LoadingState(Modifier.padding(padding))
            detail == null -> ErrorState(
                message = ui.error ?: stringResource(R.string.detail_load_error),
                onRetry = vm::load,
                modifier = Modifier.padding(padding),
            )
            else -> IssueDetailContent(
                detail = detail,
                updates = ui.updates,
                serviceState = ui.serviceState,
                voting = ui.voting,
                actionBusy = ui.actionBusy,
                ratingBusy = ui.ratingBusy,
                canMarkFixed = ui.canMarkFixed,
                isAuthenticated = isAuthenticated,
                onVote = vm::castVote,
                onMarkFixed = vm::markFixed,
                onPostUpdate = vm::postUpdate,
                onSetVisibility = vm::setVisibility,
                onSubmitRating = vm::submitServiceRating,
                publicRecords = ui.publicRecords,
                contentPadding = padding,
                listState = listState,
                xAuthorities = xTracker?.authorities.orEmpty(),
                // "Tag them on X" jumps to the composer section (web: openComposer()).
                onTagOnX = if (xTracker?.draft != null) {
                    { scrollTarget = DeepLinks.SECTION_X }
                } else {
                    null
                },
                leadingSections = { d ->
                    // Post-report "Share on X" invite (spec §8).
                    if (justReported && !inviteDismissed && XLogic.isShareable(d.isPublic, d.categorySlug)) {
                        item(key = "x-invite") {
                            XInviteBanner(
                                onShare = {
                                    inviteDismissed = true
                                    scrollTarget = DeepLinks.SECTION_X
                                },
                                onDismiss = { inviteDismissed = true },
                            )
                        }
                    }
                },
                extraSections = {
                    // Below the classification card, anchored as "x" (spec §1).
                    if (xTracker != null) {
                        item(key = X_SECTION_KEY) {
                            XTrackerSection(
                                vm = xVm,
                                t = xTracker,
                                isAuthenticated = isAuthenticated,
                                lang = lang,
                                onSignIn = onSignIn,
                            )
                        }
                    }
                },
            )
        }
    }
}

@Composable
private fun IssueDetailContent(
    detail: IssueDetail,
    updates: List<IssueUpdate>,
    serviceState: ServiceState?,
    voting: Boolean,
    actionBusy: Boolean,
    ratingBusy: Boolean,
    canMarkFixed: Boolean,
    isAuthenticated: Boolean,
    onVote: (String, String) -> Unit,
    onMarkFixed: (String, ByteArray?) -> Unit,
    onPostUpdate: (String) -> Unit,
    onSetVisibility: (Boolean) -> Unit,
    onSubmitRating: (Int) -> Unit,
    publicRecords: PublicRecords,
    contentPadding: PaddingValues,
    listState: LazyListState = rememberLazyListState(),
    /** Officials' verified X accounts from the X tracker (web PR #173). */
    xAuthorities: List<XRecipient> = emptyList(),
    /** Scrolls to the X section; null when the tracker has no draft to post. */
    onTagOnX: (() -> Unit)? = null,
    /** Sections inserted above the hero (e.g. the post-report X invite). */
    leadingSections: LazyListScope.(IssueDetail) -> Unit = {},
    /**
     * Extension point for further detail sections (e.g. the upcoming "Hold officials
     * accountable on X" tracker), inserted after the public-accountability links.
     */
    extraSections: LazyListScope.(IssueDetail) -> Unit = {},
) {
    var showMarkFixed by remember { mutableStateOf(false) }
    val tamil = LocaleManager.isTamil()
    val xGroups = remember(xAuthorities, detail.routedTo?.localBodyName) {
        XAuthorityLogic.group(xAuthorities, detail.routedTo?.localBodyName)
    }
    Box(Modifier.fillMaxSize()) {
    LazyColumn(
        state = listState,
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background),
        contentPadding = PaddingValues(
            top = contentPadding.calculateTopPadding(),
            bottom = contentPadding.calculateBottomPadding() + 32.dp,
        ),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        leadingSections(detail)

        // HERO
        if (detail.photo != null) {
            item {
                Box(Modifier.fillMaxWidth()) {
                    AsyncImage(
                        model = detail.photo,
                        contentDescription = null,
                        contentScale = ContentScale.Crop,
                        modifier = Modifier
                            .fillMaxWidth()
                            .aspectRatio(16f / 9f)
                            .background(MaterialTheme.colorScheme.surfaceVariant),
                    )
                    StatusPill(
                        detail.status,
                        modifier = Modifier
                            .align(Alignment.TopStart)
                            .padding(12.dp),
                    )
                }
            }
        }

        // TITLE + META
        item {
            Column(Modifier.padding(horizontal = 16.dp)) {
                if (detail.photo == null) {
                    StatusPill(detail.status)
                    Spacer(Modifier.height(10.dp))
                }
                Text(
                    detail.title,
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.Bold,
                )
                Spacer(Modifier.height(8.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(
                        Icons.Filled.LocationOn,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.outline,
                        modifier = Modifier.size(15.dp),
                    )
                    Spacer(Modifier.width(3.dp))
                    Text(
                        detail.placeLabel(tamil, stringResource(R.string.place_tamil_nadu)),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.weight(1f, fill = false),
                    )
                    Spacer(Modifier.width(8.dp))
                    Text(
                        "· ${relativeTime(detail.createdAt, stringResource(R.string.time_just_now))}",
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.outline,
                    )
                }
                Spacer(Modifier.height(4.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    if (!detail.reporterName.isNullOrBlank()) {
                        Icon(
                            Icons.Filled.Person,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.outline,
                            modifier = Modifier.size(15.dp),
                        )
                        Spacer(Modifier.width(3.dp))
                        Text(
                            detail.reporterName,
                            style = MaterialTheme.typography.labelMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.width(10.dp))
                    }
                    Icon(
                        Icons.Filled.Bookmark,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.outline,
                        modifier = Modifier.size(14.dp),
                    )
                    Spacer(Modifier.width(3.dp))
                    Text(
                        stringResource(R.string.detail_following_count, detail.followerCount),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }

        // DESCRIPTION
        if (detail.description.isNotBlank()) {
            item {
                Text(
                    detail.description,
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurface,
                    modifier = Modifier.padding(horizontal = 16.dp),
                )
            }
        }

        // SENSITIVE BANNER
        if (detail.sensitive) {
            item { SensitiveBanner() }
        }

        // RIGHT-TO-SERVICE — government department status + SLA + citizen rating
        if (serviceState != null) {
            item {
                ServiceStatusCard(
                    state = serviceState,
                    isReporter = detail.isReporter,
                    ratingBusy = ratingBusy,
                    onSubmitRating = if (isAuthenticated) onSubmitRating else { _ -> },
                )
            }
        }

        // POLICE STATUS — read-only extension of the service track
        if (!detail.policeStatus.isNullOrBlank()) {
            item {
                PoliceStatusCard(
                    status = detail.policeStatus,
                    firRef = detail.policeFirRef,
                    statusAt = detail.policeStatusAt,
                )
            }
        }

        // COMMUNITY VERIFICATION (report gate) — hidden for sensitive issues. Guests
        // see the N/3 meter; voting needs an account.
        val meter = detail.verifyMeter
        if (!detail.sensitive && (isAuthenticated || meter.phase == VerifyMeter.Phase.NeedsVerification)) {
            item {
                VerificationCard(
                    title = stringResource(R.string.detail_report_accurate),
                    meter = meter.takeIf { it.phase == VerifyMeter.Phase.NeedsVerification },
                    confirmCount = detail.reportConfirms,
                    disputeCount = detail.reportDisputes,
                    myVote = detail.myReportVote,
                    voting = voting,
                    showVoting = isAuthenticated,
                    onConfirm = { onVote("report", "confirm") },
                    onDispute = { onVote("report", "dispute") },
                )
            }
        }

        // REPORTER ACTIONS — close the loop / control visibility
        if (canMarkFixed && isAuthenticated) {
            item { MarkFixedButton(enabled = !actionBusy, onClick = { showMarkFixed = true }) }
        }
        if (detail.isReporter && !detail.sensitive && isAuthenticated) {
            item { VisibilityCard(isPublic = detail.isPublic, busy = actionBusy, onChange = onSetVisibility) }
        }

        // FIX / RESOLUTION
        if (detail.fixClaimed) {
            item {
                FixCard(
                    detail = detail,
                    voting = voting,
                    showVoting = !detail.sensitive && isAuthenticated,
                    onConfirm = { onVote("fix", "confirm") },
                    onDispute = { onVote("fix", "dispute") },
                )
            }
        }

        // PUBLIC CLASSIFICATION — what NammaTN classified this under, for public
        // reference only. Must never read as if the report was delivered to government.
        item {
            ClassificationCard(
                lines = detail.classification(tamil),
                routed = detail.routedTo,
                slaDueAt = detail.slaDueAt ?: serviceState?.slaDueAt,
                x = xGroups,
                onTagOnX = onTagOnX,
            )
        }

        // MLA
        if (!detail.mlaName.isNullOrBlank()) {
            item { MlaCard(name = detail.mlaName, party = detail.mlaParty, xHandles = xGroups.mla) }
        }

        // PUBLIC ACCOUNTABILITY — related public records (assembly, department,
        // portfolio ministers), opened on the web like the Home modules grid.
        val deptSlug = detail.accountabilityDepartmentSlug
        if (deptSlug != null || publicRecords.assembly != null || publicRecords.ministers.isNotEmpty() || publicRecords.loading) {
            item {
                AccountabilityCard(
                    departmentSlug = deptSlug,
                    departmentName = detail.routedTo?.departmentName ?: detail.departmentName ?: detail.categoryName,
                    records = publicRecords,
                    tamil = tamil,
                )
            }
        }

        extraSections(detail)

        // MINI-MAP
        val lat = detail.latitude
        val lng = detail.longitude
        if (lat != null && lng != null) {
            item { MiniMap(lat = lat, lng = lng, title = detail.title) }
        }

        // UPDATES TIMELINE
        item {
            Text(
                stringResource(R.string.detail_updates),
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp),
            )
        }
        // Any signed-in citizen can add to the public thread.
        if (isAuthenticated) {
            item { CommentComposer(busy = actionBusy, onPost = onPostUpdate) }
        }
        if (updates.isEmpty()) {
            item {
                Text(
                    stringResource(R.string.detail_no_updates),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.outline,
                    modifier = Modifier.padding(horizontal = 16.dp),
                )
            }
        } else {
            items(updates, key = { it.id }) { update ->
                UpdateRow(update)
            }
        }
    }
        if (showMarkFixed) {
            MarkFixedDialog(
                busy = actionBusy,
                onDismiss = { showMarkFixed = false },
                onSubmit = { note, photo ->
                    onMarkFixed(note, photo)
                    showMarkFixed = false
                },
            )
        }
    }
}

@Composable
private fun SectionCard(content: @Composable ColumnScope.() -> Unit) {
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(16.dp)) { content() }
    }
}

@Composable
private fun SensitiveBanner() {
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = StatusColors.CriticalBg),
        elevation = CardDefaults.cardElevation(defaultElevation = 0.dp),
    ) {
        Row(
            Modifier.padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                Icons.Filled.Warning,
                contentDescription = null,
                tint = StatusColors.Critical,
                modifier = Modifier.size(24.dp),
            )
            Spacer(Modifier.width(12.dp))
            Column {
                Text(
                    stringResource(R.string.detail_sensitive_title),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.Bold,
                    color = StatusColors.Critical,
                )
                Text(
                    stringResource(R.string.detail_sensitive_body),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurface,
                )
            }
        }
    }
}

/** SLA badge label + color for a `slaState` value (open|on_time|due_soon|breached|resolved|rejected). */
@Composable
private fun slaBadge(slaState: String?, daysLeft: Int?): Pair<String, Color> = when (slaState) {
    "on_time" -> (
        if (daysLeft != null) stringResource(R.string.detail_sla_on_time_days, daysLeft)
        else stringResource(R.string.detail_sla_on_time)
        ) to StatusColors.Verified
    "due_soon" -> (
        if (daysLeft != null) stringResource(R.string.detail_sla_due_soon_days, daysLeft)
        else stringResource(R.string.detail_sla_due_soon)
        ) to StatusColors.Pending
    "breached" -> (
        if (daysLeft != null) stringResource(R.string.detail_sla_breached_days, kotlin.math.abs(daysLeft))
        else stringResource(R.string.detail_sla_breached)
        ) to StatusColors.Critical
    "resolved" -> stringResource(R.string.detail_sla_resolved) to StatusColors.Resolved
    "rejected" -> stringResource(R.string.detail_sla_rejected) to StatusColors.Disputed
    else -> stringResource(R.string.detail_sla_open) to StatusColors.Reported
}

@Composable
private fun serviceStatusLabel(status: String?): String = when (status) {
    "received" -> stringResource(R.string.detail_service_status_received)
    "acknowledged" -> stringResource(R.string.detail_service_status_acknowledged)
    "in_progress" -> stringResource(R.string.detail_service_status_in_progress)
    "resolved" -> stringResource(R.string.detail_service_status_resolved)
    "rejected" -> stringResource(R.string.detail_service_status_rejected)
    else -> status ?: ""
}

@Composable
private fun ServiceStatusCard(
    state: ServiceState,
    isReporter: Boolean,
    ratingBusy: Boolean,
    onSubmitRating: (Int) -> Unit,
) {
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                stringResource(R.string.detail_service_title),
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.SemiBold,
                color = Brand.Primary,
            )
            Spacer(Modifier.weight(1f))
            Surface(
                shape = RoundedCornerShape(999.dp),
                color = MaterialTheme.colorScheme.surfaceVariant,
            ) {
                Text(
                    serviceStatusLabel(state.serviceStatus),
                    style = MaterialTheme.typography.labelMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(horizontal = 10.dp, vertical = 3.dp),
                )
            }
        }
        Spacer(Modifier.height(10.dp))
        val (slaLabel, slaColor) = slaBadge(state.slaState, state.daysLeft)
        Row(verticalAlignment = Alignment.CenterVertically) {
            Surface(
                shape = RoundedCornerShape(999.dp),
                color = slaColor.copy(alpha = 0.14f),
            ) {
                Text(
                    slaLabel,
                    style = MaterialTheme.typography.labelMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = slaColor,
                    modifier = Modifier.padding(horizontal = 10.dp, vertical = 3.dp),
                )
            }
            val timestamp = state.resolvedAt ?: state.acknowledgedAt
            if (!timestamp.isNullOrBlank()) {
                Spacer(Modifier.width(8.dp))
                Text(
                    relativeTime(timestamp, stringResource(R.string.time_just_now)),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.outline,
                )
            }
        }
        if (!state.escalatedAt.isNullOrBlank()) {
            Spacer(Modifier.height(8.dp))
            Text(
                stringResource(R.string.detail_service_escalated),
                style = MaterialTheme.typography.bodySmall,
                color = StatusColors.Critical,
            )
        }
        if (isReporter && state.serviceStatus == "resolved") {
            Spacer(Modifier.height(14.dp))
            if (state.citizenRating != null) {
                Text(
                    stringResource(R.string.detail_rated_service, state.citizenRating),
                    style = MaterialTheme.typography.bodyMedium,
                    color = StatusColors.Resolved,
                )
            } else {
                Text(
                    stringResource(R.string.detail_rate_service),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                )
                Spacer(Modifier.height(8.dp))
                Row {
                    for (n in 1..5) {
                        IconButton(onClick = { if (!ratingBusy) onSubmitRating(n) }, enabled = !ratingBusy) {
                            Icon(
                                Icons.Filled.Star,
                                contentDescription = n.toString(),
                                tint = Brand.AccentHover,
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PoliceStatusCard(status: String, firRef: String?, statusAt: String?) {
    val label = when (status) {
        "acknowledged" -> stringResource(R.string.detail_police_status_acknowledged)
        "in_progress" -> stringResource(R.string.detail_police_status_in_progress)
        "action_taken" -> stringResource(R.string.detail_police_status_action_taken)
        "resolved" -> stringResource(R.string.detail_police_status_resolved)
        else -> status
    }
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(
                Icons.Filled.Shield,
                contentDescription = null,
                tint = Brand.Primary,
                modifier = Modifier.size(20.dp),
            )
            Spacer(Modifier.width(8.dp))
            Column {
                Text(
                    stringResource(R.string.detail_police_title),
                    style = MaterialTheme.typography.labelMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = Brand.Primary,
                )
                Text(label, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
            }
        }
        if (!firRef.isNullOrBlank()) {
            Spacer(Modifier.height(8.dp))
            Text(
                "${stringResource(R.string.detail_police_fir_ref)}: $firRef",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
        }
        if (!statusAt.isNullOrBlank()) {
            Spacer(Modifier.height(4.dp))
            Text(
                relativeTime(statusAt, stringResource(R.string.time_just_now)),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.outline,
            )
        }
    }
}

@Composable
private fun VerificationCard(
    title: String,
    meter: VerifyMeter?,
    confirmCount: Int,
    disputeCount: Int,
    myVote: String,
    voting: Boolean,
    showVoting: Boolean,
    onConfirm: () -> Unit,
    onDispute: () -> Unit,
) {
    SectionCard {
        Text(title, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
        if (meter != null) {
            Spacer(Modifier.height(10.dp))
            VerifyMeterRow(meter = meter, onAction = null)
            Spacer(Modifier.height(4.dp))
            Text(
                stringResource(if (showVoting) R.string.verify_help_verify_hint else R.string.verify_sign_in_hint),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        if (showVoting) {
            Spacer(Modifier.height(12.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                VoteButton(
                    icon = Icons.Filled.ThumbUp,
                    label = stringResource(R.string.detail_vote_confirm),
                    count = confirmCount,
                    selected = myVote == "confirm",
                    accent = StatusColors.Verified,
                    enabled = !voting,
                    onClick = onConfirm,
                    modifier = Modifier.weight(1f),
                )
                VoteButton(
                    icon = Icons.Outlined.ThumbDown,
                    label = stringResource(R.string.detail_vote_dispute),
                    count = disputeCount,
                    selected = myVote == "dispute",
                    accent = StatusColors.Disputed,
                    enabled = !voting,
                    onClick = onDispute,
                    modifier = Modifier.weight(1f),
                )
            }
        }
    }
}

@Composable
private fun VoteButton(
    icon: ImageVector,
    label: String,
    count: Int,
    selected: Boolean,
    accent: Color,
    enabled: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    if (selected) {
        Button(
            onClick = onClick,
            enabled = enabled,
            modifier = modifier,
            shape = RoundedCornerShape(12.dp),
            colors = ButtonDefaults.buttonColors(containerColor = accent, contentColor = Color.White),
        ) {
            Icon(icon, contentDescription = null, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(6.dp))
            Text("$label · $count", fontWeight = FontWeight.SemiBold)
        }
    } else {
        OutlinedButton(
            onClick = onClick,
            enabled = enabled,
            modifier = modifier,
            shape = RoundedCornerShape(12.dp),
            colors = ButtonDefaults.outlinedButtonColors(contentColor = accent),
        ) {
            Icon(icon, contentDescription = null, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(6.dp))
            Text("$label · $count", fontWeight = FontWeight.SemiBold)
        }
    }
}

@Composable
private fun FixCard(
    detail: IssueDetail,
    voting: Boolean,
    showVoting: Boolean,
    onConfirm: () -> Unit,
    onDispute: () -> Unit,
) {
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(
                Icons.Filled.CheckCircle,
                contentDescription = null,
                tint = StatusColors.Resolved,
                modifier = Modifier.size(20.dp),
            )
            Spacer(Modifier.width(8.dp))
            Text(
                stringResource(R.string.detail_resolution_claimed),
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.SemiBold,
            )
        }
        if (!detail.fixedNote.isNullOrBlank()) {
            Spacer(Modifier.height(8.dp))
            Text(
                detail.fixedNote,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
        }
        if (detail.fixedPhoto != null) {
            Spacer(Modifier.height(12.dp))
            AsyncImage(
                model = detail.fixedPhoto,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier
                    .fillMaxWidth()
                    .aspectRatio(16f / 9f)
                    .clip(RoundedCornerShape(12.dp))
                    .background(MaterialTheme.colorScheme.surfaceVariant),
            )
        }
        val meter = detail.verifyMeter
        if (meter.phase == VerifyMeter.Phase.FixReported) {
            Spacer(Modifier.height(12.dp))
            VerifyMeterRow(meter = meter, onAction = null)
        }
        if (showVoting) {
            Spacer(Modifier.height(16.dp))
            Text(
                stringResource(R.string.detail_has_been_fixed),
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.SemiBold,
            )
            Spacer(Modifier.height(10.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                VoteButton(
                    icon = Icons.Filled.ThumbUp,
                    label = stringResource(R.string.detail_vote_confirm),
                    count = detail.fixConfirms,
                    selected = detail.myFixVote == "confirm",
                    accent = StatusColors.Verified,
                    enabled = !voting,
                    onClick = onConfirm,
                    modifier = Modifier.weight(1f),
                )
                VoteButton(
                    icon = Icons.Outlined.ThumbDown,
                    label = stringResource(R.string.detail_vote_dispute),
                    count = detail.fixDisputes,
                    selected = detail.myFixVote == "dispute",
                    accent = StatusColors.Disputed,
                    enabled = !voting,
                    onClick = onDispute,
                    modifier = Modifier.weight(1f),
                )
            }
        }
    }
}

/** Opens a phone number in the dialer (no CALL permission needed). */
private fun dial(context: Context, number: String) {
    runCatching {
        context.startActivity(Intent(Intent.ACTION_DIAL, "tel:${Uri.encode(number.trim())}".toUri()))
    }
}

/** Opens a nammatn.in web page in the browser, like the Home modules grid does. */
private fun openWeb(context: Context, path: String) {
    runCatching {
        context.startActivity(Intent(Intent.ACTION_VIEW, "https://nammatn.in/${path.trimStart('/')}".toUri()))
    }
}

/** Private / confidential reports are not shared: their public link would not open for anyone else. */
private val IssueDetail.isShareable: Boolean
    get() = isPublic && !sensitive && !isConfidentialIssueCategory(categorySlug)

/** System share sheet with the issue title and its public web link. */
private fun shareIssue(context: Context, detail: IssueDetail, chooserTitle: String) {
    val link = "https://nammatn.in/issues/${detail.id}"
    val text = if (detail.title.isBlank()) link else "${detail.title}\n$link"
    runCatching {
        val send = Intent(Intent.ACTION_SEND).apply {
            type = "text/plain"
            putExtra(Intent.EXTRA_SUBJECT, detail.title)
            putExtra(Intent.EXTRA_TEXT, text)
        }
        context.startActivity(Intent.createChooser(send, chooserTitle))
    }
}

/**
 * "Public classification" (replaces the old "Routed to"; web #166). Shows what
 * NammaTN classified the report under — department, local authority, ward, service
 * agency, responsible official — with the disclosure that the report was NOT sent to
 * or acknowledged by any of them. Phone numbers are public contacts the citizen may
 * call themselves.
 */
@Composable
private fun ClassificationCard(
    lines: ClassificationLines,
    routed: RoutedTo?,
    slaDueAt: String?,
    x: XAuthorityGroups = XAuthorityGroups(emptyList(), emptyList(), emptyList(), emptyList(), emptyList()),
    onTagOnX: (() -> Unit)? = null,
) {
    val context = LocalContext.current
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Filled.Info, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(6.dp))
            Text(
                stringResource(R.string.detail_public_classification),
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.SemiBold,
                color = Brand.Primary,
            )
        }
        Spacer(Modifier.height(6.dp))
        Text(
            stringResource(R.string.detail_classification_disclosure),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(10.dp))

        if (lines.isEmpty && routed?.officeName.isNullOrBlank()) {
            Text(
                stringResource(R.string.detail_classification_pending),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        lines.department?.let {
            Text(it, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
        }
        XHandleRow(x.dept)
        lines.localAuthority?.let { name ->
            val kind = localBodyKindLabel(lines.localAuthorityKind)
            ClassificationRow(
                icon = Icons.Filled.Apartment,
                label = stringResource(R.string.detail_local_authority),
                value = if (kind != null) "$name ($kind)" else name,
            )
            XHandleRow(x.local, indent = true)
        }
        lines.ward?.let { ward ->
            ClassificationRow(
                icon = Icons.Filled.LocationOn,
                label = stringResource(R.string.detail_ward),
                value = listOfNotNull(ward, lines.wardZone, lines.wardBody).joinToString(" · "),
            )
        }
        lines.responsible?.let {
            ClassificationRow(
                icon = Icons.Filled.Badge,
                label = stringResource(R.string.detail_responsible_official),
                value = it,
            )
        }
        lines.agency?.let { agency ->
            ClassificationRow(
                icon = Icons.Filled.Build,
                label = stringResource(R.string.detail_service_agency),
                value = agency,
                detail = lines.agencyFullName,
            )
            lines.agencyHelpline?.let { helpline ->
                Spacer(Modifier.height(6.dp))
                OutlinedButton(
                    onClick = { dial(context, helpline) },
                    shape = RoundedCornerShape(12.dp),
                    colors = ButtonDefaults.outlinedButtonColors(contentColor = Brand.Primary),
                ) {
                    Icon(Icons.Filled.Phone, contentDescription = null, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(
                        stringResource(R.string.detail_call_helpline, helpline),
                        fontWeight = FontWeight.SemiBold,
                    )
                }
            }
        }
        val due = absoluteDate(slaDueAt)
        if (due.isNotEmpty()) {
            ClassificationRow(
                icon = Icons.Filled.Event,
                label = stringResource(R.string.detail_service_deadline),
                value = due,
            )
        }

        // District handles sit next to the Collectorate office, else get their own row.
        val districtAtOffice = XAuthorityLogic.isCollectorate(routed?.officeName)
        if (!districtAtOffice && x.district.isNotEmpty()) {
            ClassificationRow(
                icon = Icons.Filled.AccountBalance,
                label = stringResource(R.string.detail_district_administration),
                value = x.district.first().label,
            )
            XHandleRow(x.district, indent = true)
        }

        if (!routed?.officeName.isNullOrBlank()) {
            Spacer(Modifier.height(10.dp))
            Text(
                routed!!.officeName!!,
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.SemiBold,
                color = MaterialTheme.colorScheme.onSurface,
            )
            if (districtAtOffice) XHandleRow(x.district)
            if (!routed.officeAddress.isNullOrBlank()) {
                Spacer(Modifier.height(2.dp))
                Text(
                    routed.officeAddress,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (routed.hasPhone) {
                Spacer(Modifier.height(10.dp))
                Button(
                    onClick = { dial(context, routed.officePhone!!) },
                    shape = RoundedCornerShape(12.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = Brand.Primary),
                ) {
                    Icon(Icons.Filled.Phone, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(8.dp))
                    Text(stringResource(R.string.detail_call_office), fontWeight = FontWeight.SemiBold)
                }
            }
        }

        // Ministers and the CM's Office (web `xLeaders`), each with its handle.
        x.leaders.forEach { leader ->
            val tag = if (leader.role == XAuthorityLogic.ROLE_CM_OFFICE) {
                "CMO" // Kept untranslated, as on the web.
            } else {
                stringResource(R.string.detail_x_minister)
            }
            ClassificationRow(icon = Icons.Filled.Person, label = tag, value = leader.label)
            XHandleRow(listOf(leader), indent = true)
        }

        if (!x.isEmpty) {
            Spacer(Modifier.height(12.dp))
            HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
            Spacer(Modifier.height(8.dp))
            Text(
                stringResource(R.string.detail_x_verified_note),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            if (onTagOnX != null) {
                TextButton(onClick = onTagOnX, contentPadding = PaddingValues(horizontal = 0.dp, vertical = 4.dp)) {
                    Text(stringResource(R.string.detail_x_tag_them), fontWeight = FontWeight.SemiBold)
                    Spacer(Modifier.width(4.dp))
                    Icon(Icons.AutoMirrored.Filled.OpenInNew, contentDescription = null, modifier = Modifier.size(14.dp))
                }
            }
        }
    }
}

/**
 * Officials' verified X accounts as small outlined "𝕏 @handle" chips (web
 * `app-x-handles`), each opening the profile on X. [indent] aligns the row under a
 * [ClassificationRow]'s text column.
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun XHandleRow(items: List<XRecipient>, indent: Boolean = false) {
    if (items.isEmpty()) return
    val context = LocalContext.current
    val onX = stringResource(R.string.detail_x_on_x)
    Spacer(Modifier.height(6.dp))
    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier.padding(start = if (indent) 24.dp else 0.dp),
    ) {
        items.forEach { x ->
            val handle = x.handle ?: return@forEach
            Surface(
                onClick = {
                    runCatching {
                        context.startActivity(Intent(Intent.ACTION_VIEW, XAuthorityLogic.profileUrl(handle).toUri()))
                    }
                },
                shape = RoundedCornerShape(50),
                color = MaterialTheme.colorScheme.surface,
                contentColor = MaterialTheme.colorScheme.onSurface,
                border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
                modifier = Modifier.semantics { contentDescription = "${x.label} $onX: @$handle" },
            ) {
                Text(
                    "𝕏 @$handle",
                    style = MaterialTheme.typography.labelMedium,
                    fontWeight = FontWeight.SemiBold,
                    maxLines = 1,
                    modifier = Modifier.padding(horizontal = 10.dp, vertical = 4.dp),
                )
            }
        }
    }
}

@Composable
private fun ClassificationRow(icon: ImageVector, label: String, value: String, detail: String? = null) {
    Spacer(Modifier.height(8.dp))
    Row(verticalAlignment = Alignment.Top) {
        Icon(
            icon,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.outline,
            modifier = Modifier
                .padding(top = 2.dp)
                .size(16.dp),
        )
        Spacer(Modifier.width(8.dp))
        Column {
            Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            Text(value, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
            if (!detail.isNullOrBlank()) {
                Text(detail, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

/**
 * "Public accountability · Related public records" (web PR #163): links to the
 * issue's Assembly constituency, its department's public dashboard and the
 * Minister(s) holding that portfolio, opened on nammatn.in. Only links that can be
 * built exactly (id/slug joins) are shown, plus the "classification only" caveat.
 */
@Composable
private fun AccountabilityCard(
    departmentSlug: String?,
    departmentName: String?,
    records: PublicRecords,
    tamil: Boolean,
) {
    val context = LocalContext.current
    SectionCard {
        Text(
            stringResource(R.string.detail_public_accountability),
            style = MaterialTheme.typography.labelMedium,
            fontWeight = FontWeight.SemiBold,
            color = Brand.Primary,
        )
        Text(
            stringResource(R.string.detail_related_public_records),
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.SemiBold,
        )
        records.assembly?.let { ac ->
            RecordLink(
                icon = Icons.Filled.LocationOn,
                kicker = stringResource(R.string.detail_record_assembly),
                title = buildString {
                    if (ac.acNumber > 0) append("AC ${ac.acNumber} ")
                    append(if (tamil && !ac.nameLocal.isNullOrBlank()) ac.nameLocal else ac.name)
                },
                onClick = { openWeb(context, "assemblies/${Uri.encode(ac.slug)}") },
            )
        }
        if (departmentSlug != null) {
            RecordLink(
                icon = Icons.Filled.AccountBalance,
                kicker = stringResource(R.string.detail_record_department),
                title = departmentName?.takeIf { it.isNotBlank() } ?: stringResource(R.string.detail_relevant_department),
                onClick = { openWeb(context, "departments/${Uri.encode(departmentSlug)}/dashboard") },
            )
        }
        records.ministers.forEach { m ->
            RecordLink(
                icon = Icons.Filled.Person,
                kicker = stringResource(R.string.detail_record_minister),
                title = if (tamil && !m.nameLocal.isNullOrBlank()) m.nameLocal else m.name,
                subtitle = m.position.takeIf { it.isNotBlank() },
                onClick = { openWeb(context, "government/ministers/${Uri.encode(m.slug)}") },
            )
        }
        if (records.loading) {
            Spacer(Modifier.height(10.dp))
            Text(
                stringResource(R.string.detail_records_loading),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.outline,
            )
        }
        Spacer(Modifier.height(12.dp))
        Text(
            stringResource(R.string.detail_records_note),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
private fun RecordLink(
    icon: ImageVector,
    kicker: String,
    title: String,
    subtitle: String? = null,
    onClick: () -> Unit,
) {
    Spacer(Modifier.height(8.dp))
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.5f))
            .clickable(onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(icon, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Text(kicker, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            Text(title, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
            if (subtitle != null) {
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        Spacer(Modifier.width(8.dp))
        Icon(
            Icons.AutoMirrored.Filled.OpenInNew,
            contentDescription = stringResource(R.string.detail_open_record),
            tint = MaterialTheme.colorScheme.outline,
            modifier = Modifier.size(16.dp),
        )
    }
}


@Composable
private fun MlaCard(name: String, party: String?, xHandles: List<XRecipient> = emptyList()) {
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                Modifier
                    .size(40.dp)
                    .clip(RoundedCornerShape(50))
                    .background(Brand.PrimarySoft),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Gavel, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(22.dp))
            }
            Spacer(Modifier.width(12.dp))
            Column {
                Text(
                    stringResource(R.string.detail_elected_rep),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(name, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
                if (!party.isNullOrBlank()) {
                    Text(party, style = MaterialTheme.typography.bodyMedium, color = Brand.Primary)
                }
                XHandleRow(xHandles)
            }
        }
    }
}

@Composable
private fun MiniMap(lat: Double, lng: Double, title: String) {
    val markerLatLng = LatLng(lat, lng)
    val cameraPositionState = rememberCameraPositionState {
        position = CameraPosition.fromLatLngZoom(markerLatLng, 15f)
    }
    val uiSettings = remember {
        MapUiSettings(
            scrollGesturesEnabled = false,
            zoomGesturesEnabled = false,
            tiltGesturesEnabled = false,
            rotationGesturesEnabled = false,
            zoomControlsEnabled = false,
            compassEnabled = false,
            mapToolbarEnabled = false,
        )
    }
    Box(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp)
            .height(180.dp)
            .clip(RoundedCornerShape(18.dp))
            .background(MaterialTheme.colorScheme.surfaceVariant),
    ) {
        // Lite mode renders the mini-map as a static bitmap (no SurfaceView), which
        // is right for a non-interactive thumbnail and avoids the SurfaceView surface
        // lingering in the window after navigating away (a stale "ghost" of this
        // screen bleeding into the feed).
        GoogleMap(
            modifier = Modifier.fillMaxSize(),
            cameraPositionState = cameraPositionState,
            uiSettings = uiSettings,
            properties = MapProperties(),
            googleMapOptionsFactory = { GoogleMapOptions().liteMode(true) },
        ) {
            Marker(state = remember(markerLatLng) { MarkerState(position = markerLatLng) }, title = title)
        }
    }
}

@Composable
private fun UpdateRow(update: IssueUpdate) {
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                update.authorName,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.SemiBold,
            )
            Spacer(Modifier.weight(1f))
            Text(
                relativeTime(update.createdAt, stringResource(R.string.time_just_now)),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.outline,
            )
        }
        if (update.body.isNotBlank()) {
            Spacer(Modifier.height(6.dp))
            Text(
                update.body,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurface,
            )
        }
        if (!update.photoUrl.isNullOrBlank()) {
            Spacer(Modifier.height(10.dp))
            AsyncImage(
                model = update.photoUrl,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier
                    .fillMaxWidth()
                    .aspectRatio(16f / 9f)
                    .clip(RoundedCornerShape(12.dp))
                    .background(MaterialTheme.colorScheme.surfaceVariant),
            )
        }
    }
}

@Composable
private fun MarkFixedButton(enabled: Boolean, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        enabled = enabled,
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp),
        shape = RoundedCornerShape(14.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = StatusColors.Resolved,
            contentColor = Color.White,
        ),
    ) {
        Icon(Icons.Filled.CheckCircle, contentDescription = null, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(8.dp))
        Text(stringResource(R.string.detail_mark_fixed), fontWeight = FontWeight.SemiBold)
    }
}

@Composable
private fun VisibilityCard(isPublic: Boolean, busy: Boolean, onChange: (Boolean) -> Unit) {
    SectionCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(
                    stringResource(
                        if (isPublic) R.string.detail_visibility_public else R.string.detail_visibility_private,
                    ),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                )
                Text(
                    stringResource(
                        if (isPublic) R.string.detail_visibility_public_desc else R.string.detail_visibility_private_desc,
                    ),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Spacer(Modifier.width(12.dp))
            Switch(
                checked = isPublic,
                onCheckedChange = { if (!busy) onChange(it) },
                enabled = !busy,
                colors = SwitchDefaults.colors(
                    checkedThumbColor = Color.White,
                    checkedTrackColor = Brand.Primary,
                ),
            )
        }
    }
}

@Composable
private fun CommentComposer(busy: Boolean, onPost: (String) -> Unit) {
    var text by remember { mutableStateOf("") }
    SectionCard {
        Text(
            stringResource(R.string.detail_add_update),
            style = MaterialTheme.typography.titleSmall,
            fontWeight = FontWeight.SemiBold,
        )
        Spacer(Modifier.height(8.dp))
        OutlinedTextField(
            value = text,
            onValueChange = { text = it },
            modifier = Modifier
                .fillMaxWidth()
                .height(90.dp),
            placeholder = { Text(stringResource(R.string.detail_add_update_hint)) },
            shape = RoundedCornerShape(12.dp),
        )
        Spacer(Modifier.height(10.dp))
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
            Button(
                onClick = {
                    onPost(text)
                    text = ""
                },
                enabled = !busy && text.isNotBlank(),
                shape = RoundedCornerShape(12.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Brand.Primary,
                    contentColor = Color.White,
                ),
            ) {
                Text(stringResource(R.string.detail_post_update), fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

@Composable
private fun MarkFixedDialog(
    busy: Boolean,
    onDismiss: () -> Unit,
    onSubmit: (String, ByteArray?) -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var note by remember { mutableStateOf("") }
    var photoUri by remember { mutableStateOf<Uri?>(null) }
    var photoBytes by remember { mutableStateOf<ByteArray?>(null) }

    val picker = rememberLauncherForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri ->
        if (uri != null) {
            photoUri = uri
            scope.launch {
                // Strip metadata off the evidence photo too, before it is uploaded.
                photoBytes = withContext(Dispatchers.IO) {
                    runCatching { context.contentResolver.openInputStream(uri)?.readBytes() }
                        .getOrNull()
                        ?.let { PhotoProcessor.stripAndResize(it) }
                }
            }
        }
    }

    Dialog(onDismissRequest = onDismiss) {
        Surface(shape = RoundedCornerShape(20.dp), color = MaterialTheme.colorScheme.surface) {
            Column(Modifier.padding(20.dp)) {
                Text(
                    stringResource(R.string.detail_mark_fixed_title),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                )
                Spacer(Modifier.height(4.dp))
                Text(
                    stringResource(R.string.detail_mark_fixed_body),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(14.dp))
                OutlinedTextField(
                    value = note,
                    onValueChange = { note = it },
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(96.dp),
                    placeholder = { Text(stringResource(R.string.detail_mark_fixed_note_hint)) },
                    shape = RoundedCornerShape(12.dp),
                )
                Spacer(Modifier.height(12.dp))
                if (photoUri != null) {
                    AsyncImage(
                        model = photoUri,
                        contentDescription = null,
                        contentScale = ContentScale.Crop,
                        modifier = Modifier
                            .fillMaxWidth()
                            .aspectRatio(16f / 9f)
                            .clip(RoundedCornerShape(12.dp))
                            .background(MaterialTheme.colorScheme.surfaceVariant),
                    )
                    TextButton(onClick = { photoUri = null; photoBytes = null }) {
                        Text(stringResource(R.string.detail_mark_fixed_remove_photo))
                    }
                } else {
                    OutlinedButton(
                        onClick = {
                            picker.launch(
                                PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly),
                            )
                        },
                        shape = RoundedCornerShape(12.dp),
                    ) {
                        Icon(Icons.Filled.PhotoLibrary, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                        Text(stringResource(R.string.detail_mark_fixed_add_photo))
                    }
                }
                Spacer(Modifier.height(18.dp))
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(onClick = onDismiss) {
                        Text(stringResource(R.string.action_cancel))
                    }
                    Spacer(Modifier.width(8.dp))
                    Button(
                        onClick = { onSubmit(note, photoBytes) },
                        enabled = !busy,
                        shape = RoundedCornerShape(12.dp),
                        colors = ButtonDefaults.buttonColors(
                            containerColor = StatusColors.Resolved,
                            contentColor = Color.White,
                        ),
                    ) {
                        Text(stringResource(R.string.detail_mark_fixed_submit), fontWeight = FontWeight.SemiBold)
                    }
                }
            }
        }
    }
}

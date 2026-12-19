package app.nammatn.feature.feed

import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.Image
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
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ListAlt
import androidx.compose.material.icons.filled.AccountBalance
import androidx.compose.material.icons.filled.BarChart
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.CardGiftcard
import androidx.compose.material.icons.filled.Category
import androidx.compose.material.icons.filled.ChevronRight
import androidx.compose.material.icons.filled.EmojiEvents
import androidx.compose.material.icons.filled.Groups
import androidx.compose.material.icons.filled.LocalHospital
import androidx.compose.material.icons.filled.LocalPolice
import androidx.compose.material.icons.filled.Map
import androidx.compose.material.icons.filled.Bolt
import androidx.compose.material.icons.filled.Construction
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.DirectionsBus
import androidx.compose.material.icons.filled.Gavel
import androidx.compose.material.icons.filled.Lightbulb
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Pets
import androidx.compose.material.icons.filled.Report
import androidx.compose.material.icons.filled.School
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.Shield
import androidx.compose.material.icons.filled.Storage
import androidx.compose.material.icons.filled.Factory
import androidx.compose.material.icons.filled.Landscape
import androidx.compose.material.icons.filled.Museum
import androidx.compose.material.icons.filled.Route
import androidx.compose.material.icons.filled.Waves
import androidx.compose.material.icons.filled.Work
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material.icons.filled.Water
import androidx.compose.material.icons.filled.WaterDrop
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SuggestionChip
import androidx.compose.material3.SuggestionChipDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.compose.runtime.LaunchedEffect
import app.nammatn.R
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.core.theme.Brand
import app.nammatn.data.model.FallbackCategories
import app.nammatn.data.model.HomeLeaderboardEntry
import app.nammatn.data.model.HomeModule
import app.nammatn.data.model.HomeNearPulse
import app.nammatn.data.model.HomeRepresentative
import app.nammatn.data.model.HomeResponse
import app.nammatn.data.model.HomeTopIssueType
import app.nammatn.data.model.Issue
import app.nammatn.data.model.IssueCategory
import app.nammatn.data.service.FeedScope
import app.nammatn.ui.EmptyState
import app.nammatn.ui.StatusPill
import app.nammatn.ui.ErrorState
import app.nammatn.ui.containerViewModel
import app.nammatn.ui.localizedLabel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FeedScreen(
    isAuthenticated: Boolean,
    onOpenIssue: (Int) -> Unit,
    onOpenMap: () -> Unit,
    onReportCategory: (String?) -> Unit,
    onOpenProfile: () -> Unit,
    onOpenActivity: () -> Unit,
) {
    val vm: FeedViewModel = containerViewModel { FeedViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()
    val listState = rememberLazyListState()
    val context = LocalContext.current

    // Routes a Home modules-grid tile: known native destinations navigate in-app,
    // everything else opens the matching web page in the browser (no new deps).
    fun openModule(module: HomeModule) {
        when (module.route.trim('/').substringBefore('/')) {
            "report" -> onReportCategory(null)
            "issues", "feed" -> { /* already home */ }
            "profile", "activity-my-reports" -> onOpenProfile()
            "activity" -> onOpenActivity()
            else -> runCatching {
                context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse("https://nammatn.in/${module.route.trimStart('/')}")))
            }
        }
    }

    // Prefetch well before the user hits bottom (~8 rows out) so the next page is
    // usually ready by the time they scroll there, removing the per-page spinner stall.
    val shouldLoadMore by remember {
        derivedStateOf {
            val last = listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0
            last >= listState.layoutInfo.totalItemsCount - 8
        }
    }
    LaunchedEffect(shouldLoadMore) {
        if (shouldLoadMore) vm.loadMore()
    }

    PullToRefreshBox(
        isRefreshing = ui.refreshing,
        onRefresh = vm::refresh,
        modifier = Modifier.fillMaxSize(),
    ) {
        LazyColumn(
            state = listState,
            modifier = Modifier
                .fillMaxSize()
                .background(MaterialTheme.colorScheme.background),
            contentPadding = PaddingValues(bottom = 96.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            item {
                FeedHero(
                    nearLabel = ui.nearPulse.locationLabel,
                    total = ui.nearPulse.total,
                    nearCount = ui.nearPulse.nearCount,
                    homePulse = ui.home?.nearPulse,
                    onOpenMap = onOpenMap,
                )
            }

            val home = ui.home
            if (home != null) {
                item {
                    HomeSections(
                        home = home,
                        onReportCategory = onReportCategory,
                        onOpenIssue = onOpenIssue,
                        onOpenProfile = onOpenProfile,
                        onOpenModule = ::openModule,
                    )
                }
            }

            item {
                Column(Modifier.padding(horizontal = 16.dp)) {
                    SearchField(query = ui.query, onChange = vm::onQueryChange)
                    Spacer(Modifier.height(10.dp))
                    ScopeTabs(scope = ui.scope, isAuthenticated = isAuthenticated, onSelect = vm::setScope)
                }
            }

            if (ui.offline) {
                item {
                    OfflineBanner(modifier = Modifier.padding(horizontal = 16.dp))
                }
            }

            when {
                ui.loading -> item {
                    Box(Modifier.fillMaxWidth().padding(top = 80.dp), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator(color = Brand.Primary)
                    }
                }
                ui.error != null && ui.issues.isEmpty() -> item {
                    ErrorState(message = ui.error!!, onRetry = { vm.load(reset = true) }, modifier = Modifier.padding(top = 40.dp))
                }
                ui.issues.isEmpty() -> item {
                    EmptyState(
                        icon = Icons.AutoMirrored.Filled.ListAlt,
                        title = stringResource(R.string.feed_empty_title),
                        message = when (ui.scope) {
                            FeedScope.Near -> stringResource(R.string.feed_empty_near)
                            FeedScope.Following -> stringResource(R.string.feed_empty_following)
                            else -> stringResource(R.string.feed_empty_all)
                        },
                        modifier = Modifier.padding(top = 32.dp),
                    )
                }
                else -> {
                    items(ui.issues, key = { it.id }) { issue ->
                        Box(Modifier.padding(horizontal = 16.dp)) {
                            IssueCard(issue = issue, onClick = { onOpenIssue(issue.id) })
                        }
                    }
                    if (ui.loadingMore) {
                        item {
                            Box(Modifier.fillMaxWidth().padding(16.dp), contentAlignment = Alignment.Center) {
                                CircularProgressIndicator(modifier = Modifier.size(28.dp), strokeWidth = 2.dp, color = Brand.Primary)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun FeedHero(
    nearLabel: String?,
    total: Int,
    nearCount: Int,
    homePulse: HomeNearPulse?,
    onOpenMap: () -> Unit,
) {
    // Inset, rounded hero card (matches iOS): brand glyph + Tamil wordmark + map/bell
    // on top, stats below, with a soft sand glow tucked into the corner.
    Box(
        Modifier
            .statusBarsPadding()
            .padding(start = 16.dp, end = 16.dp, top = 8.dp),
    ) {
        Box(
            Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(22.dp))
                .background(Brush.linearGradient(listOf(Brand.PrimaryDeep, Brand.Primary))),
        ) {
            Box(
                Modifier
                    .align(Alignment.TopEnd)
                    .offset(x = 26.dp, y = (-38).dp)
                    .size(150.dp)
                    .background(
                        Brush.radialGradient(listOf(Brand.AccentTint.copy(alpha = 0.22f), Color.Transparent)),
                        CircleShape,
                    ),
            )
            Column(Modifier.padding(16.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Image(
                        painter = painterResource(R.drawable.ic_splash_logo),
                        contentDescription = null,
                        modifier = Modifier.size(26.dp),
                    )
                    Spacer(Modifier.width(8.dp))
                    Text(
                        stringResource(R.string.brand_tagline),
                        color = Color.White,
                        fontSize = 18.sp,
                        fontWeight = FontWeight.Bold,
                    )
                    Spacer(Modifier.weight(1f))
                    HeroIconButton(Icons.Filled.Map, onOpenMap)
                    Spacer(Modifier.width(8.dp))
                    HeroIconButton(Icons.Filled.Notifications) {}
                }
                if (homePulse != null) {
                    Spacer(Modifier.height(16.dp))
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        HeroStat(Modifier.weight(1f), homePulse.statewideTotal, stringResource(R.string.home_stat_statewide))
                        HeroDivider()
                        HeroStat(Modifier.weight(1f), homePulse.nearTotal, stringResource(R.string.home_stat_near))
                        HeroDivider()
                        HeroStat(Modifier.weight(1f), homePulse.nearOpen, stringResource(R.string.home_stat_near_open))
                    }
                } else {
                    Spacer(Modifier.height(6.dp))
                    Text(
                        nearLabel?.let { stringResource(R.string.feed_subtitle_near, it) }
                            ?: stringResource(R.string.feed_subtitle_all),
                        color = Color.White.copy(alpha = 0.85f),
                        fontSize = 13.sp,
                    )
                    if (total > 0 || nearCount > 0) {
                        Spacer(Modifier.height(12.dp))
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            if (total > 0) {
                                StatPill(value = total, label = stringResource(R.string.feed_stat_total))
                                Spacer(Modifier.width(10.dp))
                            }
                            if (nearCount > 0) {
                                StatPill(value = nearCount, label = stringResource(R.string.feed_stat_near))
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun HeroIconButton(icon: androidx.compose.ui.graphics.vector.ImageVector, onClick: () -> Unit) {
    Box(
        Modifier
            .clip(RoundedCornerShape(10.dp))
            .background(Color.White.copy(alpha = 0.16f))
            .clickable(onClick = onClick)
            .padding(9.dp),
    ) {
        Icon(icon, contentDescription = null, tint = Color.White, modifier = Modifier.size(20.dp))
    }
}

@Composable
private fun HeroStat(modifier: Modifier, value: Int, label: String) {
    Column(modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        Text("$value", color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.Bold)
        Text(label, color = Color.White.copy(alpha = 0.78f), fontSize = 11.sp, maxLines = 1)
    }
}

@Composable
private fun HeroDivider() {
    Box(
        Modifier
            .padding(horizontal = 4.dp)
            .width(1.dp)
            .height(26.dp)
            .background(Color.White.copy(alpha = 0.2f)),
    )
}

@Composable
private fun StatPill(value: Int, label: String, modifier: Modifier = Modifier) {
    Column(
        modifier
            .background(Color.White.copy(alpha = 0.14f), RoundedCornerShape(12.dp))
            .padding(horizontal = 14.dp, vertical = 8.dp),
    ) {
        Text("$value", color = Color.White, fontSize = 18.sp, fontWeight = FontWeight.Bold)
        Text(label, color = Color.White.copy(alpha = 0.8f), fontSize = 11.sp)
    }
}

// ── Home header sections (GET /home, shared web+iOS contract) ──────────────
// Rendered as LazyColumn header items above the feed, in the order the web
// home surface uses. Every section is defensive: it renders nothing when its
// backing list/field is empty, since the server fills fields best-effort.

@Composable
private fun HomeSections(
    home: HomeResponse,
    onReportCategory: (String?) -> Unit,
    onOpenIssue: (Int) -> Unit,
    onOpenProfile: () -> Unit,
    onOpenModule: (HomeModule) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(20.dp)) {
        ReportIntentRow(onSelect = onReportCategory)

        if (home.myOpenIssues.count > 0) {
            MyOpenReportsCard(count = home.myOpenIssues.count, onClick = onOpenProfile)
        }

        if (home.recentIssues.isNotEmpty()) {
            RecentIssuesRow(issues = home.recentIssues, onOpenIssue = onOpenIssue)
        }

        if (home.topIssueTypes.isNotEmpty()) {
            TopIssueTypesGrid(types = home.topIssueTypes, onSelect = { onReportCategory(it.categorySlug) })
        }

        if (home.leaderboard.isNotEmpty()) {
            LeaderboardStrip(entries = home.leaderboard)
        }

        if (home.representatives.isNotEmpty()) {
            RepresentativesCard(reps = home.representatives)
        }

        if (home.modules.isNotEmpty()) {
            ModulesGrid(modules = home.modules, onOpenModule = onOpenModule)
        }
    }
}

/** Guided report-intent chips — top categories, tap opens Report pre-selected. */
@Composable
private fun ReportIntentRow(onSelect: (String) -> Unit) {
    Column {
        SectionTitle(stringResource(R.string.home_report_intent_title), modifier = Modifier.padding(horizontal = 16.dp))
        Spacer(Modifier.height(10.dp))
        LazyRow(
            contentPadding = PaddingValues(horizontal = 16.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            items(FallbackCategories, key = { it.slug }) { category ->
                ReportIntentChip(category = category, onClick = { onSelect(category.slug) })
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ReportIntentChip(category: IssueCategory, onClick: () -> Unit) {
    SuggestionChip(
        onClick = onClick,
        label = {
            Text(category.resolvedName, color = Brand.Primary, fontWeight = FontWeight.Medium)
        },
        icon = {
            Icon(
                imageVector = reportIntentIcon(category.resolvedSlug),
                contentDescription = null,
                tint = Brand.Primary,
                modifier = Modifier.size(18.dp),
            )
        },
        shape = RoundedCornerShape(20.dp),
        border = null,
        colors = SuggestionChipDefaults.suggestionChipColors(containerColor = Brand.PrimarySoft),
    )
}

/** Maps a category slug to a line icon for the report-intent chips (was an emoji). */
private fun reportIntentIcon(slug: String): androidx.compose.ui.graphics.vector.ImageVector = when (slug) {
    "roads-potholes" -> Icons.Filled.Construction
    "streetlights" -> Icons.Filled.Lightbulb
    "water-supply" -> Icons.Filled.WaterDrop
    "electricity" -> Icons.Filled.Bolt
    "drainage-sewage" -> Icons.Filled.Water
    "garbage-sanitation" -> Icons.Filled.Delete
    "public-health" -> Icons.Filled.LocalHospital
    "public-transport" -> Icons.Filled.DirectionsBus
    "education" -> Icons.Filled.School
    "corruption-bribery" -> Icons.Filled.Gavel
    "women-safety" -> Icons.Filled.Shield
    "stray-animals" -> Icons.Filled.Pets
    "public-safety-hazards" -> Icons.Filled.Warning
    else -> Icons.Filled.Report
}

/** "My open reports" — count + tap through to My Reports (Profile tab). */
@Composable
private fun MyOpenReportsCard(count: Int, onClick: () -> Unit) {
    Card(
        onClick = onClick,
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Brand.PrimarySoft),
    ) {
        Row(
            Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f)) {
                Text(
                    stringResource(R.string.home_my_reports_title),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                    color = Brand.PrimaryDeep,
                )
                Text(
                    stringResource(R.string.home_my_reports_count, count),
                    style = MaterialTheme.typography.bodyMedium,
                    color = Brand.PrimaryDeep,
                )
            }
            Text(
                stringResource(R.string.home_my_reports_cta),
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.SemiBold,
                color = Brand.Primary,
            )
            Icon(Icons.Filled.ChevronRight, contentDescription = null, tint = Brand.Primary)
        }
    }
}

/** Recent issues — a horizontally scrollable row of compact cards. */
@Composable
private fun RecentIssuesRow(issues: List<Issue>, onOpenIssue: (Int) -> Unit) {
    Column {
        SectionTitle(stringResource(R.string.home_recent_title), modifier = Modifier.padding(horizontal = 16.dp))
        Spacer(Modifier.height(10.dp))
        LazyRow(
            contentPadding = PaddingValues(horizontal = 16.dp),
            horizontalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            items(issues, key = { it.id }) { issue ->
                RecentIssueCard(issue = issue, onClick = { onOpenIssue(issue.id) })
            }
        }
    }
}

@Composable
private fun RecentIssueCard(issue: Issue, onClick: () -> Unit) {
    Card(
        onClick = onClick,
        modifier = Modifier.widthIn(min = 220.dp, max = 260.dp),
        shape = RoundedCornerShape(14.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(
                issue.title,
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.SemiBold,
                maxLines = 2,
                minLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            StatusPill(issue.status, small = true)
            Text(
                issue.placeLabel(LocaleManager.isTamil(), stringResource(R.string.place_tamil_nadu)),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

/** Category tiles from topIssueTypes — tapping one opens Report pre-scoped to it. */
@Composable
private fun TopIssueTypesGrid(types: List<HomeTopIssueType>, onSelect: (HomeTopIssueType) -> Unit) {
    Column(Modifier.padding(horizontal = 16.dp)) {
        SectionTitle(stringResource(R.string.home_categories_title))
        Spacer(Modifier.height(10.dp))
        types.chunked(3).forEach { rowTypes ->
            Row(
                Modifier
                    .fillMaxWidth()
                    .padding(bottom = 8.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                rowTypes.forEach { type ->
                    Column(
                        Modifier
                            .weight(1f)
                            .clip(RoundedCornerShape(12.dp))
                            .background(MaterialTheme.colorScheme.surfaceVariant)
                            .clickable { onSelect(type) }
                            .padding(vertical = 12.dp, horizontal = 8.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(2.dp),
                    ) {
                        Text("${type.count}", color = Brand.Primary, fontSize = 18.sp, fontWeight = FontWeight.Bold)
                        Text(
                            type.name,
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            textAlign = TextAlign.Center,
                            maxLines = 2,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }
                repeat(3 - rowTypes.size) { Spacer(Modifier.weight(1f)) }
            }
        }
    }
}

/** Compact leaderboard strip — top 3 contributors by points. */
@Composable
private fun LeaderboardStrip(entries: List<HomeLeaderboardEntry>) {
    Column(Modifier.padding(horizontal = 16.dp)) {
        SectionTitle(stringResource(R.string.home_leaderboard_title))
        Spacer(Modifier.height(10.dp))
        Card(
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
            elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
        ) {
            Column(Modifier.padding(horizontal = 16.dp, vertical = 8.dp)) {
                entries.forEachIndexed { index, entry ->
                    Row(
                        Modifier
                            .fillMaxWidth()
                            .padding(vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Icon(
                            Icons.Filled.EmojiEvents,
                            contentDescription = null,
                            tint = if (entry.rank == 1) Brand.Accent else MaterialTheme.colorScheme.outline,
                            modifier = Modifier.size(18.dp),
                        )
                        Spacer(Modifier.width(10.dp))
                        Text(
                            "#${entry.rank}",
                            style = MaterialTheme.typography.labelMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.widthIn(min = 24.dp),
                        )
                        Text(
                            entry.name,
                            style = MaterialTheme.typography.bodyMedium,
                            fontWeight = FontWeight.Medium,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.weight(1f),
                        )
                        Text(
                            stringResource(R.string.home_leaderboard_points, entry.points),
                            style = MaterialTheme.typography.labelMedium,
                            fontWeight = FontWeight.SemiBold,
                            color = Brand.Primary,
                        )
                    }
                    if (index != entries.lastIndex) {
                        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                    }
                }
            }
        }
    }
}

/** Representatives card — shown only when the server resolved acId/districtId. */
@Composable
private fun RepresentativesCard(reps: List<HomeRepresentative>) {
    Column(Modifier.padding(horizontal = 16.dp)) {
        SectionTitle(stringResource(R.string.home_representatives_title))
        Spacer(Modifier.height(10.dp))
        Card(
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
            elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
        ) {
            Column(Modifier.padding(horizontal = 16.dp, vertical = 8.dp)) {
                reps.forEachIndexed { index, rep ->
                    Row(
                        Modifier
                            .fillMaxWidth()
                            .padding(vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Icon(Icons.Filled.Groups, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text(
                                rep.name,
                                style = MaterialTheme.typography.bodyMedium,
                                fontWeight = FontWeight.SemiBold,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                            Text(
                                listOfNotNull(rep.role.takeIf { it.isNotBlank() }, rep.party, rep.constituency)
                                    .joinToString(" · "),
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                        }
                    }
                    if (index != reps.lastIndex) {
                        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                    }
                }
            }
        }
    }
}

/**
 * Modules grid — mirrors the web civic-module registry. A tile whose [HomeModule.route]
 * maps to a known native destination navigates in-app; anything else opens
 * https://nammatn.in/<route> in the browser (no new deps, plain ACTION_VIEW).
 */
@Composable
private fun ModulesGrid(modules: List<HomeModule>, onOpenModule: (HomeModule) -> Unit) {
    val enabled = modules.filter { it.enabled }
    if (enabled.isEmpty()) return
    Column(Modifier.padding(horizontal = 16.dp)) {
        SectionTitle(stringResource(R.string.home_modules_title))
        Spacer(Modifier.height(12.dp))
        enabled.chunked(4).forEach { rowModules ->
            Row(
                Modifier
                    .fillMaxWidth()
                    .padding(bottom = 14.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                rowModules.forEach { module ->
                    Column(
                        Modifier
                            .weight(1f)
                            .clip(RoundedCornerShape(12.dp))
                            .clickable { onOpenModule(module) }
                            .padding(vertical = 6.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(6.dp),
                    ) {
                        Box(
                            Modifier
                                .size(48.dp)
                                .background(Brand.PrimarySoft, CircleShape),
                            contentAlignment = Alignment.Center,
                        ) {
                            Icon(
                                imageVector = moduleIcon(module.icon),
                                contentDescription = null,
                                tint = Brand.Primary,
                                modifier = Modifier.size(24.dp),
                            )
                        }
                        Text(
                            // Only use the Tamil title when the app language is Tamil.
                            module.titleLocal?.takeIf { it.isNotBlank() && LocaleManager.isTamil() } ?: module.title,
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onSurface,
                            textAlign = TextAlign.Center,
                            maxLines = 2,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }
                repeat(4 - rowModules.size) { Spacer(Modifier.weight(1f)) }
            }
        }
    }
}

/**
 * The server sends the web's Lucide icon names (kebab-case, e.g. "building-2")
 * which aren't Material icon names — map the handful the module registry actually
 * uses onto an equivalent Material icon (mirrors the iOS sfSymbol map), falling
 * back to a generic tile icon. Previously the raw name string was drawn as text.
 */
private fun moduleIcon(name: String?): ImageVector = when (name) {
    "building-2" -> Icons.Filled.AccountBalance
    "flag" -> Icons.Filled.Campaign
    "chart-column" -> Icons.Filled.BarChart
    "book-open" -> Icons.Filled.CardGiftcard
    "users" -> Icons.Filled.Groups
    "heart-pulse" -> Icons.Filled.LocalHospital
    "shield" -> Icons.Filled.LocalPolice
    "map-pin" -> Icons.Filled.Map
    "database" -> Icons.Filled.Storage
    "factory" -> Icons.Filled.Factory
    "waves" -> Icons.Filled.Waves
    "route" -> Icons.Filled.Route
    "zap" -> Icons.Filled.Bolt
    "land-plot" -> Icons.Filled.Landscape
    "briefcase" -> Icons.Filled.Work
    "landmark" -> Icons.Filled.Museum
    else -> Icons.Filled.Category
}

@Composable
private fun SectionTitle(text: String, modifier: Modifier = Modifier) {
    Text(
        text,
        modifier = modifier,
        style = MaterialTheme.typography.titleMedium,
        fontWeight = FontWeight.Bold,
    )
}

/**
 * Soft, non-blocking indicator shown when the feed couldn't refresh over the network
 * but a cached first page ([FeedCache]) is still on screen — distinct from
 * [ErrorState], which replaces the list entirely.
 */
@Composable
private fun OfflineBanner(modifier: Modifier = Modifier) {
    Box(
        modifier
            .fillMaxWidth()
            .background(MaterialTheme.colorScheme.surfaceVariant, RoundedCornerShape(10.dp))
            .padding(horizontal = 12.dp, vertical = 8.dp),
    ) {
        Text(
            stringResource(R.string.feed_offline_cached),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SearchField(query: String, onChange: (String) -> Unit) {
    TextField(
        value = query,
        onValueChange = onChange,
        modifier = Modifier.fillMaxWidth(),
        placeholder = { Text(stringResource(R.string.feed_search_hint)) },
        leadingIcon = { Icon(Icons.Filled.Search, contentDescription = null) },
        singleLine = true,
        shape = RoundedCornerShape(14.dp),
        colors = TextFieldDefaults.colors(
            focusedContainerColor = MaterialTheme.colorScheme.surfaceVariant,
            unfocusedContainerColor = MaterialTheme.colorScheme.surfaceVariant,
            focusedIndicatorColor = Color.Transparent,
            unfocusedIndicatorColor = Color.Transparent,
        ),
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ScopeTabs(scope: FeedScope, isAuthenticated: Boolean, onSelect: (FeedScope) -> Unit) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        FeedScope.entries.filter { isAuthenticated || it != FeedScope.Following }.forEach { s ->
            FilterChip(
                selected = scope == s,
                onClick = { onSelect(s) },
                label = { Text(s.localizedLabel()) },
                colors = FilterChipDefaults.filterChipColors(
                    selectedContainerColor = Brand.Primary,
                    selectedLabelColor = Color.White,
                ),
            )
        }
    }
}

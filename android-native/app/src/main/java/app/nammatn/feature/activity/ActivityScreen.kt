package app.nammatn.feature.activity

import androidx.compose.foundation.background
import androidx.compose.foundation.border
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
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.EmojiEvents
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.MilitaryTech
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.theme.Brand
import app.nammatn.data.model.BadgeStatus
import app.nammatn.data.model.LeaderboardEntry
import app.nammatn.data.model.Reputation
import app.nammatn.data.model.ReputationStats
import app.nammatn.ui.ErrorState
import app.nammatn.ui.LoadingState
import app.nammatn.ui.containerViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ActivityScreen(onOpenIssue: (Int) -> Unit) {
    val vm: ActivityViewModel = containerViewModel { ActivityViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.activity_title), fontWeight = FontWeight.Bold) },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = MaterialTheme.colorScheme.background,
                ),
            )
        },
    ) { padding ->
        Box(
            Modifier
                .fillMaxSize()
                .padding(padding)
                .background(MaterialTheme.colorScheme.background),
        ) {
            when {
                ui.loading && ui.reputation == null -> LoadingState()
                ui.error != null && ui.reputation == null -> ErrorState(
                    message = ui.error!!,
                    onRetry = vm::load,
                )
                ui.reputation != null -> ActivityContent(
                    reputation = ui.reputation!!,
                    leaderboard = ui.leaderboard,
                    optInBusy = ui.optInBusy,
                    onSetOptIn = vm::setOptIn,
                )
            }
        }
    }
}

@Composable
private fun ActivityContent(
    reputation: Reputation,
    leaderboard: List<LeaderboardEntry>,
    optInBusy: Boolean,
    onSetOptIn: (Boolean) -> Unit,
) {
    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 96.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        item { ReputationCard(reputation) }
        item { StreakRow(reputation.stats) }
        item { StatsGrid(reputation.stats) }
        item { BadgesSection(reputation.allBadges) }
        item {
            LeaderboardSection(
                leaderboard = leaderboard,
                optIn = reputation.leaderboardOptIn,
                optInBusy = optInBusy,
                onSetOptIn = onSetOptIn,
            )
        }
    }
}

@Composable
private fun ReputationCard(rep: Reputation) {
    Column(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(20.dp))
            .background(Brush.verticalGradient(listOf(Brand.PrimaryDeep, Brand.Primary)))
            .padding(20.dp),
    ) {
        Row(verticalAlignment = Alignment.Bottom) {
            Text("${rep.points}", color = Color.White, fontSize = 44.sp, fontWeight = FontWeight.ExtraBold)
            Spacer(Modifier.width(8.dp))
            Text(
                stringResource(R.string.activity_points),
                color = Color.White.copy(alpha = 0.8f),
                fontSize = 15.sp,
                fontWeight = FontWeight.Medium,
                modifier = Modifier.padding(bottom = 8.dp),
            )
            Spacer(Modifier.weight(1f))
            Box(
                Modifier
                    .background(Color.White.copy(alpha = 0.16f), RoundedCornerShape(12.dp))
                    .padding(horizontal = 14.dp, vertical = 7.dp),
            ) {
                Text(rep.level, color = Brand.AccentTint, fontSize = 14.sp, fontWeight = FontWeight.Bold)
            }
        }
        Spacer(Modifier.height(16.dp))
        LinearProgressIndicator(
            progress = { rep.levelProgress },
            modifier = Modifier
                .fillMaxWidth()
                .height(8.dp)
                .clip(RoundedCornerShape(4.dp)),
            color = Brand.AccentTint,
            trackColor = Color.White.copy(alpha = 0.22f),
        )
        Spacer(Modifier.height(8.dp))
        Text(
            text = rep.nextLevel?.let { next ->
                val remaining = ((rep.nextLevelPoints ?: 0) - rep.points).coerceAtLeast(0)
                stringResource(R.string.activity_points_to_next, remaining, next)
            } ?: stringResource(R.string.activity_top_level),
            color = Color.White.copy(alpha = 0.85f),
            fontSize = 13.sp,
        )
    }
}

@Composable
private fun StreakRow(stats: ReputationStats) {
    Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        StreakTile(
            emoji = "🔥",
            value = stats.currentStreak,
            label = stringResource(R.string.activity_current_streak),
            modifier = Modifier.weight(1f),
        )
        StreakTile(
            emoji = "🏆",
            value = stats.longestStreak,
            label = stringResource(R.string.activity_longest_streak),
            modifier = Modifier.weight(1f),
        )
    }
}

@Composable
private fun StreakTile(emoji: String, value: Int, label: String, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .clip(RoundedCornerShape(16.dp))
            .background(Brand.AccentSoft)
            .padding(horizontal = 16.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(emoji, fontSize = 24.sp)
        Spacer(Modifier.width(12.dp))
        Column {
            Text("$value", color = Brand.Ink, fontSize = 22.sp, fontWeight = FontWeight.ExtraBold)
            Text(label, color = Brand.Ink2, fontSize = 12.sp)
        }
    }
}

@Composable
private fun StatsGrid(stats: ReputationStats) {
    val tiles = listOf(
        stats.reportsFiled to stringResource(R.string.activity_stat_reports_filed),
        stats.reportsVerified to stringResource(R.string.activity_stat_verified),
        stats.reportsResolved to stringResource(R.string.activity_stat_resolved),
        stats.votesCast to stringResource(R.string.activity_stat_votes_cast),
        stats.updatesPosted to stringResource(R.string.activity_stat_updates),
    )
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        tiles.chunked(2).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                row.forEach { (value, label) ->
                    StatTile(value = value, label = label, modifier = Modifier.weight(1f))
                }
                if (row.size == 1) Spacer(Modifier.weight(1f))
            }
        }
    }
}

@Composable
private fun StatTile(value: Int, label: String, modifier: Modifier = Modifier) {
    Column(
        modifier = modifier
            .clip(RoundedCornerShape(16.dp))
            .background(MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.5f))
            .padding(horizontal = 16.dp, vertical = 16.dp),
    ) {
        Text("$value", color = Brand.Primary, fontSize = 26.sp, fontWeight = FontWeight.ExtraBold)
        Spacer(Modifier.height(2.dp))
        Text(label, color = Brand.Ink2, fontSize = 13.sp)
    }
}

@Composable
private fun BadgesSection(badges: List<BadgeStatus>) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SectionHeader(stringResource(R.string.activity_badges))
        if (badges.isEmpty()) {
            Text(
                stringResource(R.string.activity_badges_empty),
                color = Brand.Ink2,
                fontSize = 13.sp,
            )
        } else {
            badges.chunked(2).forEach { row ->
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    row.forEach { badge ->
                        BadgeTile(badge = badge, modifier = Modifier.weight(1f))
                    }
                    if (row.size == 1) Spacer(Modifier.weight(1f))
                }
            }
        }
    }
}

@Composable
private fun BadgeTile(badge: BadgeStatus, modifier: Modifier = Modifier) {
    val container = if (badge.earned) Brand.AccentSoft else MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.4f)
    val accent = if (badge.earned) Brand.AccentHover else Brand.Ink3
    val titleColor = if (badge.earned) Brand.Ink else Brand.Ink2

    Column(
        modifier = modifier
            .clip(RoundedCornerShape(16.dp))
            .background(container)
            .then(
                if (badge.earned) Modifier
                else Modifier.border(1.dp, Brand.Border, RoundedCornerShape(16.dp)),
            )
            .padding(14.dp),
    ) {
        Icon(
            imageVector = if (badge.earned) Icons.Filled.MilitaryTech else Icons.Filled.Lock,
            contentDescription = null,
            tint = accent,
            modifier = Modifier.size(24.dp),
        )
        Spacer(Modifier.height(8.dp))
        Text(
            badge.label,
            color = titleColor,
            fontSize = 14.sp,
            fontWeight = FontWeight.Bold,
        )
        Spacer(Modifier.height(2.dp))
        Text(
            badge.criteria,
            color = if (badge.earned) Brand.Ink2 else Brand.Ink3,
            fontSize = 12.sp,
        )
    }
}

@Composable
private fun LeaderboardSection(
    leaderboard: List<LeaderboardEntry>,
    optIn: Boolean,
    optInBusy: Boolean,
    onSetOptIn: (Boolean) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Filled.EmojiEvents, contentDescription = null, tint = Brand.Accent, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(8.dp))
            Text(stringResource(R.string.activity_top_contributors), color = Brand.Ink, fontSize = 18.sp, fontWeight = FontWeight.Bold)
            Spacer(Modifier.weight(1f))
            Switch(
                checked = optIn,
                onCheckedChange = { if (!optInBusy) onSetOptIn(it) },
                enabled = !optInBusy,
                colors = SwitchDefaults.colors(
                    checkedThumbColor = Color.White,
                    checkedTrackColor = Brand.Primary,
                ),
            )
        }

        when {
            !optIn -> Text(
                stringResource(R.string.activity_leaderboard_optin),
                color = Brand.Ink2,
                fontSize = 13.sp,
            )
            leaderboard.isEmpty() -> Text(
                stringResource(R.string.activity_leaderboard_empty),
                color = Brand.Ink2,
                fontSize = 13.sp,
            )
            else -> Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                leaderboard.forEachIndexed { index, entry ->
                    LeaderboardRow(entry = entry, fallbackRank = index + 1)
                }
            }
        }
    }
}

@Composable
private fun LeaderboardRow(entry: LeaderboardEntry, fallbackRank: Int) {
    val rank = entry.rank ?: fallbackRank
    val topThree = rank <= 3
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.5f))
            .padding(horizontal = 14.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            modifier = Modifier
                .size(30.dp)
                .clip(RoundedCornerShape(15.dp))
                .background(if (topThree) Brand.AccentSoft else Color.Transparent),
            contentAlignment = Alignment.Center,
        ) {
            if (topThree) {
                Icon(Icons.Filled.Star, contentDescription = null, tint = Brand.AccentHover, modifier = Modifier.size(18.dp))
            } else {
                Text("$rank", color = Brand.Ink2, fontSize = 14.sp, fontWeight = FontWeight.Bold)
            }
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                entry.resolvedName.ifEmpty { stringResource(R.string.activity_anonymous_citizen) },
                color = Brand.Ink,
                fontSize = 15.sp,
                fontWeight = FontWeight.SemiBold,
            )
            Text(entry.level, color = Brand.Ink2, fontSize = 12.sp)
        }
        Text(
            "${entry.points}",
            color = Brand.Primary,
            fontSize = 16.sp,
            fontWeight = FontWeight.ExtraBold,
            textAlign = TextAlign.End,
        )
    }
}

@Composable
private fun SectionHeader(title: String) {
    Text(title, color = Brand.Ink, fontSize = 18.sp, fontWeight = FontWeight.Bold)
}

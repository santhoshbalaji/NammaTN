package app.nammatn.feature.feed

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import coil3.request.ImageRequest
import coil3.size.Precision
import app.nammatn.R
import app.nammatn.core.theme.Brand
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.core.theme.StatusColors
import app.nammatn.data.model.Issue
import app.nammatn.data.model.VerifyMeter
import app.nammatn.ui.StatusPill
import app.nammatn.ui.relativeTime

@Composable
fun IssueCard(issue: Issue, onClick: () -> Unit, showVerification: Boolean = true) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column {
            if (issue.photo != null) {
                val context = LocalContext.current
                // Card is full screen-width at a fixed 16:9 aspect ratio — cap the
                // decode size to that instead of loading/caching the full-res photo,
                // which is many times larger than the on-screen cell needs.
                val screenWidthPx = with(LocalConfiguration.current) { screenWidthDp * context.resources.displayMetrics.density }.toInt()
                val targetHeightPx = (screenWidthPx * 9f / 16f).toInt()
                AsyncImage(
                    model = ImageRequest.Builder(context)
                        .data(issue.photo)
                        .size(screenWidthPx, targetHeightPx)
                        .precision(Precision.INEXACT)
                        .build(),
                    contentDescription = null,
                    contentScale = ContentScale.Crop,
                    modifier = Modifier
                        .fillMaxWidth()
                        .aspectRatio(16f / 9f)
                        .background(MaterialTheme.colorScheme.surfaceVariant),
                )
            }
            Column(Modifier.padding(14.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    StatusPill(issue.status, small = true)
                    if (!issue.categoryName.isNullOrBlank()) {
                        Spacer(Modifier.width(8.dp))
                        Text(
                            buildString {
                                // Backend category icons are sometimes name strings
                                // ("bus") rather than emoji — only show true emoji.
                                issue.categoryIcon
                                    ?.takeIf { it.isNotBlank() && it.first().code > 0x2190 }
                                    ?.let { append("$it ") }
                                append(issue.categoryName)
                            },
                            style = MaterialTheme.typography.labelMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                    Spacer(Modifier.weight(1f))
                    Text(
                        relativeTime(issue.createdAt, stringResource(R.string.time_just_now)),
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.outline,
                    )
                }

                Spacer(Modifier.height(8.dp))
                Text(
                    issue.title,
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                if (issue.description.isNotBlank()) {
                    Spacer(Modifier.height(4.dp))
                    Text(
                        issue.description,
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                }

                Spacer(Modifier.height(10.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(
                        Icons.Filled.LocationOn,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.outline,
                        modifier = Modifier.size(15.dp),
                    )
                    Spacer(Modifier.width(3.dp))
                    Text(
                        issue.placeLabel(LocaleManager.isTamil(), stringResource(R.string.place_tamil_nadu)) +
                            if (issue.isApproximate) stringResource(R.string.map_approx_suffix) else "",
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f),
                    )
                    val meter = issue.verifyMeter
                    if (!meter.showsMeter && meter.confirms > 0) {
                        Spacer(Modifier.width(8.dp))
                        Icon(
                            Icons.Filled.CheckCircle,
                            contentDescription = null,
                            tint = Brand.Primary,
                            modifier = Modifier.size(15.dp),
                        )
                        Spacer(Modifier.width(3.dp))
                        Text(
                            "${meter.confirms}",
                            style = MaterialTheme.typography.labelMedium,
                            fontWeight = FontWeight.SemiBold,
                            color = Brand.Primary,
                        )
                    }
                }

                // Community verification: N/3 meter + "Help verify" / "Confirm fix"
                // while the gate is still open (web PR #129 card rail). Tapping the CTA
                // opens the issue, where the confirm / dispute buttons live.
                val meter = issue.verifyMeter
                if (meter.showsMeter && showVerification) {
                    Spacer(Modifier.height(10.dp))
                    VerifyMeterRow(meter = meter, onAction = onClick)
                }
            }
        }
    }
}

/**
 * The N/[VerifyMeter.total] confirmation meter with its call to action. Shared by the
 * feed card and the issue detail verification card.
 */
@Composable
fun VerifyMeterRow(meter: VerifyMeter, onAction: (() -> Unit)?, modifier: Modifier = Modifier) {
    val fix = meter.phase == VerifyMeter.Phase.FixReported
    val accent = if (fix) StatusColors.Pending else StatusColors.Verified
    val label = stringResource(if (fix) R.string.verify_fix_reported else R.string.verify_needs_verification)
    val countText = stringResource(R.string.verify_confirmations_count, meter.confirms, meter.total)
    Row(
        modifier = modifier
            .fillMaxWidth()
            .semantics(mergeDescendants = true) { contentDescription = "$label, $countText" },
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                label,
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.SemiBold,
                color = accent,
            )
            Spacer(Modifier.height(4.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Row(horizontalArrangement = Arrangement.spacedBy(3.dp)) {
                    repeat(meter.total) { seg ->
                        Box(
                            Modifier
                                .width(18.dp)
                                .height(5.dp)
                                .clip(RoundedCornerShape(3.dp))
                                .background(
                                    if (seg < meter.current) accent
                                    else MaterialTheme.colorScheme.surfaceVariant,
                                ),
                        )
                    }
                }
                Spacer(Modifier.width(8.dp))
                Text(
                    countText,
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        if (onAction != null) {
            TextButton(onClick = onAction) {
                Text(
                    stringResource(if (fix) R.string.verify_confirm_fix else R.string.verify_help_verify),
                    color = Brand.Primary,
                    fontWeight = FontWeight.SemiBold,
                )
            }
        }
    }
}

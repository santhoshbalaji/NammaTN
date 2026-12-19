package app.nammatn.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.nammatn.core.theme.StatusColors
import app.nammatn.data.model.IssueDisplayStatus

data class StatusVisual(val fg: Color, val bg: Color, val label: String)

fun visualFor(status: IssueDisplayStatus): StatusVisual = when (status) {
    IssueDisplayStatus.Verified -> StatusVisual(StatusColors.Verified, StatusColors.VerifiedBg, status.label)
    IssueDisplayStatus.Disputed -> StatusVisual(StatusColors.Disputed, StatusColors.DisputedBg, status.label)
    IssueDisplayStatus.FixPending -> StatusVisual(StatusColors.Pending, StatusColors.PendingBg, status.label)
    IssueDisplayStatus.Resolved -> StatusVisual(StatusColors.Resolved, StatusColors.ResolvedBg, status.label)
    IssueDisplayStatus.FixDisputed -> StatusVisual(StatusColors.Disputed, StatusColors.DisputedBg, status.label)
    else -> StatusVisual(StatusColors.Reported, StatusColors.ReportedBg, status.label)
}

@Composable
fun StatusPill(
    status: IssueDisplayStatus,
    modifier: Modifier = Modifier,
    small: Boolean = false,
) {
    val v = visualFor(status)
    // Localized label (English ⇄ தமிழ்) — v.label is the English fallback.
    val label = status.localizedLabel()
    Box(
        modifier = modifier
            .clip(RoundedCornerShape(50))
            .background(v.bg)
            .padding(if (small) PaddingValues(horizontal = 8.dp, vertical = 3.dp) else PaddingValues(horizontal = 11.dp, vertical = 5.dp)),
    ) {
        Text(
            text = label.uppercase(),
            color = v.fg,
            fontSize = if (small) 10.sp else 11.sp,
            fontWeight = FontWeight.Bold,
            letterSpacing = 0.5.sp,
            style = MaterialTheme.typography.labelSmall,
        )
    }
}

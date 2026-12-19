package app.nammatn.ui

import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import app.nammatn.R
import app.nammatn.data.model.IssueDisplayStatus
import app.nammatn.data.service.FeedScope

/**
 * Localized display labels for enums whose `label` fields are English-only. These
 * resolve against the active app locale (English ⇄ தமிழ்) via `stringResource`, so
 * status pills and feed tabs follow the language toggle.
 */

@Composable
fun IssueDisplayStatus.localizedLabel(): String = stringResource(
    when (this) {
        IssueDisplayStatus.Verified -> R.string.status_verified
        IssueDisplayStatus.Disputed -> R.string.status_disputed
        IssueDisplayStatus.FixPending -> R.string.status_fix_pending
        IssueDisplayStatus.Resolved -> R.string.status_resolved
        IssueDisplayStatus.FixDisputed -> R.string.status_fix_disputed
        else -> R.string.status_reported
    },
)

@Composable
fun FeedScope.localizedLabel(): String = stringResource(
    when (this) {
        FeedScope.All -> R.string.scope_all
        FeedScope.Near -> R.string.scope_near
        FeedScope.Following -> R.string.scope_following
    },
)

/** Localised label for a backend local-body kind (corporation | municipality | town_panchayat). */
@Composable
fun localBodyKindLabel(kind: String?): String? = when (kind?.lowercase()) {
    "corporation" -> stringResource(R.string.local_body_corporation)
    "municipality" -> stringResource(R.string.local_body_municipality)
    "town_panchayat" -> stringResource(R.string.local_body_town_panchayat)
    else -> null
}

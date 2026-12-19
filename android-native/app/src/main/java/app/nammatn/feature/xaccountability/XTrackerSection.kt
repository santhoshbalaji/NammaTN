package app.nammatn.feature.xaccountability

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.OpenInNew
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.ContentCopy
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Flag
import androidx.compose.material.icons.filled.Share
import androidx.compose.material.icons.filled.Verified
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MenuAnchorType
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.graphics.ColorUtils
import app.nammatn.R
import app.nammatn.core.theme.Brand
import app.nammatn.core.theme.BrandDark
import app.nammatn.data.generated.XPost
import app.nammatn.data.generated.XTracker
import app.nammatn.data.model.IssueDetail
import app.nammatn.data.model.IssueDisplayStatus
import app.nammatn.feature.moderation.ReportContentDialog
import app.nammatn.feature.xaccountability.XLogic.StageRowState
import app.nammatn.ui.localizedLabel
import app.nammatn.ui.visualFor
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

/** Formats an RFC 3339 timestamp with [pattern] in the UI language ("" when unparseable). */
private fun formatDate(value: String?, pattern: String, lang: String): String {
    val instant = XLogic.parseInstant(value) ?: return ""
    return DateTimeFormatter.ofPattern(pattern, Locale.forLanguageTag(lang))
        .withZone(ZoneId.systemDefault())
        .format(instant)
}

@Composable
private fun stageLabel(stage: String): String =
    XLogic.stageLabelRes(stage)?.let { stringResource(it) } ?: stage

/**
 * Theme colours for the share card. Mirrors the CSS tokens `share-card.service.ts`
 * resolves: brand-fill → [Brand.PrimaryDeep], civic-mid → AccentBright, civic-soft →
 * AccentSoft (all generated from design-tokens/tokens.json); surfaces/text come from
 * the Material scheme.
 */
@Composable
fun rememberShareCardPalette(): ShareCardPalette {
    val cs = MaterialTheme.colorScheme
    val dark = isSystemInDarkTheme()
    return remember(cs, dark) {
        val brand = (if (dark) BrandDark.PrimaryDeep else Brand.PrimaryDeep).toArgb()
        val ink = (if (dark) BrandDark.Navy else Brand.Ink).toArgb()
        ShareCardPalette(
            frame = cs.onSurface.toArgb(),
            paper = cs.surface.toArgb(),
            surface = cs.surfaceVariant.toArgb(),
            textPrimary = cs.onSurface.toArgb(),
            textSecondary = cs.onSurfaceVariant.toArgb(),
            textMuted = cs.onSurfaceVariant.toArgb(),
            // Text over the photo / brand hero is always light.
            inverse = cs.onPrimary.toArgb(),
            border = cs.outline.toArgb(),
            brand = brand,
            // brand-fill-hover: a deeper teal, derived from the brand token.
            brandStrong = ColorUtils.blendARGB(brand, ink, 0.25f),
            accent = (if (dark) BrandDark.AccentBright else Brand.AccentBright).toArgb(),
            accentSoft = cs.secondaryContainer.toArgb(),
            ink = ink,
            chipText = cs.onSurface.toArgb(),
        )
    }
}

/** Issue facts + localised copy for the share images. */
@Composable
fun rememberXCardInputs(detail: IssueDetail, lang: String): XCardInputs {
    val palette = rememberShareCardPalette()
    val strings = ShareCardStrings(
        publicRecord = stringResource(R.string.x_card_public_record),
        citizenReport = stringResource(R.string.x_card_citizen_report),
        civicIssue = stringResource(R.string.x_card_civic_issue),
        accountability = stringResource(R.string.x_card_accountability),
        taggedOnX = stringResource(R.string.x_card_tagged_on_x),
        postedByCitizen = stringResource(R.string.x_card_posted_by_citizen),
        disclosure = stringResource(R.string.x_card_disclosure),
        openToVerify = stringResource(R.string.x_card_open_to_verify),
        communityTracked = stringResource(R.string.x_card_community_tracked),
    )
    val stageLabels = listOf("initial", "followup", "escalation_minister", "escalation_cm", "resolution")
        .associateWith { stageLabel(it) }
    val tamil = lang == "ta"
    return XCardInputs(
        issueId = detail.id,
        title = detail.title,
        description = detail.description,
        categoryName = detail.categoryName,
        statusLabel = detail.status.localizedLabel(),
        statusColor = visualFor(detail.status).fg.toArgb(),
        place = listOfNotNull(detail.acName, detail.districtName).filter { it.isNotBlank() }
            .joinToString(" · ").ifBlank { detail.placeLabel(tamil, "") }.ifBlank { null },
        photoUrl = detail.photo,
        lang = lang,
        palette = palette,
        strings = strings,
        stageLabels = stageLabels,
        day = stringResource(R.string.x_day),
        headlineInitial = stringResource(R.string.x_card_headline_initial),
        stillUnresolved = stringResource(R.string.x_card_still_unresolved),
        escalatedMinister = stringResource(R.string.x_card_escalated_minister),
        escalatedCm = stringResource(R.string.x_card_escalated_cm),
        resolved = stringResource(R.string.x_stage_resolution),
    )
}

/**
 * "Hold officials accountable on X" (spec §2): header, escalation steps, one of
 * note / next-step / composer, the X timeline and the official-reply link-back.
 * Only composed once the tracker has loaded (a load error hides it entirely).
 */
@Composable
fun XTrackerSection(
    vm: XTrackerViewModel,
    t: XTracker,
    isAuthenticated: Boolean,
    lang: String,
    onSignIn: () -> Unit,
) {
    vm.flagTarget?.let {
        ReportContentDialog(
            busy = vm.flagBusy,
            onDismiss = { if (!vm.flagBusy) vm.flagTarget = null },
            onSubmit = { reason, note -> vm.flag(reason, note) },
        )
    }

    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            XHeader()
            XLadder(t, lang)

            val draft = t.draft
            val next = t.nextStage
            when {
                !t.eligible -> Text(
                    stringResource(R.string.x_ineligible_note),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                draft == null && t.isReporter && next != null -> XNextNote(stageLabel(next.stage), formatDate(next.dueAt, "d MMM", lang))
                draft != null -> XComposer(vm, t, isAuthenticated, onSignIn)
            }

            vm.error?.let {
                Text(stringResource(it), color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
            }
            vm.notice?.let {
                Text(stringResource(it), color = MaterialTheme.colorScheme.tertiary, style = MaterialTheme.typography.bodySmall, fontWeight = FontWeight.SemiBold)
            }

            val timeline = XLogic.timeline(t)
            if (timeline.isNotEmpty()) XTimeline(vm, t, timeline, lang)

            if (t.eligible && t.posts.isNotEmpty() && isAuthenticated) {
                XLinkField(
                    label = stringResource(R.string.x_response_label),
                    value = vm.responseUrl,
                    onValueChange = { vm.responseUrl = it },
                    placeholder = "https://x.com/official/status/…",
                    action = stringResource(R.string.x_record_reply),
                    busy = vm.busy,
                    onSubmit = vm::recordResponse,
                )
            }
        }
    }
}

@Composable
private fun XHeader() {
    Row(verticalAlignment = Alignment.Top) {
        Box(
            Modifier
                .size(36.dp)
                .clip(RoundedCornerShape(9.dp))
                .background(MaterialTheme.colorScheme.onSurface),
            contentAlignment = Alignment.Center,
        ) {
            // The plain "𝕏" glyph, not the X logo asset.
            Text("𝕏", color = MaterialTheme.colorScheme.surface, fontWeight = FontWeight.ExtraBold, fontSize = 17.sp)
        }
        Spacer(Modifier.width(12.dp))
        Column {
            Text(
                stringResource(R.string.x_title),
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
                modifier = Modifier.semantics { heading() },
            )
            Spacer(Modifier.height(2.dp))
            Text(
                stringResource(R.string.x_subtitle),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun XLadder(t: XTracker, lang: String) {
    val now = remember(t) { Instant.now() }
    val ladderLabel = stringResource(R.string.x_escalation_steps)
    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier.semantics { contentDescription = ladderLabel },
    ) {
        t.stages.forEach { st ->
            val state = XLogic.stageRowState(t, st, now)
            val whenText = when (state) {
                StageRowState.Posted -> stringResource(R.string.x_row_posted)
                StageRowState.DueNow -> stringResource(R.string.x_row_due)
                StageRowState.Skipped -> stringResource(R.string.x_row_skipped)
                StageRowState.Day0 -> stringResource(R.string.x_row_day0)
                StageRowState.Date -> formatDate(st.dueAt, "d MMM", lang)
            }
            LadderStep(stageLabel(st.stage), whenText, done = st.posted, due = state == StageRowState.DueNow, skipped = state == StageRowState.Skipped)
        }
        if (t.resolved) {
            val posted = XLogic.posted(t, "resolution")
            LadderStep(
                stringResource(R.string.x_stage_resolution),
                stringResource(if (posted) R.string.x_row_posted else R.string.x_row_due),
                done = posted,
                due = !posted,
                skipped = false,
            )
        }
    }
}

@Composable
private fun LadderStep(label: String, whenText: String, done: Boolean, due: Boolean, skipped: Boolean) {
    val cs = MaterialTheme.colorScheme
    Surface(
        shape = RoundedCornerShape(10.dp),
        color = if (due) cs.primaryContainer else cs.surfaceVariant,
        border = BorderStroke(1.dp, if (due) cs.primary else cs.outlineVariant),
        modifier = Modifier.alpha(if (skipped) 0.6f else 1f),
    ) {
        Column(Modifier.padding(horizontal = 10.dp, vertical = 7.dp)) {
            Box(
                Modifier
                    .size(16.dp)
                    .clip(CircleShape)
                    .background(if (done) RESOLVED_FG else Color.Transparent),
                contentAlignment = Alignment.Center,
            ) {
                if (done) {
                    Icon(Icons.Filled.Check, contentDescription = null, tint = cs.surface, modifier = Modifier.size(11.dp))
                } else {
                    Box(
                        Modifier
                            .size(14.dp)
                            .clip(CircleShape)
                            .background(if (due) cs.primary.copy(alpha = 0.25f) else cs.outline),
                    )
                }
            }
            Spacer(Modifier.height(3.dp))
            Text(label, style = MaterialTheme.typography.labelMedium, fontWeight = FontWeight.SemiBold, color = cs.onSurface)
            Text(
                whenText,
                style = MaterialTheme.typography.labelSmall,
                color = if (due) cs.primary else cs.onSurfaceVariant,
                fontWeight = if (due) FontWeight.SemiBold else FontWeight.Normal,
            )
        }
    }
}

/** The "done" dot uses the resolved status hue (design token status-resolved). */
private val RESOLVED_FG: Color = visualFor(IssueDisplayStatus.Resolved).fg

@Composable
private fun XNextNote(stage: String, date: String) {
    Surface(
        shape = RoundedCornerShape(10.dp),
        color = MaterialTheme.colorScheme.secondaryContainer,
    ) {
        Text(
            "${stringResource(R.string.x_next)} $stage · $date. ${stringResource(R.string.x_next_remind)}",
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSecondaryContainer,
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 12.dp, vertical = 10.dp),
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun XComposer(vm: XTrackerViewModel, t: XTracker, isAuthenticated: Boolean, onSignIn: () -> Unit) {
    val d = t.draft ?: return
    val context = LocalContext.current
    val cs = MaterialTheme.colorScheme
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Spacer(Modifier.height(2.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Filled.Campaign, contentDescription = null, tint = cs.primary, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(6.dp))
            Text(
                when (XLogic.composeTitle(t)) {
                    XLogic.ComposeTitle.Supporter -> stringResource(R.string.x_compose_supporter)
                    XLogic.ComposeTitle.Initial -> stringResource(R.string.x_compose_initial)
                    XLogic.ComposeTitle.Resolution -> stringResource(R.string.x_compose_resolution)
                    XLogic.ComposeTitle.Escalate ->
                        "${stringResource(R.string.x_day)} ${t.ageDays} · ${stringResource(R.string.x_compose_escalate)}"
                },
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.SemiBold,
            )
        }

        // Tag chips.
        val tagsLabel = stringResource(R.string.x_tags_label)
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(6.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
            modifier = Modifier.semantics { contentDescription = tagsLabel },
        ) {
            vm.tags.forEach { tag -> TagChip(vm, tag, isAuthenticated) }
        }

        // Add a handle.
        Row(verticalAlignment = Alignment.CenterVertically) {
            OutlinedTextField(
                value = vm.newTag,
                onValueChange = { vm.newTag = it.take(16) },
                modifier = Modifier.weight(1f),
                singleLine = true,
                prefix = { Text("@", color = cs.onSurfaceVariant) },
                placeholder = { Text(stringResource(R.string.x_add_handle), maxLines = 1, overflow = TextOverflow.Ellipsis) },
                label = null,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Ascii, imeAction = ImeAction.Done, autoCorrectEnabled = false),
                keyboardActions = KeyboardActions(onDone = { vm.addTag() }),
                shape = RoundedCornerShape(12.dp),
            )
            Spacer(Modifier.width(8.dp))
            OutlinedButton(onClick = vm::addTag, enabled = vm.newTag.isNotBlank()) {
                Text(stringResource(R.string.x_add))
            }
        }
        vm.tagError?.let { Text(stringResource(it), color = cs.error, style = MaterialTheme.typography.labelSmall) }

        if (vm.lastCustom.isNotEmpty() && isAuthenticated) {
            val h = vm.lastCustom
            Column {
                Text(
                    "${stringResource(R.string.x_is)} @$h ${stringResource(R.string.x_an_officials_account)}",
                    style = MaterialTheme.typography.bodySmall,
                    color = cs.onSurfaceVariant,
                )
                LinkButton(stringResource(R.string.x_tell_us_whose)) { vm.openFeedback("missing", handle = h) }
            }
        }

        if (t.missing.isNotEmpty()) {
            Column {
                Text(stringResource(R.string.x_missing_intro), style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
                t.missing.forEach { m ->
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(m.label, style = MaterialTheme.typography.bodySmall, color = cs.onSurface, modifier = Modifier.weight(1f, fill = false))
                        if (isAuthenticated) {
                            Spacer(Modifier.width(6.dp))
                            LinkButton(stringResource(R.string.x_suggest_their_handle)) { vm.openFeedback("missing", recipient = m) }
                        }
                    }
                }
            }
        }

        vm.feedback?.let { fb -> XFeedbackFormView(vm, t, fb) }

        // Post text + counter.
        OutlinedTextField(
            value = vm.text,
            onValueChange = { vm.text = it },
            modifier = Modifier.fillMaxWidth(),
            minLines = 4,
            label = { Text(stringResource(R.string.x_post_text)) },
            shape = RoundedCornerShape(12.dp),
        )
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                "${vm.weight}/${XLogic.LIMIT}",
                style = MaterialTheme.typography.labelSmall,
                color = if (vm.overLimit) cs.error else cs.onSurfaceVariant,
                fontWeight = if (vm.overLimit) FontWeight.Bold else FontWeight.Normal,
            )
            Spacer(Modifier.width(10.dp))
            Text(
                "+ ${d.url}",
                style = MaterialTheme.typography.labelSmall,
                color = cs.onSurfaceVariant,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
        }

        // Share image preview.
        vm.imagePreview?.let { img ->
            Row(verticalAlignment = Alignment.CenterVertically) {
                Image(
                    bitmap = img,
                    contentDescription = stringResource(R.string.x_image_alt),
                    contentScale = ContentScale.Fit,
                    modifier = Modifier
                        .width(84.dp)
                        .clip(RoundedCornerShape(8.dp)),
                )
                Spacer(Modifier.width(12.dp))
                Text(stringResource(R.string.x_image_caption), style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
            }
        }

        // Actions.
        val canPost = !vm.overLimit && vm.cardReady
        val chooserTitle = stringResource(R.string.x_post_with_image)
        val copyLabel = stringResource(R.string.x_post_text)
        val openX = {
            if (canPost && XShare.openExternal(context, XLogic.intentUrl(vm.text, d.url, d.inReplyTo))) vm.onOpened()
        }
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            val file = vm.imageFile
            if (file != null) {
                Button(
                    onClick = { if (canPost) XShare.shareImage(context, t.issueId, file, XLogic.shareText(vm.text, d.url), chooserTitle) },
                    enabled = canPost,
                ) {
                    if (!vm.cardReady) {
                        CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp, color = cs.onPrimary)
                    } else {
                        Icon(Icons.Filled.Share, contentDescription = null, modifier = Modifier.size(18.dp))
                    }
                    Spacer(Modifier.width(6.dp))
                    Text(stringResource(R.string.x_post_with_image))
                }
                OutlinedButton(onClick = openX, enabled = canPost) {
                    Text(stringResource(R.string.x_text_only))
                    Spacer(Modifier.width(4.dp))
                    Icon(Icons.AutoMirrored.Filled.OpenInNew, contentDescription = null, modifier = Modifier.size(16.dp))
                }
            } else {
                Button(onClick = openX, enabled = canPost) {
                    if (!vm.cardReady) {
                        CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp, color = cs.onPrimary)
                        Spacer(Modifier.width(6.dp))
                    }
                    Text(stringResource(R.string.x_post_on_x))
                    Spacer(Modifier.width(4.dp))
                    Icon(Icons.AutoMirrored.Filled.OpenInNew, contentDescription = null, modifier = Modifier.size(16.dp))
                }
            }
            TextButton(onClick = {
                if (XShare.copy(context, copyLabel, XLogic.copyText(vm.text, d.url))) vm.markCopied()
            }) {
                Icon(if (vm.copied) Icons.Filled.Check else Icons.Filled.ContentCopy, contentDescription = null, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(4.dp))
                Text(stringResource(if (vm.copied) R.string.x_copied else R.string.x_copy_text))
            }
        }
        Text(stringResource(R.string.x_fine_print), style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)

        if (isAuthenticated) {
            XLinkField(
                label = stringResource(if (vm.opened) R.string.x_link_after_open else R.string.x_link_before_open),
                value = vm.postUrl,
                onValueChange = { vm.postUrl = it },
                placeholder = "https://x.com/you/status/…",
                action = stringResource(R.string.x_save_link),
                busy = vm.busy,
                onSubmit = vm::record,
            )
        } else {
            Row(verticalAlignment = Alignment.CenterVertically) {
                LinkButton(stringResource(R.string.x_sign_in), onClick = onSignIn)
                Spacer(Modifier.width(4.dp))
                Text(stringResource(R.string.x_sign_in_suffix), style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
            }
        }
    }
}

@Composable
private fun TagChip(vm: XTrackerViewModel, tag: XTag, isAuthenticated: Boolean) {
    val context = LocalContext.current
    val cs = MaterialTheme.colorScheme
    val role = if (tag.custom) stringResource(R.string.x_role_custom) else XLogic.roleLabelRes(tag.role)?.let { stringResource(it) } ?: tag.label
    Surface(
        shape = RoundedCornerShape(999.dp),
        color = cs.background,
        border = BorderStroke(1.dp, if (tag.custom) cs.secondary else cs.outline),
    ) {
        Row(
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.padding(start = 10.dp, end = 2.dp),
        ) {
            Text(role, style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
            Spacer(Modifier.width(5.dp))
            Text(
                "@${tag.handle}",
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.SemiBold,
                color = cs.primary,
                modifier = Modifier.clickable { XShare.openExternal(context, "https://x.com/${tag.handle}") },
            )
            tag.sourceUrl?.takeIf { it.isNotBlank() }?.let { src ->
                IconButton(onClick = { XShare.openExternal(context, src) }, modifier = Modifier.size(30.dp)) {
                    Icon(
                        Icons.Filled.Verified,
                        contentDescription = stringResource(R.string.x_verified_source),
                        tint = MaterialTheme.colorScheme.tertiary,
                        modifier = Modifier.size(15.dp),
                    )
                }
            }
            if (!tag.custom && isAuthenticated) {
                IconButton(onClick = { vm.openFeedback("wrong", chip = tag) }, modifier = Modifier.size(30.dp)) {
                    Icon(
                        Icons.Filled.Flag,
                        contentDescription = "${stringResource(R.string.x_report_wrong)} @${tag.handle}",
                        tint = cs.onSurfaceVariant,
                        modifier = Modifier.size(14.dp),
                    )
                }
            }
            IconButton(onClick = { vm.removeTag(tag.handle) }, modifier = Modifier.size(30.dp)) {
                Icon(
                    Icons.Filled.Close,
                    contentDescription = "${stringResource(R.string.x_remove_tag_prefix)} @${tag.handle}",
                    tint = cs.onSurfaceVariant,
                    modifier = Modifier.size(14.dp),
                )
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun XFeedbackFormView(vm: XTrackerViewModel, t: XTracker, fb: XFeedbackForm) {
    val cs = MaterialTheme.colorScheme
    Surface(shape = RoundedCornerShape(12.dp), color = cs.surfaceVariant, border = BorderStroke(1.dp, cs.outline)) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(
                if (fb.kind == "wrong") "${stringResource(R.string.x_report_wrong)} @${fb.currentHandle.orEmpty()}"
                else stringResource(R.string.x_suggest_title),
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.Bold,
            )
            if (fb.kind == "missing") {
                val options = t.missing.map { "${it.role}|${it.label}" to it.label } + ("other|" to stringResource(R.string.x_someone_else))
                var expanded by remember { mutableStateOf(false) }
                ExposedDropdownMenuBox(expanded = expanded, onExpandedChange = { expanded = it }) {
                    OutlinedTextField(
                        value = options.firstOrNull { it.first == fb.office }?.second ?: options.last().second,
                        onValueChange = {},
                        readOnly = true,
                        label = { Text(stringResource(R.string.x_whose_account)) },
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) },
                        modifier = Modifier
                            .menuAnchor(MenuAnchorType.PrimaryNotEditable)
                            .fillMaxWidth(),
                    )
                    ExposedDropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
                        options.forEach { (value, label) ->
                            DropdownMenuItem(
                                text = { Text(label) },
                                onClick = {
                                    vm.feedback = fb.copy(office = value)
                                    expanded = false
                                },
                            )
                        }
                    }
                }
                if (fb.isOther) {
                    FormField(
                        label = stringResource(R.string.x_office_or_official),
                        value = fb.other,
                        placeholder = stringResource(R.string.x_office_placeholder),
                    ) { vm.feedback = fb.copy(other = it.take(120)) }
                }
            }
            FormField(
                label = stringResource(if (fb.kind == "wrong") R.string.x_correct_handle else R.string.x_handle),
                value = fb.handle,
                placeholder = "@handle",
            ) { vm.feedback = fb.copy(handle = it.take(16)) }
            FormField(
                label = stringResource(R.string.x_source_link),
                value = fb.source,
                placeholder = "https://",
                keyboardType = KeyboardType.Uri,
            ) { vm.feedback = fb.copy(source = it) }
            FormField(
                label = stringResource(R.string.x_note_optional),
                value = fb.note,
            ) { vm.feedback = fb.copy(note = it.take(500)) }
            Row(verticalAlignment = Alignment.CenterVertically) {
                Button(onClick = vm::sendFeedback, enabled = !vm.busy) {
                    if (vm.busy) {
                        CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp, color = cs.onPrimary)
                        Spacer(Modifier.width(6.dp))
                    }
                    Text(stringResource(R.string.x_send_to_nammatn))
                }
                Spacer(Modifier.width(8.dp))
                TextButton(onClick = { vm.feedback = null }) { Text(stringResource(R.string.action_cancel)) }
            }
            Text(stringResource(R.string.x_suggest_fine), style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
        }
    }
}

@Composable
private fun FormField(
    label: String,
    value: String,
    placeholder: String? = null,
    keyboardType: KeyboardType = KeyboardType.Text,
    onValueChange: (String) -> Unit,
) {
    OutlinedTextField(
        value = value,
        onValueChange = onValueChange,
        label = { Text(label) },
        placeholder = placeholder?.let { { Text(it) } },
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = keyboardType),
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(12.dp),
    )
}

@Composable
private fun XLinkField(
    label: String,
    value: String,
    onValueChange: (String) -> Unit,
    placeholder: String,
    action: String,
    busy: Boolean,
    onSubmit: () -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(label, style = MaterialTheme.typography.labelMedium, fontWeight = FontWeight.SemiBold, color = MaterialTheme.colorScheme.onSurfaceVariant)
        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            placeholder = { Text(placeholder, maxLines = 1, overflow = TextOverflow.Ellipsis) },
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Done, autoCorrectEnabled = false),
            keyboardActions = KeyboardActions(onDone = { onSubmit() }),
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(12.dp),
        )
        OutlinedButton(onClick = onSubmit, enabled = !busy && value.isNotBlank()) {
            if (busy) {
                CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp)
                Spacer(Modifier.width(6.dp))
            }
            Text(action)
        }
    }
}

@Composable
private fun LinkButton(text: String, onClick: () -> Unit) {
    TextButton(onClick = onClick, contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = 4.dp, vertical = 0.dp)) {
        Text(text, style = MaterialTheme.typography.labelMedium, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
private fun XTimeline(vm: XTrackerViewModel, t: XTracker, timeline: List<XPost>, lang: String) {
    val context = LocalContext.current
    val cs = MaterialTheme.colorScheme
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(verticalAlignment = Alignment.Bottom) {
            Text(
                stringResource(R.string.x_on_x),
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.Bold,
                modifier = Modifier.semantics { heading() },
            )
            Spacer(Modifier.width(8.dp))
            Text(
                "${t.posts.size} ${stringResource(R.string.x_posts)} · ${t.responses.size} ${stringResource(R.string.x_official_responses)}",
                style = MaterialTheme.typography.labelSmall,
                color = cs.onSurfaceVariant,
            )
        }
        timeline.forEach { p ->
            val verified = visualFor(IssueDisplayStatus.Verified)
            Surface(
                shape = RoundedCornerShape(12.dp),
                color = if (p.official) verified.bg else cs.background,
                border = BorderStroke(1.dp, if (p.official) verified.fg.copy(alpha = 0.4f) else cs.outlineVariant),
            ) {
                Column(Modifier.padding(12.dp)) {
                    @OptIn(ExperimentalLayoutApi::class)
                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                        verticalArrangement = Arrangement.spacedBy(2.dp),
                        itemVerticalAlignment = Alignment.CenterVertically,
                    ) {
                        Surface(
                            shape = RoundedCornerShape(999.dp),
                            color = if (p.official) verified.fg else cs.surfaceVariant,
                        ) {
                            Text(
                                if (p.official) p.officialLabel?.takeIf { it.isNotBlank() } ?: stringResource(R.string.x_stage_response)
                                else stageLabel(p.stage),
                                style = MaterialTheme.typography.labelSmall,
                                fontWeight = FontWeight.SemiBold,
                                color = if (p.official) cs.surface else cs.onSurfaceVariant,
                                modifier = Modifier.padding(horizontal = 8.dp, vertical = 2.dp),
                            )
                        }
                        Text(
                            p.authorName.ifBlank { "@${p.authorHandle}" },
                            style = MaterialTheme.typography.labelMedium,
                            fontWeight = FontWeight.SemiBold,
                        )
                        if (p.authorName.isNotBlank()) {
                            Text("@${p.authorHandle}", style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
                        }
                        if (p.byReporter) {
                            Text(stringResource(R.string.x_reporter), style = MaterialTheme.typography.labelSmall, color = cs.primary, fontWeight = FontWeight.SemiBold)
                        }
                        Text(formatDate(p.recordedAt, "d MMM y", lang), style = MaterialTheme.typography.labelSmall, color = cs.onSurfaceVariant)
                    }
                    if (p.text.isNotBlank()) {
                        Spacer(Modifier.height(6.dp))
                        // Stored oEmbed text as plain text: no X embed, web view or SDK.
                        Text(p.text, style = MaterialTheme.typography.bodyMedium)
                    }
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        TextButton(onClick = { XShare.openExternal(context, p.url) }) {
                            Text(stringResource(R.string.x_view_on_x), style = MaterialTheme.typography.labelMedium)
                            Spacer(Modifier.width(3.dp))
                            Icon(Icons.AutoMirrored.Filled.OpenInNew, contentDescription = null, modifier = Modifier.size(14.dp))
                        }
                        if (p.canRemove) {
                            TextButton(onClick = { vm.remove(p) }, enabled = !vm.busy) {
                                Icon(Icons.Filled.Delete, contentDescription = null, tint = cs.onSurfaceVariant, modifier = Modifier.size(14.dp))
                                Spacer(Modifier.width(3.dp))
                                Text(stringResource(R.string.x_remove_link), style = MaterialTheme.typography.labelMedium, color = cs.onSurfaceVariant)
                            }
                        } else {
                            // Play UGC: third-party X text shown in-app must be reportable.
                            TextButton(onClick = { vm.flagTarget = p }) {
                                Icon(Icons.Filled.Flag, contentDescription = null, tint = cs.onSurfaceVariant, modifier = Modifier.size(14.dp))
                                Spacer(Modifier.width(3.dp))
                                Text(stringResource(R.string.report_content_action), style = MaterialTheme.typography.labelMedium, color = cs.onSurfaceVariant)
                            }
                        }
                    }
                }
            }
        }
    }
}

/**
 * Post-report invite (spec §8), shown at the top of a just-created eligible issue:
 * the action scrolls to the X section; the close button dismisses it.
 */
@Composable
fun XInviteBanner(onShare: () -> Unit, onDismiss: () -> Unit) {
    val cs = MaterialTheme.colorScheme
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = cs.secondaryContainer),
        elevation = CardDefaults.cardElevation(defaultElevation = 0.dp),
    ) {
        Row(Modifier.padding(start = 16.dp, top = 14.dp, bottom = 14.dp, end = 4.dp), verticalAlignment = Alignment.Top) {
            Box(
                Modifier
                    .size(36.dp)
                    .clip(RoundedCornerShape(9.dp))
                    .background(cs.onSurface),
                contentAlignment = Alignment.Center,
            ) {
                Text("𝕏", color = cs.surface, fontWeight = FontWeight.ExtraBold, fontSize = 17.sp)
            }
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    stringResource(R.string.x_invite_title),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.Bold,
                    color = cs.onSecondaryContainer,
                )
                Spacer(Modifier.height(4.dp))
                Text(
                    stringResource(R.string.x_invite_body),
                    style = MaterialTheme.typography.bodySmall,
                    color = cs.onSecondaryContainer,
                )
                Spacer(Modifier.height(10.dp))
                Button(onClick = onShare) { Text(stringResource(R.string.x_invite_action)) }
            }
            IconButton(onClick = onDismiss) {
                Icon(Icons.Filled.Close, contentDescription = stringResource(R.string.action_dismiss), tint = cs.onSecondaryContainer)
            }
        }
    }
}

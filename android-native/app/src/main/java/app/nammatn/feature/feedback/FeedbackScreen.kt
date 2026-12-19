package app.nammatn.feature.feedback

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Shield
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CheckboxDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.theme.Brand
import app.nammatn.ui.containerViewModel

private fun FeedbackCategory.labelRes(): Int = when (this) {
    FeedbackCategory.Bug -> R.string.feedback_cat_bug
    FeedbackCategory.Suggestion -> R.string.feedback_cat_suggestion
    FeedbackCategory.ContentCorrection -> R.string.feedback_cat_content
    FeedbackCategory.Accessibility -> R.string.feedback_cat_accessibility
    FeedbackCategory.Other -> R.string.feedback_cat_other
}

private fun FeedbackCategory.hintRes(): Int = when (this) {
    FeedbackCategory.Bug -> R.string.feedback_cat_bug_hint
    FeedbackCategory.Suggestion -> R.string.feedback_cat_suggestion_hint
    FeedbackCategory.ContentCorrection -> R.string.feedback_cat_content_hint
    FeedbackCategory.Accessibility -> R.string.feedback_cat_accessibility_hint
    FeedbackCategory.Other -> R.string.feedback_cat_other_hint
}

private fun ratingWordRes(rating: Int): Int = when (rating) {
    1 -> R.string.feedback_rating_1
    2 -> R.string.feedback_rating_2
    3 -> R.string.feedback_rating_3
    4 -> R.string.feedback_rating_4
    5 -> R.string.feedback_rating_5
    else -> R.string.feedback_rating_none
}

/**
 * "Share feedback" — private product feedback to the NammaTN team (web PR #167).
 * Available signed in or as a guest; only signed-in users can opt in to be contacted.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FeedbackScreen(isAuthenticated: Boolean, onBack: () -> Unit) {
    val vm: FeedbackViewModel = containerViewModel { FeedbackViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.feedback_title), fontWeight = FontWeight.SemiBold) },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.action_back))
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(containerColor = MaterialTheme.colorScheme.surface),
            )
        },
    ) { padding ->
        Column(
            Modifier
                .padding(padding)
                .fillMaxWidth()
                .verticalScroll(rememberScrollState())
                .imePadding()
                .padding(horizontal = 16.dp)
                .padding(top = 12.dp, bottom = 32.dp),
            verticalArrangement = Arrangement.spacedBy(18.dp),
        ) {
            Text(
                stringResource(R.string.feedback_heading),
                style = MaterialTheme.typography.headlineSmall,
                fontWeight = FontWeight.Bold,
            )
            Text(
                stringResource(R.string.feedback_lede),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            TrustNote()

            val receipt = ui.receipt
            if (receipt != null) {
                Receipt(
                    reference = receipt.referenceCode,
                    signedIn = receipt.signedIn,
                    onAnother = vm::startAnother,
                )
            } else {
                // 1. Rating
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(
                            stringResource(R.string.feedback_q_rating),
                            style = MaterialTheme.typography.titleSmall,
                            fontWeight = FontWeight.SemiBold,
                            modifier = Modifier.weight(1f),
                        )
                        Text(
                            stringResource(ratingWordRes(ui.rating)),
                            style = MaterialTheme.typography.labelMedium,
                            color = Brand.Primary,
                        )
                    }
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        for (value in 1..5) {
                            val selected = ui.rating >= value
                            val word = stringResource(ratingWordRes(value))
                            Box(
                                Modifier
                                    .size(48.dp)
                                    .clip(CircleShape)
                                    .background(if (selected) Brand.Primary else MaterialTheme.colorScheme.surface)
                                    .border(1.dp, if (selected) Brand.Primary else Brand.Border, CircleShape)
                                    .selectable(
                                        selected = ui.rating == value,
                                        role = Role.RadioButton,
                                        onClick = { vm.setRating(value) },
                                    )
                                    .semantics { contentDescription = "$value — $word" },
                                contentAlignment = Alignment.Center,
                            ) {
                                Text(
                                    value.toString(),
                                    fontWeight = FontWeight.Bold,
                                    color = if (selected) Color.White else MaterialTheme.colorScheme.onSurface,
                                )
                            }
                        }
                    }
                }

                // 2. Category
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        stringResource(R.string.feedback_q_category),
                        style = MaterialTheme.typography.titleSmall,
                        fontWeight = FontWeight.SemiBold,
                    )
                    FeedbackCategory.entries.forEach { cat ->
                        val selected = ui.category == cat
                        Column(
                            Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(12.dp))
                                .border(
                                    if (selected) 2.dp else 1.dp,
                                    if (selected) Brand.Primary else Brand.Border,
                                    RoundedCornerShape(12.dp),
                                )
                                .background(if (selected) Brand.PrimarySoft else MaterialTheme.colorScheme.surface)
                                .selectable(selected = selected, role = Role.RadioButton, onClick = { vm.setCategory(cat) })
                                .padding(horizontal = 14.dp, vertical = 10.dp),
                        ) {
                            Text(stringResource(cat.labelRes()), fontWeight = FontWeight.SemiBold)
                            Text(
                                stringResource(cat.hintRes()),
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }

                // 3. Message
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(
                        stringResource(R.string.feedback_q_message),
                        style = MaterialTheme.typography.titleSmall,
                        fontWeight = FontWeight.SemiBold,
                    )
                    Text(
                        stringResource(R.string.feedback_message_privacy),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    OutlinedTextField(
                        value = ui.message,
                        onValueChange = vm::setMessage,
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(160.dp),
                        placeholder = { Text(stringResource(R.string.feedback_message_hint)) },
                        shape = RoundedCornerShape(12.dp),
                        supportingText = {
                            Text("${ui.message.length} / $FEEDBACK_MAX_CHARS")
                        },
                    )
                }

                if (isAuthenticated) {
                    Row(
                        Modifier
                            .fillMaxWidth()
                            .toggleable(
                                value = ui.allowContact,
                                role = Role.Checkbox,
                                onValueChange = vm::setAllowContact,
                            ),
                        verticalAlignment = Alignment.Top,
                    ) {
                        Checkbox(
                            checked = ui.allowContact,
                            onCheckedChange = null,
                            colors = CheckboxDefaults.colors(checkedColor = Brand.Primary),
                        )
                        Spacer(Modifier.width(8.dp))
                        Column(Modifier.weight(1f)) {
                            Text(stringResource(R.string.feedback_allow_contact), fontWeight = FontWeight.SemiBold)
                            Text(
                                stringResource(R.string.feedback_allow_contact_desc),
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                } else {
                    Row(
                        Modifier
                            .fillMaxWidth()
                            .clip(RoundedCornerShape(12.dp))
                            .background(MaterialTheme.colorScheme.surfaceVariant)
                            .padding(12.dp),
                        verticalAlignment = Alignment.Top,
                    ) {
                        Icon(Icons.Filled.Lock, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                        Column {
                            Text(stringResource(R.string.feedback_anonymous_title), fontWeight = FontWeight.SemiBold)
                            Text(
                                stringResource(R.string.feedback_anonymous_body),
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }

                val errorRes = when (ui.problem) {
                    FeedbackProblem.NoRating -> R.string.feedback_err_rating
                    FeedbackProblem.TooShort -> R.string.feedback_err_short
                    FeedbackProblem.TooLong -> R.string.feedback_err_long
                    null -> if (ui.failed) R.string.feedback_err_send else null
                }
                if (errorRes != null) {
                    Text(
                        stringResource(errorRes),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.error,
                    )
                }

                Button(
                    onClick = { vm.submit(isAuthenticated) },
                    enabled = !ui.submitting,
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(52.dp),
                    shape = RoundedCornerShape(14.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = Brand.Primary, contentColor = Color.White),
                ) {
                    if (ui.submitting) {
                        CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp, color = Color.White)
                        Spacer(Modifier.width(8.dp))
                        Text(stringResource(R.string.feedback_sending), fontWeight = FontWeight.SemiBold)
                    } else {
                        Text(stringResource(R.string.feedback_send), fontWeight = FontWeight.SemiBold)
                    }
                }
            }
        }
    }
}

@Composable
private fun TrustNote() {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(Brand.AccentSoft)
            .padding(12.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Icon(Icons.Filled.Shield, contentDescription = null, tint = Brand.AccentHover, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(8.dp))
        Column {
            Text(
                stringResource(R.string.feedback_trust_title),
                fontWeight = FontWeight.SemiBold,
                color = MaterialTheme.colorScheme.onSurface,
            )
            Text(
                stringResource(R.string.feedback_trust_body),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun Receipt(reference: String, signedIn: Boolean, onAnother: () -> Unit) {
    Column(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .border(1.dp, Brand.Border, RoundedCornerShape(16.dp))
            .background(MaterialTheme.colorScheme.surface)
            .padding(20.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Icon(Icons.Filled.CheckCircle, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(36.dp))
        Text(
            stringResource(R.string.feedback_received_title),
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.Bold,
        )
        Text(stringResource(R.string.feedback_reference_label), style = MaterialTheme.typography.bodyMedium)
        Text(reference, style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Bold, color = Brand.Primary)
        Text(
            stringResource(if (signedIn) R.string.feedback_receipt_signed_in else R.string.feedback_receipt_anonymous),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(4.dp))
        OutlinedButton(onClick = onAnother, shape = RoundedCornerShape(12.dp)) {
            Text(stringResource(R.string.feedback_share_more))
        }
    }
}

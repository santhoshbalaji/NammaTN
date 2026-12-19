package app.nammatn.feature.moderation

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.RadioButton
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
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import app.nammatn.R
import app.nammatn.core.theme.Brand

/**
 * The six canonical report reasons the backend accepts on POST /flags. [wire] is the
 * value sent to the server; [labelRes] is the localized picker label. "Other" enables
 * the optional free-text note.
 */
enum class ReportReason(val wire: String, @StringRes val labelRes: Int) {
    Spam("spam", R.string.report_reason_spam),
    Harassment("harassment", R.string.report_reason_harassment),
    HateOrAbuse("hate_or_abuse", R.string.report_reason_hate_or_abuse),
    Misinformation("misinformation", R.string.report_reason_misinformation),
    PersonalInfo("personal_info", R.string.report_reason_personal_info),
    Other("other", R.string.report_reason_other),
}

/**
 * Reason-picker dialog for flagging objectionable content. Works for any target type
 * (the caller decides what to flag); it only collects a [ReportReason] and, for
 * "Other", an optional note, then hands them back via [onSubmit]. The caller performs
 * the actual POST /flags and shows the confirmation.
 */
@Composable
fun ReportContentDialog(
    busy: Boolean,
    onDismiss: () -> Unit,
    onSubmit: (reason: String, note: String?) -> Unit,
) {
    var selected by remember { mutableStateOf(ReportReason.Spam) }
    var note by remember { mutableStateOf("") }

    Dialog(onDismissRequest = { if (!busy) onDismiss() }) {
        Surface(shape = RoundedCornerShape(20.dp), color = MaterialTheme.colorScheme.surface) {
            Column(
                Modifier
                    .padding(20.dp)
                    .verticalScroll(rememberScrollState()),
            ) {
                Text(
                    stringResource(R.string.report_content_title),
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                )
                Spacer(Modifier.height(4.dp))
                Text(
                    stringResource(R.string.report_content_body),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(12.dp))

                ReportReason.entries.forEach { reason ->
                    Row(
                        Modifier
                            .fillMaxWidth()
                            .selectable(
                                selected = selected == reason,
                                enabled = !busy,
                                onClick = { selected = reason },
                            )
                            .padding(vertical = 6.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        RadioButton(
                            selected = selected == reason,
                            onClick = { if (!busy) selected = reason },
                        )
                        Spacer(Modifier.size(8.dp))
                        Text(
                            stringResource(reason.labelRes),
                            style = MaterialTheme.typography.bodyLarge,
                        )
                    }
                }

                if (selected == ReportReason.Other) {
                    Spacer(Modifier.height(8.dp))
                    OutlinedTextField(
                        value = note,
                        onValueChange = { note = it },
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(96.dp),
                        placeholder = { Text(stringResource(R.string.report_content_note_hint)) },
                        shape = RoundedCornerShape(12.dp),
                        enabled = !busy,
                    )
                }

                Spacer(Modifier.height(18.dp))
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(onClick = onDismiss, enabled = !busy) {
                        Text(stringResource(R.string.action_cancel))
                    }
                    Spacer(Modifier.size(8.dp))
                    Button(
                        onClick = {
                            onSubmit(
                                selected.wire,
                                note.takeIf { selected == ReportReason.Other },
                            )
                        },
                        enabled = !busy,
                        shape = RoundedCornerShape(12.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = Brand.Primary),
                    ) {
                        if (busy) {
                            CircularProgressIndicator(
                                modifier = Modifier.size(18.dp),
                                strokeWidth = 2.dp,
                                color = androidx.compose.ui.graphics.Color.White,
                            )
                        } else {
                            Text(
                                stringResource(R.string.report_content_submit),
                                fontWeight = FontWeight.SemiBold,
                            )
                        }
                    }
                }
            }
        }
    }
}

package app.nammatn.feature.report

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.net.Uri
import android.view.WindowManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AddAPhoto
import androidx.compose.material.icons.filled.ArrowDropDown
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.PhotoCamera
import androidx.compose.material.icons.filled.PhotoLibrary
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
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
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.FileProvider
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.core.theme.Brand
import app.nammatn.data.model.CategoryField
import app.nammatn.data.model.IssueCategory
import app.nammatn.feature.feed.IssueCard
import app.nammatn.ui.containerViewModel
import app.nammatn.ui.localBodyKindLabel
import coil3.compose.AsyncImage
import com.google.accompanist.permissions.ExperimentalPermissionsApi
import com.google.accompanist.permissions.isGranted
import com.google.accompanist.permissions.rememberPermissionState
import kotlinx.coroutines.launch
import java.io.File

/** Walks the [ContextWrapper] chain to find the hosting [Activity] (Compose contexts are often wrapped). */
private fun Context.findActivity(): Activity? {
    var ctx = this
    while (ctx is ContextWrapper) {
        if (ctx is Activity) return ctx
        ctx = ctx.baseContext
    }
    return null
}

@OptIn(ExperimentalMaterial3Api::class, ExperimentalPermissionsApi::class)
@Composable
fun ReportScreen(isAnonymous: Boolean, onClose: () -> Unit, onSubmitted: (Int) -> Unit) {
    val vm: ReportViewModel = containerViewModel { ReportViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val snackbar = remember { SnackbarHostState() }
    val container = app.nammatn.core.di.LocalAppContainer.current

    // Sensitive reports (e.g. women & child safety) must not be screenshotted or
    // captured in the recent-apps thumbnail while this screen is on top.
    DisposableEffect(ui.isSensitive) {
        val activity = context.findActivity()
        if (ui.isSensitive) {
            activity?.window?.setFlags(
                WindowManager.LayoutParams.FLAG_SECURE,
                WindowManager.LayoutParams.FLAG_SECURE,
            )
        }
        onDispose {
            activity?.window?.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }

    // Keep the chosen/captured Uri for preview; bytes are handed to the VM.
    var photoUri by remember { mutableStateOf<Uri?>(null) }
    var pendingCameraUri by remember { mutableStateOf<Uri?>(null) }

    // One-shot: consume a women-safety pre-selection and/or a shared image that opened
    // this screen (App Shortcut / share-target). We clear each flag as we consume it so
    // re-entering Report normally doesn't re-apply a stale share.
    LaunchedEffect(Unit) {
        if (container.pendingReportSensitive.value) {
            vm.prefillSensitive()
            container.pendingReportSensitive.value = false
        }
        container.pendingReportCategory.value?.let { slug ->
            vm.selectCategory(slug)
            container.pendingReportCategory.value = null
        }
        // /report?… App Link or a map facility's "Report an issue here".
        container.pendingReportPrefill.value?.let { prefill ->
            container.pendingReportPrefill.value = null
            vm.applyPrefill(prefill)
        }
        container.pendingSharedImage.value?.let { bytes ->
            container.pendingSharedImage.value = null
            // Persist to a cache file so the preview has a Uri to render; the bytes
            // themselves go to the VM (same path a gallery pick takes).
            val file = File(File(context.cacheDir, "captures").apply { mkdirs() }, "shared_${System.currentTimeMillis()}.jpg")
            val uri = runCatching {
                file.writeBytes(bytes)
                FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
            }.getOrNull()
            if (uri != null) photoUri = uri
            vm.setPhoto(bytes)
        }
    }

    fun ingest(uri: Uri?) {
        if (uri == null) return
        scope.launch {
            val bytes = runCatching {
                context.contentResolver.openInputStream(uri)?.readBytes()
            }.getOrNull()
            if (bytes != null && bytes.isNotEmpty()) {
                photoUri = uri
                vm.setPhoto(bytes)
            } else {
                snackbar.showSnackbar(context.getString(R.string.report_photo_read_error))
            }
        }
    }

    val galleryLauncher = rememberLauncherForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri -> ingest(uri) }

    val cameraLauncher = rememberLauncherForActivityResult(
        ActivityResultContracts.TakePicture(),
    ) { success -> if (success) ingest(pendingCameraUri) else pendingCameraUri = null }

    fun launchGallery() {
        galleryLauncher.launch(
            PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly),
        )
    }

    fun launchCamera() {
        val dir = File(context.cacheDir, "captures").apply { mkdirs() }
        val file = File(dir, "report_${System.currentTimeMillis()}.jpg")
        val uri = FileProvider.getUriForFile(
            context, "${context.packageName}.fileprovider", file,
        )
        pendingCameraUri = uri
        cameraLauncher.launch(uri)
    }

    val cameraPermission = rememberPermissionState(android.Manifest.permission.CAMERA) { granted ->
        if (granted) launchCamera()
    }
    val locationPermission = rememberPermissionState(android.Manifest.permission.ACCESS_FINE_LOCATION) { granted ->
        if (granted) vm.fetchLocation()
    }

    fun requestCamera() {
        if (cameraPermission.status.isGranted) launchCamera() else cameraPermission.launchPermissionRequest()
    }

    fun requestLocation() {
        if (locationPermission.status.isGranted) vm.fetchLocation() else locationPermission.launchPermissionRequest()
    }

    // Surface submit errors as a snackbar.
    LaunchedEffect(ui.submitError) {
        ui.submitError?.let {
            snackbar.showSnackbar(it)
            vm.dismissSubmitError()
        }
    }

    // One-shot completion.
    LaunchedEffect(ui.submittedId) {
        ui.submittedId?.let { onSubmitted(it) }
    }

    // Queued offline: the report is safely persisted and will be sent automatically
    // once the network returns. Tell the user, then close back to the feed.
    LaunchedEffect(ui.queuedOffline) {
        if (ui.queuedOffline) {
            snackbar.showSnackbar(context.getString(R.string.report_queued_offline))
            onClose()
        }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.report_title), fontWeight = FontWeight.SemiBold) },
                navigationIcon = {
                    IconButton(onClick = onClose) {
                        Icon(Icons.Filled.Close, contentDescription = stringResource(R.string.report_close))
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = MaterialTheme.colorScheme.surface,
                ),
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
        containerColor = MaterialTheme.colorScheme.background,
    ) { padding ->
        Column(
            Modifier
                .padding(padding)
                .fillMaxWidth()
                .verticalScroll(rememberScrollState())
                .imePadding()
                .padding(horizontal = 16.dp)
                .padding(top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(20.dp),
        ) {
            if (isAnonymous) {
                Text(
                    stringResource(R.string.report_anonymous_notice),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }

            // The anonymous endpoint cannot use authenticated upload-presign, so
            // never offer a photo picker whose selection would be silently dropped.
            if (!isAnonymous) {
                SectionLabel(stringResource(R.string.report_section_photo), required = true)
                PhotoBlock(
                    photoUri = photoUri,
                    onTakePhoto = ::requestCamera,
                    onChooseGallery = ::launchGallery,
                    onRemove = {
                        photoUri = null
                        pendingCameraUri = null
                        vm.clearPhoto()
                    },
                )
            }

            // 2. Category
            SectionLabel(stringResource(R.string.report_section_category), required = true)
            CategoryChips(
                categories = ui.categories,
                selected = ui.categorySlug,
                onSelect = vm::selectCategory,
            )

            // 5a. Sensitive banner (only when sensitive)
            if (ui.isSensitive) SensitiveBanner()

            // 2b. Category-specific parameters (declared per category by the backend)
            if (ui.selectedCategoryFields.isNotEmpty()) {
                Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                    ui.selectedCategoryFields.forEach { field ->
                        CategoryFieldInput(
                            field = field,
                            value = ui.attributes[field.key].orEmpty(),
                            onValueChange = { vm.setAttribute(field.key, it) },
                        )
                    }
                }
            }

            // 3. Title + description
            SectionLabel(stringResource(R.string.report_section_title), required = true)
            OutlinedTextField(
                value = ui.title,
                onValueChange = vm::setTitle,
                modifier = Modifier.fillMaxWidth(),
                placeholder = { Text(stringResource(R.string.report_title_hint)) },
                singleLine = true,
                shape = RoundedCornerShape(12.dp),
            )

            SectionLabel(stringResource(R.string.report_section_description))
            OutlinedTextField(
                value = ui.description,
                onValueChange = vm::setDescription,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(120.dp),
                placeholder = { Text(stringResource(R.string.report_description_hint)) },
                shape = RoundedCornerShape(12.dp),
            )

            // 4. Location
            SectionLabel(stringResource(R.string.report_section_location), required = true)
            if (ui.mineralAssetId != null) {
                PrefillNote(stringResource(R.string.report_mining_linked_private))
            }
            LocationCard(
                locating = ui.locating,
                resolving = ui.resolving,
                hasLocation = ui.hasLocation,
                place = ui.locationText,
                summary = ui.resolved?.summary,
                acName = ui.resolved?.takeIf { it.hasAC }?.acName,
                wardLine = ui.resolved?.wardLine,
                localBody = ui.resolved?.localBodyName?.takeIf { it.isNotBlank() }?.let { name ->
                    val kind = localBodyKindLabel(ui.resolved?.localBodyKind)
                    if (kind != null) "$name ($kind)" else name
                },
                error = ui.locationError,
                onUseLocation = ::requestLocation,
            )

            // 5b. Visibility toggle (hidden when sensitive)
            if (!ui.isSensitive && !isAnonymous) {
                VisibilityToggle(isPublic = ui.isPublic, onChange = vm::setPublic)
            }

            // 6. Similar issues (only when NOT sensitive and non-empty)
            if (!ui.isSensitive && ui.similar.isNotEmpty()) {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    SectionLabel(stringResource(R.string.report_duplicates_title))
                    Text(
                        stringResource(R.string.report_duplicates_desc),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    ui.similar.take(3).forEach { issue ->
                        IssueCard(issue = issue, onClick = {}, showVerification = false)
                    }
                }
            }

            // 7. Submit
            Button(
                onClick = { vm.submit(isAnonymous) },
                enabled = ui.canSubmit(isAnonymous),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(54.dp),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Brand.Primary,
                    contentColor = androidx.compose.ui.graphics.Color.White,
                    disabledContainerColor = Brand.Primary.copy(alpha = 0.35f),
                    disabledContentColor = androidx.compose.ui.graphics.Color.White.copy(alpha = 0.8f),
                ),
            ) {
                if (ui.submitting) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(20.dp),
                        strokeWidth = 2.dp,
                        color = androidx.compose.ui.graphics.Color.White,
                    )
                    Spacer(Modifier.width(10.dp))
                    Text(stringResource(R.string.report_submitting), fontWeight = FontWeight.SemiBold)
                } else {
                    Text(
                        stringResource(if (isAnonymous) R.string.report_submit_anonymous else R.string.report_submit),
                        fontSize = 16.sp,
                        fontWeight = FontWeight.SemiBold,
                    )
                }
            }
        }
    }
}

@Composable
private fun SectionLabel(text: String, required: Boolean = false) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Text(
            text,
            style = MaterialTheme.typography.titleSmall,
            fontWeight = FontWeight.SemiBold,
        )
        if (required) {
            Spacer(Modifier.width(4.dp))
            Text("*", color = Brand.Primary, fontWeight = FontWeight.Bold)
        }
    }
}

@Composable
private fun PhotoBlock(
    photoUri: Uri?,
    onTakePhoto: () -> Unit,
    onChooseGallery: () -> Unit,
    onRemove: () -> Unit,
) {
    if (photoUri != null) {
        Box(
            Modifier
                .fillMaxWidth()
                .aspectRatio(4f / 3f)
                .clip(RoundedCornerShape(16.dp))
                .background(MaterialTheme.colorScheme.surfaceVariant),
        ) {
            AsyncImage(
                model = photoUri,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxWidth().aspectRatio(4f / 3f),
            )
            Box(
                Modifier
                    .align(Alignment.TopEnd)
                    .padding(8.dp)
                    .clip(RoundedCornerShape(20.dp))
                    .background(androidx.compose.ui.graphics.Color.Black.copy(alpha = 0.55f)),
            ) {
                TextButton(onClick = onRemove) {
                    Icon(
                        Icons.Filled.Close,
                        contentDescription = stringResource(R.string.report_remove_photo),
                        tint = androidx.compose.ui.graphics.Color.White,
                        modifier = Modifier.size(18.dp),
                    )
                    Spacer(Modifier.width(4.dp))
                    Text(stringResource(R.string.report_retake), color = androidx.compose.ui.graphics.Color.White)
                }
            }
        }
    } else {
        Column(
            Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(16.dp))
                .border(1.dp, Brand.Border, RoundedCornerShape(16.dp))
                .background(MaterialTheme.colorScheme.surface)
                .padding(20.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Icon(
                Icons.Filled.AddAPhoto,
                contentDescription = null,
                tint = Brand.Primary,
                modifier = Modifier.size(36.dp),
            )
            Text(
                stringResource(R.string.report_photo_required),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Button(
                    onClick = onTakePhoto,
                    colors = ButtonDefaults.buttonColors(
                        containerColor = Brand.Primary,
                        contentColor = androidx.compose.ui.graphics.Color.White,
                    ),
                    shape = RoundedCornerShape(12.dp),
                ) {
                    Icon(Icons.Filled.PhotoCamera, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(stringResource(R.string.report_take_photo))
                }
                OutlinedButton(onClick = onChooseGallery, shape = RoundedCornerShape(12.dp)) {
                    Icon(Icons.Filled.PhotoLibrary, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(stringResource(R.string.report_gallery))
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun CategoryChips(
    categories: List<IssueCategory>,
    selected: String?,
    onSelect: (String) -> Unit,
) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        categories.forEach { cat ->
            val slug = cat.resolvedSlug
            FilterChip(
                selected = slug == selected,
                onClick = { onSelect(slug) },
                label = {
                    Text(
                        buildString {
                            // Backend icons are lucide names ("droplets"); only show
                            // them when they're actual emoji (e.g. the fallback set).
                            cat.icon
                                ?.takeIf { it.isNotBlank() && it.first().code > 0x2190 }
                                ?.let { append("$it ") }
                            append(cat.resolvedName)
                        },
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                },
                colors = FilterChipDefaults.filterChipColors(
                    selectedContainerColor = Brand.Primary,
                    selectedLabelColor = androidx.compose.ui.graphics.Color.White,
                ),
            )
        }
    }
}

/** Picks the field's Tamil label when the app is in Tamil and one was supplied, else English. */
private fun pickLabel(field: CategoryField): String =
    field.labelLocal?.takeIf { it.isNotBlank() && LocaleManager.isTamil() } ?: field.label

/**
 * Renders one category-declared input (see [CategoryField]) and binds it to the
 * report's `attributes` map. Values are kept as strings; numeric/date/tel fields
 * just narrow the keyboard, the server re-validates by [CategoryField.type].
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun CategoryFieldInput(
    field: CategoryField,
    value: String,
    onValueChange: (String) -> Unit,
) {
    val label = pickLabel(field)
    when (field.type) {
        "checkbox" -> {
            Row(
                Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(12.dp))
                    .background(MaterialTheme.colorScheme.surface)
                    .border(1.dp, Brand.Border, RoundedCornerShape(12.dp))
                    .clickable { onValueChange(if (value == "true") "false" else "true") }
                    .padding(14.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Column(Modifier.weight(1f)) {
                    Text(label, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                    field.help?.takeIf { it.isNotBlank() }?.let {
                        Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
                Spacer(Modifier.width(12.dp))
                Switch(
                    checked = value == "true",
                    onCheckedChange = { onValueChange(if (it) "true" else "false") },
                    colors = SwitchDefaults.colors(
                        checkedThumbColor = androidx.compose.ui.graphics.Color.White,
                        checkedTrackColor = Brand.Primary,
                    ),
                )
            }
        }
        "select" -> {
            var expanded by remember(field.key) { mutableStateOf(false) }
            SectionLabel(label, required = field.required)
            Box {
                OutlinedTextField(
                    value = value,
                    onValueChange = {},
                    readOnly = true,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { expanded = true },
                    enabled = false,
                    placeholder = field.placeholder?.let { { Text(it) } },
                    trailingIcon = { Icon(Icons.Filled.ArrowDropDown, contentDescription = null) },
                    shape = RoundedCornerShape(12.dp),
                    colors = androidx.compose.material3.OutlinedTextFieldDefaults.colors(
                        disabledTextColor = MaterialTheme.colorScheme.onSurface,
                        disabledBorderColor = Brand.Border,
                        disabledPlaceholderColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        disabledTrailingIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                    ),
                )
                // Transparent clickable overlay so the disabled field itself opens the menu.
                Box(
                    Modifier
                        .matchParentSize()
                        .clickable { expanded = true },
                )
                DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
                    field.options.orEmpty().forEach { option ->
                        DropdownMenuItem(
                            text = { Text(option) },
                            onClick = {
                                onValueChange(option)
                                expanded = false
                            },
                        )
                    }
                }
            }
            field.help?.takeIf { it.isNotBlank() }?.let {
                Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        else -> {
            SectionLabel(label, required = field.required)
            val keyboardType = when (field.type) {
                "number" -> KeyboardType.Number
                "tel" -> KeyboardType.Phone
                "date" -> KeyboardType.Number
                else -> KeyboardType.Text
            }
            OutlinedTextField(
                value = value,
                onValueChange = onValueChange,
                modifier = Modifier.fillMaxWidth().let {
                    if (field.type == "textarea") it.height(100.dp) else it
                },
                placeholder = field.placeholder?.let { { Text(it) } },
                singleLine = field.type != "textarea",
                keyboardOptions = androidx.compose.foundation.text.KeyboardOptions(keyboardType = keyboardType),
                shape = RoundedCornerShape(12.dp),
            )
            field.help?.takeIf { it.isNotBlank() }?.let {
                Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

@Composable
private fun SensitiveBanner() {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(Brand.PrimarySoft)
            .border(1.dp, Brand.Primary.copy(alpha = 0.4f), RoundedCornerShape(12.dp))
            .padding(14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Icons.Filled.Warning, contentDescription = null, tint = Brand.Primary)
        Spacer(Modifier.width(10.dp))
        Text(
            stringResource(R.string.report_sensitive_banner),
            style = MaterialTheme.typography.bodyMedium,
            color = Brand.PrimaryDeep,
            fontWeight = FontWeight.Medium,
        )
    }
}

@Composable
private fun LocationCard(
    locating: Boolean,
    resolving: Boolean,
    hasLocation: Boolean,
    place: String?,
    summary: String?,
    acName: String?,
    wardLine: String?,
    localBody: String?,
    error: String?,
    onUseLocation: () -> Unit,
) {
    val busy = locating || resolving
    Column(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .border(1.dp, Brand.Border, RoundedCornerShape(14.dp))
            .background(MaterialTheme.colorScheme.surface)
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        when {
            busy -> Row(verticalAlignment = Alignment.CenterVertically) {
                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp, color = Brand.Primary)
                Spacer(Modifier.width(10.dp))
                Text(
                    if (resolving) stringResource(R.string.report_resolving) else stringResource(R.string.report_locating),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            hasLocation -> Row(verticalAlignment = Alignment.Top) {
                Icon(Icons.Filled.LocationOn, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(8.dp))
                Column(Modifier.weight(1f)) {
                    place?.let {
                        Text(it, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
                    }
                    Text(
                        summary ?: stringResource(R.string.report_location_captured),
                        style = if (place != null) MaterialTheme.typography.bodySmall else MaterialTheme.typography.bodyMedium,
                        fontWeight = if (place != null) FontWeight.Normal else FontWeight.SemiBold,
                    )
                    acName?.let {
                        Text(
                            stringResource(R.string.report_location_ac, it),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    // F-3: the resolved urban jurisdiction (ULB + ward), as on the web form.
                    localBody?.let {
                        Text(
                            stringResource(R.string.report_location_local_body, it),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    wardLine?.let {
                        Text(
                            stringResource(R.string.report_location_ward, it),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
                TextButton(onClick = onUseLocation) { Text(stringResource(R.string.action_update), color = Brand.Primary) }
            }
            else -> Text(
                stringResource(R.string.report_location_needed),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }

        if (error != null) {
            Text(error, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error)
        }

        if (!hasLocation && !busy) {
            Button(
                onClick = onUseLocation,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(12.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Brand.Primary,
                    contentColor = androidx.compose.ui.graphics.Color.White,
                ),
            ) {
                Icon(Icons.Filled.MyLocation, contentDescription = null, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(8.dp))
                Text(if (error != null) stringResource(R.string.action_retry) else stringResource(R.string.report_use_location))
            }
        }
    }
}

@Composable
private fun PrefillNote(text: String) {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(MaterialTheme.colorScheme.surfaceVariant)
            .padding(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Icons.Filled.Lock, contentDescription = null, tint = Brand.Primary, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(8.dp))
        Text(text, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurface)
    }
}

@Composable
private fun VisibilityToggle(isPublic: Boolean, onChange: (Boolean) -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .border(1.dp, Brand.Border, RoundedCornerShape(14.dp))
            .background(MaterialTheme.colorScheme.surface)
            .clickable { onChange(!isPublic) }
            .padding(14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                if (isPublic) stringResource(R.string.report_visibility_public)
                else stringResource(R.string.report_visibility_anonymous),
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.SemiBold,
            )
            Text(
                if (isPublic) stringResource(R.string.report_visibility_public_desc)
                else stringResource(R.string.report_visibility_anonymous_desc),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Spacer(Modifier.width(12.dp))
        Switch(
            checked = isPublic,
            onCheckedChange = onChange,
            colors = SwitchDefaults.colors(
                checkedThumbColor = androidx.compose.ui.graphics.Color.White,
                checkedTrackColor = Brand.Primary,
            ),
        )
    }
}

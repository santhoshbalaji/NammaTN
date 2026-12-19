import java.util.Properties
import java.security.MessageDigest
import java.util.jar.JarFile
import org.gradle.api.DefaultTask
import org.gradle.api.file.RegularFileProperty
import org.gradle.api.provider.ListProperty
import org.gradle.api.tasks.Input
import org.gradle.api.tasks.InputFile
import org.gradle.api.tasks.PathSensitive
import org.gradle.api.tasks.PathSensitivity
import org.gradle.api.tasks.TaskAction

abstract class VerifyStoreReleaseTask : DefaultTask() {
    @get:Input
    abstract val missingInputs: ListProperty<String>

    @get:InputFile
    @get:PathSensitive(PathSensitivity.NONE)
    abstract val bundleFile: RegularFileProperty

    @TaskAction
    fun verify() {
        val missing = missingInputs.get()
        if (missing.isNotEmpty()) {
            throw GradleException(
                "Play Store release is not ready. Missing/invalid: ${missing.joinToString()}",
            )
        }

        val bundle = bundleFile.get().asFile
        val unsignedEntries = mutableListOf<String>()
        var signingCertificate: java.security.cert.Certificate? = null
        try {
            JarFile(bundle, true).use { jar ->
                val entries = jar.entries()
                val buffer = ByteArray(8 * 1024)
                while (entries.hasMoreElements()) {
                    val entry = entries.nextElement()
                    if (entry.isDirectory || entry.name.startsWith("META-INF/")) continue

                    // Reading the complete entry triggers JarVerifier; certificates
                    // are populated only after the signed bytes have been consumed.
                    jar.getInputStream(entry).use { stream ->
                        while (stream.read(buffer) != -1) Unit
                    }
                    val certificates = entry.certificates
                    if (certificates.isNullOrEmpty()) {
                        if (unsignedEntries.size < 5) unsignedEntries += entry.name
                    } else if (signingCertificate == null) {
                        signingCertificate = certificates.first()
                    }
                }
            }
        } catch (e: SecurityException) {
            throw GradleException("Release AAB signature verification failed: ${e.message}", e)
        }
        if (unsignedEntries.isNotEmpty() || signingCertificate == null) {
            throw GradleException(
                "Play Store release AAB is unsigned or partially unsigned. " +
                    "Unsigned entries: ${unsignedEntries.joinToString()}",
            )
        }

        fun fingerprint(algorithm: String): String = MessageDigest.getInstance(algorithm)
            .digest(signingCertificate!!.encoded)
            .joinToString(":") { "%02X".format(it) }
        logger.lifecycle(
            "Play Store release verified: signed AAB, production API, Maps, Google Sign-In and FCM configured. " +
                "Upload certificate SHA-1=${fingerprint("SHA-1")}; SHA-256=${fingerprint("SHA-256")}",
        )
    }
}

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

// FCM activation is turnkey: drop a google-services.json into this directory
// (android-native/app/) and the google-services plugin applies itself on the next
// build, wiring the default FirebaseApp. Without the file the plugin stays off, the
// build succeeds, and the push layer is inert — the same "no creds → no-op" stance
// as the backend. No other gradle change is needed.
if (file("google-services.json").exists()) {
    apply(plugin = "com.google.gms.google-services")
}

// Resolve a few build inputs from gradle.properties (with sensible defaults).
val mapsApiKey: String = (project.findProperty("MAPS_API_KEY") as? String).orEmpty()
val apiBaseUrl: String = (project.findProperty("API_BASE_URL") as? String)
    ?: "https://nammatn.in/api/v1"
// Android OAuth uses the *web* client ID as the server-client-id for an ID token.
val googleWebClientId: String = (project.findProperty("GOOGLE_WEB_CLIENT_ID") as? String).orEmpty()
// Store version — overridable so CI can bump it without editing this file:
//   ./gradlew :app:bundleRelease -PversionCode=42 -PversionName=1.2.0
// versionCode must be a positive integer that increases with every Play upload.
val appVersionCode: Int = (project.findProperty("versionCode") as? String)?.trim()?.let { raw ->
    raw.toIntOrNull()?.takeIf { it > 0 }
        ?: throw GradleException("-PversionCode must be a positive integer (got \"$raw\")")
} ?: 1
val appVersionName: String = (project.findProperty("versionName") as? String)?.trim()
    ?.takeIf { it.isNotEmpty() } ?: "1.0.0"

// Release signing — loaded from a gitignored keystore.properties (never committed).
val keystorePropsFile = rootProject.file("keystore.properties")
val keystoreProps = Properties().apply {
    if (keystorePropsFile.exists()) keystorePropsFile.inputStream().use { load(it) }
}
val releaseStoreFilePath = keystoreProps.getProperty("storeFile").orEmpty()
val releaseKeyAlias = keystoreProps.getProperty("keyAlias").orEmpty()
val releaseStorePassword = providers.environmentVariable("NAMMATN_UPLOAD_STORE_PASSWORD").orNull
    ?: keystoreProps.getProperty("storePassword").orEmpty()
val releaseKeyPassword = providers.environmentVariable("NAMMATN_UPLOAD_KEY_PASSWORD").orNull
    ?: keystoreProps.getProperty("keyPassword").orEmpty()
val releaseSigningConfigured = listOf(
    releaseStoreFilePath,
    releaseKeyAlias,
    releaseStorePassword,
    releaseKeyPassword,
).all { it.isNotBlank() }

android {
    namespace = "app.nammatn"
    compileSdk = 36

    signingConfigs {
        if (releaseSigningConfigured) {
            create("release") {
                storeFile = rootProject.file(releaseStoreFilePath)
                storePassword = releaseStorePassword
                keyAlias = releaseKeyAlias
                keyPassword = releaseKeyPassword
            }
        }
    }

    defaultConfig {
        applicationId = "in.nammatn.app"
        minSdk = 26
        targetSdk = 36
        versionCode = appVersionCode
        versionName = appVersionName

        vectorDrawables { useSupportLibrary = true }

        manifestPlaceholders["MAPS_API_KEY"] = mapsApiKey
        buildConfigField("String", "GOOGLE_WEB_CLIENT_ID", "\"$googleWebClientId\"")
    }

    buildTypes {
        debug {
            // Talk to the local backend from the emulator (10.0.2.2 == host loopback).
            buildConfigField("String", "API_BASE_URL", "\"http://10.0.2.2:8080/api/v1\"")
            isDebuggable = true
        }
        // Shareable test APK: debug-signed (SHA-1 matches the registered OAuth/Maps
        // client, so Google sign-in + maps work), no minify, points at production.
        // Build with: ./gradlew :app:assemblePreview
        create("preview") {
            signingConfig = signingConfigs.getByName("debug")
            isDebuggable = false
            isMinifyEnabled = false
            isShrinkResources = false
            buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
            matchingFallbacks += listOf("release", "debug")
        }
        release {
            buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
            // Use the release keystore when configured; otherwise the build still
            // assembles unsigned (so CI without secrets doesn't break).
            if (releaseSigningConfigured) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlin {
        compilerOptions {
            jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
        }
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
    // Per-app language preference (English ⇄ தமிழ்): the AGP generates the
    // locale_config.xml from the values-* resource dirs so AppCompatDelegate's
    // applied locale survives process restarts and shows in system settings.
    androidResources {
        generateLocaleConfig = true
    }
    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.splashscreen)

    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.ui)
    implementation(libs.androidx.ui.graphics)
    implementation(libs.androidx.ui.tooling.preview)
    implementation(libs.androidx.material3)
    implementation(libs.androidx.material.icons.extended)
    implementation(libs.androidx.navigation.compose)

    implementation(libs.kotlinx.serialization.json)
    implementation(libs.okhttp)
    implementation(libs.okhttp.logging)
    implementation(libs.coil.compose)
    implementation(libs.coil.network.okhttp)

    implementation(libs.androidx.datastore.preferences)
    implementation(libs.androidx.security.crypto)
    implementation(libs.androidx.appcompat)

    // Offline outbox: persist + replay report submissions on a CONNECTED constraint.
    implementation(libs.androidx.work.runtime.ktx)

    // Home-screen Glance widget ("My reports" + near-me counts), refreshed by a
    // periodic WorkManager job; reads a small DataStore the app keeps in sync.
    implementation(libs.androidx.glance.appwidget)
    implementation(libs.androidx.glance.material3)

    // FCM push. The `com.google.gms.google-services` plugin is intentionally NOT
    // applied — it requires a google-services.json we don't ship, and would fail
    // the build. Without that file there is no default FirebaseApp, so every
    // Firebase call is guarded (try/catch) and the push layer stays inert, exactly
    // as the backend push is inert without service-account creds.
    implementation(platform(libs.firebase.bom))
    implementation(libs.firebase.messaging)

    implementation(libs.androidx.credentials)
    implementation(libs.androidx.credentials.play.services)
    implementation(libs.googleid)

    implementation(libs.play.services.location)
    implementation(libs.play.services.maps)
    implementation(libs.maps.compose)
    implementation(libs.maps.compose.utils)
    implementation(libs.accompanist.permissions)

    debugImplementation(libs.androidx.ui.tooling)

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.androidx.work.testing)
}

// Resolve the validation result during configuration so the task remains compatible
// with Gradle's configuration cache (doLast must not capture Project/script objects).
val storeReleaseMissingInputs = buildList {
    if (!keystorePropsFile.exists()) add("keystore.properties")
    if (releaseStoreFilePath.isBlank()) add("keystore.properties:storeFile")
    if (releaseKeyAlias.isBlank()) add("keystore.properties:keyAlias")
    if (releaseStorePassword.isBlank()) add("NAMMATN_UPLOAD_STORE_PASSWORD or keystore.properties:storePassword")
    if (releaseKeyPassword.isBlank()) add("NAMMATN_UPLOAD_KEY_PASSWORD or keystore.properties:keyPassword")
    releaseStoreFilePath.takeIf { it.isNotBlank() }?.let { path ->
        if (!rootProject.file(path).exists()) add("release keystore at $path")
    }
    if (!file("google-services.json").exists()) add("app/google-services.json")
    if (mapsApiKey.isBlank()) add("MAPS_API_KEY Gradle property")
    if (googleWebClientId.isBlank()) add("GOOGLE_WEB_CLIENT_ID Gradle property")
    if (apiBaseUrl != "https://nammatn.in/api/v1") add("production API_BASE_URL")
}

/** Fail closed before a Play upload instead of quietly producing an unsigned AAB
 * or a build with account/push/maps integrations disabled. CI may keep using
 * bundleRelease; release operators should use this gate. */
tasks.register<VerifyStoreReleaseTask>("verifyStoreRelease") {
    dependsOn("bundleRelease")
    missingInputs.set(storeReleaseMissingInputs)
    bundleFile.set(layout.buildDirectory.file("outputs/bundle/release/app-release.aab"))
}

plugins {
    alias(libs.plugins.android.application) apply false
    alias(libs.plugins.kotlin.android) apply false
    alias(libs.plugins.kotlin.compose) apply false
    alias(libs.plugins.kotlin.serialization) apply false
    // On the classpath but not applied here; :app applies it conditionally when
    // google-services.json is present (FCM). Harmless to declare without the file.
    alias(libs.plugins.google.services) apply false
}

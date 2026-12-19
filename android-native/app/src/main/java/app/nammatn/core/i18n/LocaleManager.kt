package app.nammatn.core.i18n

import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat

/**
 * App language toggle (English ⇄ தமிழ்) backed by AppCompat's per-app locales.
 *
 * [AppCompatDelegate.setApplicationLocales] persists the choice across restarts on
 * its own (Android 13+ stores it in system settings; below that AppCompat persists
 * it via its own storage), and recreates activities so every `stringResource`
 * re-resolves against the new locale — no manual Configuration juggling needed.
 */
object LocaleManager {

    const val ENGLISH = "en"
    const val TAMIL = "ta"

    /** The currently applied app language tag ("en" or "ta"); defaults to English. */
    fun currentTag(): String {
        val locales = AppCompatDelegate.getApplicationLocales()
        val tag = if (locales.isEmpty) ENGLISH else locales[0]?.language ?: ENGLISH
        return if (tag == TAMIL) TAMIL else ENGLISH
    }

    fun isTamil(): Boolean = currentTag() == TAMIL

    /** Applies (and persists) the given language tag. */
    fun setLanguage(tag: String) {
        AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags(tag))
    }

    /** Flips between English and Tamil. */
    fun toggle() {
        setLanguage(if (isTamil()) ENGLISH else TAMIL)
    }
}

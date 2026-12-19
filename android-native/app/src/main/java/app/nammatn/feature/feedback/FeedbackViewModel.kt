package app.nammatn.feature.feedback

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.core.i18n.LocaleManager
import app.nammatn.data.generated.ProductFeedbackCreateRequest
import app.nammatn.data.generated.ProductFeedbackReceipt
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.util.UUID

/** The five product-feedback categories (backend `validFeedbackCategory`). */
enum class FeedbackCategory(val wire: String) {
    Bug("bug"),
    Suggestion("suggestion"),
    ContentCorrection("content_correction"),
    Accessibility("accessibility"),
    Other("other"),
}

/** Client-side validation, mirroring the web form and the backend limits. */
enum class FeedbackProblem { NoRating, TooShort, TooLong }

const val FEEDBACK_MIN_CHARS = 5
const val FEEDBACK_MAX_CHARS = 4000

/** Returns the first problem with the input, or null when it can be sent. Counts code points like the backend. */
fun validateFeedback(rating: Int, message: String): FeedbackProblem? {
    val trimmed = message.trim()
    val length = trimmed.codePointCount(0, trimmed.length)
    return when {
        rating !in 1..5 -> FeedbackProblem.NoRating
        length < FEEDBACK_MIN_CHARS -> FeedbackProblem.TooShort
        length > FEEDBACK_MAX_CHARS -> FeedbackProblem.TooLong
        else -> null
    }
}

data class FeedbackUiState(
    val category: FeedbackCategory = FeedbackCategory.Suggestion,
    val rating: Int = 0,
    val message: String = "",
    val allowContact: Boolean = false,
    val submitting: Boolean = false,
    val problem: FeedbackProblem? = null,
    /** True when the server rejected / the network failed (shown as a generic error). */
    val failed: Boolean = false,
    val receipt: ProductFeedbackReceipt? = null,
)

/**
 * Private product feedback to the NammaTN team (web `/feedback`, PR #167). Not a
 * civic report; never routed to any government office.
 */
class FeedbackViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(FeedbackUiState())
    val ui: StateFlow<FeedbackUiState> = _ui.asStateFlow()

    /** Stable per attempt so a retried submit collapses server-side; renewed by [startAnother]. */
    private var idempotencyKey = UUID.randomUUID().toString()

    fun setCategory(value: FeedbackCategory) { _ui.value = _ui.value.copy(category = value) }
    fun setRating(value: Int) { _ui.value = _ui.value.copy(rating = value.coerceIn(0, 5), problem = null) }
    fun setMessage(value: String) {
        _ui.value = _ui.value.copy(message = value.take(FEEDBACK_MAX_CHARS + 100), problem = null, failed = false)
    }
    fun setAllowContact(value: Boolean) { _ui.value = _ui.value.copy(allowContact = value) }

    fun submit(signedIn: Boolean) {
        val s = _ui.value
        if (s.submitting) return
        validateFeedback(s.rating, s.message)?.let {
            _ui.value = s.copy(problem = it)
            return
        }
        _ui.value = s.copy(submitting = true, problem = null, failed = false)
        viewModelScope.launch {
            runCatching {
                container.feedbackService.submit(
                    ProductFeedbackCreateRequest(
                        category = s.category.wire,
                        rating = s.rating,
                        message = s.message.trim(),
                        pagePath = SOURCE_PATH,
                        locale = LocaleManager.currentTag(),
                        allowContact = signedIn && s.allowContact,
                        idempotencyKey = idempotencyKey,
                    ),
                )
            }
                .onSuccess { receipt -> _ui.value = _ui.value.copy(submitting = false, receipt = receipt) }
                .onFailure { _ui.value = _ui.value.copy(submitting = false, failed = true) }
        }
    }

    fun startAnother() {
        idempotencyKey = UUID.randomUUID().toString()
        _ui.value = FeedbackUiState()
    }

    private companion object {
        /** Where the feedback was sent from; the backend keeps only the path. */
        const val SOURCE_PATH = "/app/android/profile"
    }
}

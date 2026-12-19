package app.nammatn.feature.feedback

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class FeedbackValidationTest {

    @Test
    fun ratingIsRequired() {
        assertEquals(FeedbackProblem.NoRating, validateFeedback(0, "The map is slow"))
    }

    @Test
    fun messageLengthIsCountedAfterTrimming() {
        assertEquals(FeedbackProblem.TooShort, validateFeedback(4, "  ok  "))
        assertNull(validateFeedback(4, "Works well"))
        assertEquals(FeedbackProblem.TooLong, validateFeedback(4, "a".repeat(FEEDBACK_MAX_CHARS + 1)))
        assertNull(validateFeedback(5, "a".repeat(FEEDBACK_MAX_CHARS)))
    }

    @Test
    fun tamilCountsCodePoints() {
        // Five Tamil code points satisfy the minimum like the backend's rune count.
        assertNull(validateFeedback(3, "நன்றி"))
    }

    @Test
    fun categoriesMatchTheBackendEnum() {
        assertEquals(
            listOf("bug", "suggestion", "content_correction", "accessibility", "other"),
            FeedbackCategory.entries.map { it.wire },
        )
    }
}

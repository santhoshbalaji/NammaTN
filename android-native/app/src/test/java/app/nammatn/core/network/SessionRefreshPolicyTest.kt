package app.nammatn.core.network

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SessionRefreshPolicyTest {

    @Test
    fun guest401DoesNotAttemptRefresh() {
        assertFalse(
            shouldAttemptSessionRefresh(
                statusCode = 401,
                isAuthPath = false,
                hasBearerToken = false,
            ),
        )
    }

    @Test
    fun authenticated401AttemptsRefresh() {
        assertTrue(
            shouldAttemptSessionRefresh(
                statusCode = 401,
                isAuthPath = false,
                hasBearerToken = true,
            ),
        )
    }

    @Test
    fun authEndpointAndNon401ResponsesNeverAttemptRefresh() {
        assertFalse(shouldAttemptSessionRefresh(401, isAuthPath = true, hasBearerToken = true))
        assertFalse(shouldAttemptSessionRefresh(403, isAuthPath = false, hasBearerToken = true))
    }
}

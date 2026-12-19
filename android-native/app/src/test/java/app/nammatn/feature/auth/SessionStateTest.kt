package app.nammatn.feature.auth

import org.junit.Assert.assertSame
import org.junit.Test

class SessionStateTest {

    @Test
    fun guestIsNotLoggedOutBySessionExpiryCallback() {
        assertSame(SessionState.Guest, SessionState.Guest.afterSessionExpiry())
    }

    @Test
    fun nonGuestSessionReturnsToAuthentication() {
        assertSame(SessionState.Unauthed, SessionState.Loading.afterSessionExpiry())
        assertSame(SessionState.Unauthed, SessionState.Unauthed.afterSessionExpiry())
    }
}

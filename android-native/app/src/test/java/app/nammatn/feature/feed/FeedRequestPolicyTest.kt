package app.nammatn.feature.feed

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FeedRequestPolicyTest {

    @Test
    fun guestLoadsOnlyPublicFeedSurfaces() {
        val policy = FeedRequestPolicy.forSession(hasAccessToken = false)
        assertFalse(policy.loadViewerDistrict)
        assertFalse(policy.loadNearPulse)
    }

    @Test
    fun signedInFeedLoadsAccountContext() {
        val policy = FeedRequestPolicy.forSession(hasAccessToken = true)
        assertTrue(policy.loadViewerDistrict)
        assertTrue(policy.loadNearPulse)
    }
}

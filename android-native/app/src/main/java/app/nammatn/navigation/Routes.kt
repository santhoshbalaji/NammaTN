package app.nammatn.navigation

object Routes {
    const val FEED = "feed"
    const val NOTIFICATIONS = "notifications"
    const val ACTIVITY = "activity"
    const val PROFILE = "profile"
    const val REPORT = "report"
    const val MAP = "map"
    const val BLOCKED_ACCOUNTS = "blocked-accounts"
    const val FEEDBACK = "feedback"
    /** Issue detail; optional `section` anchor (e.g. "x") and `created` (just reported). */
    const val ISSUE_DETAIL = "issue/{id}?section={section}&created={created}"

    fun issueDetail(id: Int, section: String? = null, created: Boolean = false): String = buildString {
        append("issue/").append(id)
        val params = buildList {
            if (!section.isNullOrBlank()) add("section=$section")
            if (created) add("created=true")
        }
        if (params.isNotEmpty()) append('?').append(params.joinToString("&"))
    }

    val topLevel = setOf(FEED, NOTIFICATIONS, ACTIVITY, PROFILE)
}

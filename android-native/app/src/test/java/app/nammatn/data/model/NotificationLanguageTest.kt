package app.nammatn.data.model

import org.junit.Assert.assertEquals
import org.junit.Test

class NotificationLanguageTest {

    private val both = NotificationItem(id = 1, title = "Report verified", body = "3 neighbours confirmed it", titleTa = "புகார் சரிபார்க்கப்பட்டது", bodyTa = "3 பேர் உறுதிப்படுத்தினர்")

    @Test
    fun tamilUiUsesTamilCopy() {
        assertEquals("புகார் சரிபார்க்கப்பட்டது", both.localizedTitle(tamil = true))
        assertEquals("3 பேர் உறுதிப்படுத்தினர்", both.localizedBody(tamil = true))
    }

    @Test
    fun englishUiUsesEnglishCopy() {
        assertEquals("Report verified", both.localizedTitle(tamil = false))
        assertEquals("3 neighbours confirmed it", both.localizedBody(tamil = false))
    }

    @Test
    fun missingOrBlankTamilFallsBackToEnglish() {
        val en = NotificationItem(id = 2, title = "T", body = "B", titleTa = " ", bodyTa = null)
        assertEquals("T", en.localizedTitle(tamil = true))
        assertEquals("B", en.localizedBody(tamil = true))
    }
}

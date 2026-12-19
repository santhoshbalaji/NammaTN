import XCTest
@testable import NammaTN

// Pure presentation logic added for release readiness: place-label dedupe (F-7),
// the verification meter (F-7), public-classification rows (P0-1 / F-1), the
// accountability links (F-8), notification language (Tamil copy) and the
// product-feedback form validation (F-6).
final class IssuePresentationTests: XCTestCase {
    private var savedLanguage: String?

    override func setUp() {
        super.setUp()
        savedLanguage = UserDefaults.standard.string(forKey: LanguagePreference.storageKey)
        UserDefaults.standard.set("en", forKey: LanguagePreference.storageKey)
    }

    override func tearDown() {
        if let savedLanguage {
            UserDefaults.standard.set(savedLanguage, forKey: LanguagePreference.storageKey)
        } else {
            UserDefaults.standard.removeObject(forKey: LanguagePreference.storageKey)
        }
        super.tearDown()
    }

    private func decode<T: Decodable>(_ type: T.Type, _ json: String) throws -> T {
        try JSONDecoder().decode(T.self, from: Data(json.utf8))
    }

    // MARK: - Place label

    func testPlaceLabelDropsCaseInsensitiveDuplicates() {
        XCTAssertEqual(PlaceLabel.compose([nil, "Chengalpattu", "Chengalpattu"]), "Chengalpattu")
        XCTAssertEqual(PlaceLabel.compose(["", "chengalpattu ", "CHENGALPATTU", "Tambaram"]), "chengalpattu, Tambaram")
        XCTAssertEqual(PlaceLabel.compose(["Near bus stand", "Tambaram", "Chengalpattu"]), "Near bus stand, Tambaram")
    }

    func testPlaceLabelFallback() {
        XCTAssertEqual(PlaceLabel.compose([nil, "  ", ""]), "Tamil Nadu")
    }

    func testIssuePlaceLabelPrefersWardOverVillage() throws {
        let issue = try decode(Issue.self, """
        {"id":1,"title":"t","talukName":"Chengalpattu","districtName":"Chengalpattu",
         "wardName":"Ward 52","wardBodyName":"Madurai Corporation","villageName":"Ignored"}
        """)
        XCTAssertEqual(issue.placeLabel, "Ward 52, Madurai Corporation")

        let rural = try decode(Issue.self, """
        {"id":2,"title":"t","talukName":"Chengalpattu","districtName":"Chengalpattu"}
        """)
        XCTAssertEqual(rural.placeLabel, "Chengalpattu")
    }

    // MARK: - Verification meter

    func testMeterReportPhase() {
        let s = VerificationMeterState(displayStatus: .unverified, reportConfirms: 2, reportDisputes: 1,
                                       fixConfirms: 0, fixDisputes: 0)
        XCTAssertEqual(s.gate, "report")
        XCTAssertEqual(s.current, 2)
        XCTAssertEqual(s.total, 3)
        XCTAssertEqual(s.labelKey, "Needs verification")
        XCTAssertEqual(s.ctaKey, "Help verify")
        XCTAssertTrue(s.canHelpVerify)
    }

    func testMeterFixPhaseUsesFixGateAndCaps() {
        let s = VerificationMeterState(displayStatus: .fixPending, reportConfirms: 9, reportDisputes: 0,
                                       fixConfirms: 5, fixDisputes: 1)
        XCTAssertEqual(s.gate, "fix")
        XCTAssertEqual(s.confirms, 5)
        XCTAssertEqual(s.current, 3)
        XCTAssertEqual(s.ctaKey, "Confirm fix")
    }

    func testMeterSettledStatesOfferNoVote() {
        for status in [IssueDisplayStatus.verified, .disputed, .resolved, .fixDisputed] {
            let s = VerificationMeterState(displayStatus: status, reportConfirms: 3, reportDisputes: 0,
                                           fixConfirms: 3, fixDisputes: 0)
            XCTAssertTrue(s.settled, "\(status)")
            XCTAssertFalse(s.canHelpVerify, "\(status)")
        }
    }

    // MARK: - Public classification (P0-1 / F-1)

    func testClassificationRowsFullRouting() throws {
        let d = try decode(IssueDetail.self, """
        {"id":10,"title":"Leak","categoryName":"Water Supply","wardName":"Ward 52","wardZone":"Central Zone-III",
         "wardBodyName":"Madurai Corporation","slaDueAt":"2026-11-20T10:00:00Z",
         "routedTo":{"departmentSlug":"municipal-administration","departmentName":"Municipal Administration",
           "localBodyName":"Madurai","localBodyKind":"corporation",
           "deliveryAgencyName":"Tamil Nadu Water Supply and Drainage Board","deliveryAgencyAbbr":"TWAD",
           "deliveryAgencyHelpline":"1800 425 1234","responsibleName":"A. Kumar","responsibleLabel":"Assistant Engineer",
           "responsibleScope":"ward","officeName":"Collectorate","officePhone":""}}
        """)
        let rows = PublicClassification.rows(for: d)
        XCTAssertEqual(rows.map(\.kind), [.department, .localAuthority, .ward, .serviceAgency,
                                          .responsibleOfficial, .office, .slaDue])
        let byKind = Dictionary(uniqueKeysWithValues: rows.map { ($0.kind, $0) })
        XCTAssertEqual(byKind[.department]?.value, "Municipal Administration")
        XCTAssertEqual(byKind[.localAuthority]?.value, "Madurai")
        XCTAssertEqual(byKind[.localAuthority]?.secondary, "Corporation")
        XCTAssertEqual(byKind[.ward]?.value, "Ward 52")
        XCTAssertEqual(byKind[.ward]?.secondary, "Central Zone-III · Madurai Corporation")
        XCTAssertEqual(byKind[.serviceAgency]?.value, "TWAD")
        XCTAssertEqual(byKind[.serviceAgency]?.secondary, "Tamil Nadu Water Supply and Drainage Board")
        XCTAssertEqual(byKind[.serviceAgency]?.phone, "18004251234")
        XCTAssertEqual(byKind[.responsibleOfficial]?.value, "A. Kumar")
        XCTAssertEqual(byKind[.responsibleOfficial]?.secondary, "Assistant Engineer")
        XCTAssertNil(byKind[.office]?.phone)  // blank phone → no tap-to-call
        XCTAssertNotNil(byKind[.slaDue]?.date)
    }

    func testClassificationRowsMinimal() throws {
        let d = try decode(IssueDetail.self, """
        {"id":11,"title":"x","categoryName":"Street Lights",
         "routedTo":{"localBodyName":"Tambaram City Corporation","localBodyKind":"corporation",
                     "responsibleLabel":"Ward officer"}}
        """)
        let rows = PublicClassification.rows(for: d)
        XCTAssertEqual(rows.map(\.kind), [.department, .localAuthority, .responsibleOfficial])
        XCTAssertEqual(rows[0].value, "Street Lights")               // category fallback
        XCTAssertNil(rows[1].secondary)                              // name already says "Corporation"
        XCTAssertEqual(rows[2].value, "Ward officer")                // label stands in for a name
        XCTAssertNil(rows[2].secondary)
    }

    func testDisclosureCopyNeverSaysRouted() {
        XCTAssertTrue(PublicClassification.disclosureKey.contains("was not sent to or acknowledged by"))
        XCTAssertFalse(PublicClassification.disclosureKey.lowercased().contains("routed"))
        XCTAssertTrue(PlatformDisclosure.key.contains("not a government grievance portal"))
    }

    func testDialable() {
        XCTAssertEqual(PublicClassification.dialable("+91 44-2345 6789"), "+914423456789")
        XCTAssertNil(PublicClassification.dialable(" "))
        XCTAssertNil(PublicClassification.dialable(nil))
    }

    // MARK: - Accountability links (F-8)

    func testAccountabilityLinksJoinExactly() {
        let assemblies = [
            PublicAssemblyBrief(id: 37, acNumber: 37, slug: "kancheepuram", name: "Kancheepuram", nameLocal: nil),
            PublicAssemblyBrief(id: 12, acNumber: 12, slug: "perambur", name: "Perambur", nameLocal: nil),
        ]
        let ministers = [
            PublicMinisterBrief(id: 1, slug: "minister-a", name: "Minister A", position: "Minister for Health",
                                departments: [.init(slug: "Health")]),
            PublicMinisterBrief(id: 2, slug: "minister-b", name: "Minister B", departments: [.init(slug: "finance")]),
        ]
        let links = AccountabilityLinks.build(acId: 37, departmentSlug: "health", departmentName: "Health",
                                              assemblies: assemblies, ministers: ministers)
        XCTAssertEqual(links.map(\.url.absoluteString), [
            "https://nammatn.in/assemblies/kancheepuram",
            "https://nammatn.in/departments/health/dashboard",
            "https://nammatn.in/government/ministers/minister-a",
        ])
        XCTAssertEqual(links.first?.title, "AC 37 · Kancheepuram")
    }

    func testAccountabilityLinksOmitUnknown() {
        let links = AccountabilityLinks.build(acId: 999, departmentSlug: nil, departmentName: "x",
                                              assemblies: [], ministers: [])
        XCTAssertTrue(links.isEmpty)
        let deptOnly = AccountabilityLinks.build(acId: nil, departmentSlug: "energy", departmentName: "Energy",
                                                 assemblies: [], ministers: [])
        XCTAssertEqual(deptOnly.map(\.kind), [.department])
    }

    // MARK: - Notifications (Tamil copy)

    func testNotificationPicksTamilOnlyInTamilMode() throws {
        let n = try decode(NotificationItem.self, """
        {"id":1,"type":"x_escalation_due","title":"Escalate now","body":"Day 7","titleTa":"இப்போது","bodyTa":"நாள் 7","issueId":4}
        """)
        XCTAssertEqual(n.displayTitle, "Escalate now")
        UserDefaults.standard.set("ta", forKey: LanguagePreference.storageKey)
        XCTAssertEqual(n.displayTitle, "இப்போது")
        XCTAssertEqual(n.displayBody, "நாள் 7")
        XCTAssertEqual(n.markedRead().titleTa, "இப்போது")
        let plain = try decode(NotificationItem.self, #"{"id":2,"type":"confirm","title":"Confirmed","body":"b"}"#)
        XCTAssertEqual(plain.displayTitle, "Confirmed")   // falls back to English
    }

    // MARK: - Feedback (F-6)

    func testFeedbackValidation() {
        XCTAssertEqual(FeedbackForm.validationErrorKey(rating: 0, message: "Works well"), "Please choose a rating.")
        XCTAssertEqual(FeedbackForm.validationErrorKey(rating: 4, message: "  ok  "), "Please share at least a few words.")
        XCTAssertEqual(FeedbackForm.validationErrorKey(rating: 4, message: String(repeating: "a", count: 4001)),
                       "Please keep your feedback under 4,000 characters.")
        XCTAssertNil(FeedbackForm.validationErrorKey(rating: 5, message: "நன்றாக உள்ளது"))
        XCTAssertNil(FeedbackForm.validationErrorKey(rating: 1, message: "Crash!"))
    }

    func testFeedbackRequestShape() {
        let key = UUID()
        let anon = FeedbackForm.request(category: .bug, rating: 3, message: "  It broke  ", locale: "ta",
                                        signedIn: false, allowContact: true, idempotencyKey: key)
        XCTAssertEqual(anon.category, "bug")
        XCTAssertEqual(anon.message, "It broke")
        XCTAssertEqual(anon.locale, "ta")
        XCTAssertEqual(anon.allowContact, false)        // contact needs an account
        XCTAssertEqual(anon.idempotencyKey, key.uuidString.lowercased())
        XCTAssertEqual(anon.pagePath, "/profile")
        let signed = FeedbackForm.request(category: .content_correction, rating: 5, message: "Wrong MLA name",
                                          locale: "xx", signedIn: true, allowContact: true, idempotencyKey: key)
        XCTAssertEqual(signed.category, "content_correction")
        XCTAssertEqual(signed.locale, "en")
        XCTAssertEqual(signed.allowContact, true)
    }

    // MARK: - Resolved location (F-3)

    func testResolvedLocationLocalAuthorityLine() throws {
        let urban = try decode(ResolvedLocation.self, """
        {"districtName":"Madurai","assemblyConstituencyId":5,"wardId":1,"wardName":"Ward 52",
         "wardZone":"Central Zone-III","localBodyId":3,"localBodyName":"Madurai Corporation","localBodyKind":"corporation"}
        """)
        XCTAssertEqual(urban.localAuthorityLine, "Ward 52 · Central Zone-III · Madurai Corporation")
        let rural = try decode(ResolvedLocation.self, #"{"districtName":"Ariyalur","wardName":"","localBodyName":""}"#)
        XCTAssertNil(rural.localAuthorityLine)
    }
}

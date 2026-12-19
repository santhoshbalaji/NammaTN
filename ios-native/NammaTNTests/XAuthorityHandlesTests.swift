import XCTest
@testable import NammaTN

// Verified X handles next to each authority on the issue classification card
// (web PR #173: localBodyKey / xInstitutions / xRole / xLeaders).
final class XAuthorityHandlesTests: XCTestCase {

    private func r(_ role: String, _ label: String, _ handle: String?) -> API.XRecipient {
        API.XRecipient(role: role, label: label, handle: handle, sourceUrl: nil)
    }

    // MARK: - localBodyKey (ported exactly from the web)

    func testLocalBodyKeyStripsGenericWordsAndNonAlphanumerics() {
        XCTAssertEqual(XAuthorityHandles.localBodyKey("Greater Chennai Corporation"), "chennai")
        XCTAssertEqual(XAuthorityHandles.localBodyKey("Tambaram City Municipal Corporation"), "tambaram")
        XCTAssertEqual(XAuthorityHandles.localBodyKey("Town Panchayat of Kodaikanal"), "kodaikanal")
        XCTAssertEqual(XAuthorityHandles.localBodyKey("The Coimbatore City Council, Ward-12"), "coimbatoreward12")
        XCTAssertEqual(XAuthorityHandles.localBodyKey(""), "")
    }

    func testLocalBodyKeyOnlyStripsWholeWords() {
        // "Theni" starts with "the", "Ooty" ends in no generic word — whole words only.
        XCTAssertEqual(XAuthorityHandles.localBodyKey("Theni Municipality"), "theni")
        XCTAssertEqual(XAuthorityHandles.localBodyKey("Citycorp"), "citycorp")
        // ASCII word boundary like JS `\b`: a Tamil letter next to a generic word
        // still counts as a boundary, and non-ASCII letters are then removed.
        XCTAssertEqual(XAuthorityHandles.localBodyKey("சென்னைcorporation"), "")
    }

    // MARK: - Local-body matching

    func testIsLocalBodyMatchesEqualOrContainedKeys() {
        let lb = XAuthorityHandles.localBodyKey("Greater Chennai Corporation")
        XCTAssertTrue(XAuthorityHandles.isLocalBody(label: "Chennai Corporation", key: lb))
        XCTAssertTrue(XAuthorityHandles.isLocalBody(label: "Greater Chennai Corporation (GCC)", key: lb))  // k contains lb
        XCTAssertTrue(XAuthorityHandles.isLocalBody(label: "Chennai", key: "chennaicentral"))           // lb contains k (≥4)
        XCTAssertFalse(XAuthorityHandles.isLocalBody(label: "TANGEDCO", key: lb))
        XCTAssertFalse(XAuthorityHandles.isLocalBody(label: "Chennai", key: ""))                       // no local body
        XCTAssertFalse(XAuthorityHandles.isLocalBody(label: "The City Corporation", key: lb))          // empty label key
    }

    func testIsLocalBodyRequiresFourCharsForContainment() {
        // "ooty" (4) inside "ootyhills" matches; a 3-char key never matches by containment.
        XCTAssertTrue(XAuthorityHandles.isLocalBody(label: "Ooty Municipality", key: "ootyhills"))
        XCTAssertFalse(XAuthorityHandles.isLocalBody(label: "Abc", key: "abcdef"))
        XCTAssertFalse(XAuthorityHandles.isLocalBody(label: "Abcdef", key: "abc"))
        XCTAssertTrue(XAuthorityHandles.isLocalBody(label: "Abc", key: "abc"))  // equal keys always match
    }

    // MARK: - Placement by role

    func testPlaceSplitsInstitutionsAndFiltersRoles() {
        let x = XAuthorityHandles.place([
            r("institution", "Greater Chennai Corporation", "chennaicorp"),
            r("institution", "TANGEDCO", "tangedco_official"),
            r("district", "Chennai District Collector", "chennaicollr"),
            r("mla", "Perambur MLA", "perambur_mla"),
            r("cm_office", "CM Office Tamil Nadu", "CMOTamilnadu"),
            r("minister", "Minister for Municipal Administration", "kn_nehru"),
            r("chief_minister", "Chief Minister", "cm_handle"),
            r("institution", "No Handle Board", nil),
            r("district", "Blank", "  "),
        ], localBodyName: "Chennai Corporation")

        XCTAssertEqual(x.localBody.map(\.handle), ["chennaicorp"])
        XCTAssertEqual(x.department.map(\.handle), ["tangedco_official"])
        XCTAssertEqual(x.district.map(\.handle), ["chennaicollr"])
        XCTAssertEqual(x.mla.map(\.handle), ["perambur_mla"])
        // Ministers before the CM's Office; chief_minister is not placed.
        XCTAssertEqual(x.leaders.map(\.handle), ["kn_nehru", "CMOTamilnadu"])
        XCTAssertFalse(x.isEmpty)
        XCTAssertEqual(x.localBody.first?.url?.absoluteString, "https://x.com/chennaicorp")

        XCTAssertEqual(x.handles(for: .department).map(\.handle), ["tangedco_official"])
        XCTAssertEqual(x.handles(for: .localAuthority).map(\.handle), ["chennaicorp"])
        XCTAssertEqual(x.handles(for: .office).map(\.handle), ["chennaicollr"])
        XCTAssertEqual(x.handles(for: .districtAdmin).map(\.handle), ["chennaicollr"])
        XCTAssertTrue(x.handles(for: .ward).isEmpty)
    }

    func testPlaceWithoutLocalBodyPutsAllInstitutionsUnderDepartment() {
        let x = XAuthorityHandles.place([
            r("institution", "Greater Chennai Corporation", "chennaicorp"),
            r("institution", "TANGEDCO", "tangedco_official"),
        ], localBodyName: nil)
        XCTAssertTrue(x.localBody.isEmpty)
        XCTAssertEqual(x.department.map(\.handle), ["chennaicorp", "tangedco_official"])
    }

    func testPlaceEmpty() {
        XCTAssertTrue(XAuthorityHandles.place([API.XRecipient](), localBodyName: "Madurai").isEmpty)
        XCTAssertEqual(XAuthorityHandles.place([r("chief_minister", "CM", "cm")], localBodyName: nil), .empty)
    }

    // MARK: - District administration row

    func testDistrictAdministrationRowOnlyWithoutOffice() throws {
        let x = XAuthorityHandles.place([r("district", "Madurai District Administration", "maduraicollr")],
                                        localBodyName: nil)
        let noOffice = try JSONDecoder().decode(IssueDetail.self, from: Data("""
        {"id":1,"title":"x","routedTo":{"departmentName":"Revenue"}}
        """.utf8))
        let rows = PublicClassification.rows(for: noOffice, x: x)
        XCTAssertEqual(rows.map(\.kind), [.department, .districtAdmin])
        XCTAssertEqual(rows.last?.value, "Madurai District Administration")
        XCTAssertEqual(rows.last?.titleKey, "District administration")
        // No X accounts → no extra row.
        XCTAssertEqual(PublicClassification.rows(for: noOffice).map(\.kind), [.department])

        let withOffice = try JSONDecoder().decode(IssueDetail.self, from: Data("""
        {"id":2,"title":"x","routedTo":{"departmentName":"Revenue","officeName":"Collectorate, Madurai"}}
        """.utf8))
        XCTAssertEqual(PublicClassification.rows(for: withOffice, x: x).map(\.kind), [.department, .office])

        let unrouted = try JSONDecoder().decode(IssueDetail.self, from: Data("""
        {"id":3,"title":"x","categoryName":"Roads"}
        """.utf8))
        XCTAssertEqual(PublicClassification.rows(for: unrouted, x: x).map(\.kind), [.department])
    }
}

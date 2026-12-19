import XCTest
@testable import NammaTN

// Universal Link / custom-scheme / push parsing (P0-3, P0-4, F-9).
final class DeepLinkTests: XCTestCase {

    private func web(_ s: String) -> DeepLink? { DeepLink.parse(webURL: URL(string: s)!) }
    private func app(_ s: String) -> DeepLink? { DeepLink.parse(appURL: URL(string: s)!) }

    // MARK: - Issue links

    func testIssuesPath() {
        XCTAssertEqual(web("https://nammatn.in/issues/42"), .issue(42))
        XCTAssertEqual(web("https://nammatn.in/issue/7"), .issue(7))
        XCTAssertEqual(web("https://nammatn.in/issues/42/"), .issue(42))
    }

    func testXShareCardPathIgnoresQuery() {
        XCTAssertEqual(web("https://nammatn.in/i/123"), .issue(123))
        XCTAssertEqual(web("https://nammatn.in/i/123?s=abc"), .issue(123))
        XCTAssertEqual(web("https://www.nammatn.in/i/9?s=x&utm=1"), .issue(9))
    }

    func testInvalidIssueIds() {
        XCTAssertNil(web("https://nammatn.in/issues/abc"))
        XCTAssertNil(web("https://nammatn.in/i/"))
        XCTAssertNil(web("https://nammatn.in/i/0"))
        XCTAssertNil(web("https://nammatn.in/issues/-4"))
        XCTAssertNil(web("https://nammatn.in/"))
        XCTAssertNil(web("https://nammatn.in/privacy"))
    }

    func testAppDelegateWebURLHelperDelegates() {
        XCTAssertEqual(AppDelegate.issueId(fromWebURL: URL(string: "https://nammatn.in/i/55?s=1")!), 55)
        XCTAssertNil(AppDelegate.issueId(fromWebURL: URL(string: "https://nammatn.in/report")!))
    }

    // MARK: - Report links

    func testBareReportLink() {
        XCTAssertEqual(web("https://nammatn.in/report"), .report(ReportPrefill()))
        XCTAssertEqual(web("https://nammatn.in/report/quick"), .report(ReportPrefill()))
    }

    func testReportLinkWithCategoryAndQuarry() {
        let link = web("https://nammatn.in/report?category=mining-quarrying&mineralAssetId=812")
        XCTAssertEqual(link, .report(ReportPrefill(categorySlug: "mining-quarrying", mineralAssetId: 812)))
    }

    func testReportLinkRejectsBadValues() {
        guard case .report(let p)? = web("https://nammatn.in/report?category=Bad%20Slug!&mineralAssetId=-3&lat=91&lng=80") else {
            return XCTFail("expected a report link")
        }
        XCTAssertNil(p.categorySlug)
        XCTAssertNil(p.mineralAssetId)
        XCTAssertNil(p.latitude)       // out of range
        XCTAssertNil(p.longitude)      // dropped with its pair
        XCTAssertFalse(p.hasCoordinate)
    }

    func testReportLinkWithFacility() {
        guard case .report(let p)? = web("https://nammatn.in/report?category=public-health&hospitalId=5&facility=GH%20Chennai&lat=13.08&lng=80.27") else {
            return XCTFail("expected a report link")
        }
        XCTAssertEqual(p.categorySlug, "public-health")
        XCTAssertEqual(p.hospitalId, 5)
        XCTAssertEqual(p.placeName, "GH Chennai")
        XCTAssertEqual(p.latitude, 13.08)
        XCTAssertEqual(p.longitude, 80.27)
        XCTAssertTrue(p.hasCoordinate)
    }

    func testReportSubpathsAreNotReport() {
        XCTAssertNil(web("https://nammatn.in/report/something-else"))
    }

    // MARK: - Custom scheme

    func testCustomScheme() {
        XCTAssertEqual(app("nammatn://issues/12"), .issue(12))
        XCTAssertEqual(app("nammatn://issue/12"), .issue(12))
        XCTAssertEqual(app("nammatn://i/12"), .issue(12))
        XCTAssertEqual(app("nammatn://report"), .report(ReportPrefill()))
        XCTAssertEqual(app("nammatn://report?category=streetlights"), .report(ReportPrefill(categorySlug: "streetlights")))
        XCTAssertNil(app("https://nammatn.in/issues/12"))
        XCTAssertNil(app("nammatn://unknown"))
    }

    // MARK: - Push payloads

    func testPushIssueIdVariants() {
        XCTAssertEqual(DeepLink.parse(pushUserInfo: ["issueId": 3, "type": "x_escalation_due"]), .issue(3, anchor: "x"))
        XCTAssertEqual(DeepLink.parse(pushUserInfo: ["issueId": "4", "type": "x_official_response"]), .issue(4, anchor: "x"))
        XCTAssertEqual(DeepLink.parse(pushUserInfo: ["issueId": NSNumber(value: 5)]), .issue(5))
        XCTAssertNil(DeepLink.parse(pushUserInfo: ["type": "confirm"]))
    }

    func testPushURLFallback() {
        XCTAssertEqual(DeepLink.parse(pushUserInfo: ["url": "https://nammatn.in/report?category=women-safety"]),
                       .report(ReportPrefill(categorySlug: "women-safety")))
        XCTAssertEqual(DeepLink.parse(pushUserInfo: ["url": "nammatn://issues/77"]), .issue(77))
    }

    // MARK: - Facility pre-fill (F-10)

    func testFacilityPrefillMapping() {
        let point = FacilityPoint(id: 9, name: "PS Adyar", latitude: 13.0, longitude: 80.2)
        let police = FacilityKind.police.reportPrefill(for: point)
        XCTAssertEqual(police.categorySlug, "crime-reporting")
        XCTAssertEqual(police.policeStationId, 9)
        XCTAssertNil(police.hospitalId)
        XCTAssertEqual(police.placeName, "PS Adyar")
        XCTAssertTrue(police.hasCoordinate)

        let hospital = FacilityKind.hospitals.reportPrefill(for: point)
        XCTAssertEqual(hospital.categorySlug, "public-health")
        XCTAssertEqual(hospital.hospitalId, 9)

        let office = FacilityKind.offices.reportPrefill(for: point)
        XCTAssertEqual(office.categorySlug, "govt-buildings")
        XCTAssertNil(office.hospitalId)
        XCTAssertNil(office.policeStationId)
    }

    func testVisibleFacilitiesClipAndCap() {
        let pts = (0..<10).map { FacilityPoint(id: $0, name: "F\($0)", latitude: 10 + Double($0) * 0.1, longitude: 78) }
        let inside = FacilityPoint.visible(pts, minLat: 10.15, maxLat: 10.65, minLng: 77.9, maxLng: 78.1, cap: 100)
        XCTAssertEqual(inside.map(\.id), [2, 3, 4, 5, 6])
        let capped = FacilityPoint.visible(pts, minLat: 0, maxLat: 90, minLng: 0, maxLng: 180, cap: 3)
        XCTAssertEqual(capped.count, 3)
    }
}

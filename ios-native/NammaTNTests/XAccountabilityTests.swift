import XCTest
import UIKit
@testable import NammaTN

// X accountability pure logic (docs/x-accountability-native-spec.md §2, §3, §5, §7, §8, §9).
final class XAccountabilityTests: XCTestCase {

    // MARK: - Weighted length (must match the web's xWeightedLength)

    func testWeightedLengthVectors() {
        XCTAssertEqual(XAccountability.weightedLength("hello"), 5)
        XCTAssertEqual(XAccountability.weightedLength("வணக்கம்"), 7)
        XCTAssertEqual(XAccountability.weightedLength("🙂"), 2)
        XCTAssertEqual(XAccountability.weightedLength("a—b"), 3)
    }

    func testWeightedLengthNormalisesToNFC() {
        // "é" as e + combining acute (2 scalars) normalises to a single scalar.
        XCTAssertEqual(XAccountability.weightedLength("e\u{0301}"), 1)
        // A ZWJ family emoji is several scalars, each weighed separately.
        XCTAssertEqual(XAccountability.weightedLength("👨‍👩‍👧"), 2 + 1 + 2 + 1 + 2)
    }

    func testPostWeightCountsTrimmedTextSpaceAndLink() {
        XCTAssertEqual(XAccountability.postWeight("  hello \n"), 5 + 1 + 23)
        XCTAssertFalse(XAccountability.isOverLimit(String(repeating: "a", count: 256)))
        XCTAssertTrue(XAccountability.isOverLimit(String(repeating: "a", count: 257)))
    }

    // MARK: - Mentions

    func testInsertMentionAfterLastExistingTag() {
        let text = "Pothole on Main Rd @GCCpoll @chennaicorp please fix"
        XCTAssertEqual(XAccountability.insertMention(text: text, handle: "new_one", existing: ["GCCpoll", "chennaicorp"]),
                       "Pothole on Main Rd @GCCpoll @chennaicorp @new_one please fix")
    }

    func testInsertMentionIsCaseInsensitiveAndRespectsHandleBoundary() {
        // "@abc" must not match inside "@abcd"; "@ABCD" matches "abcd".
        let text = "x @abcd y"
        XCTAssertEqual(XAccountability.insertMention(text: text, handle: "h", existing: ["abc"]), "x @abcd y @h")
        XCTAssertEqual(XAccountability.insertMention(text: text, handle: "h", existing: ["ABCD"]), "x @abcd @h y")
    }

    func testInsertMentionAppendsToRightTrimmedText() {
        XCTAssertEqual(XAccountability.insertMention(text: "No tags here  \n", handle: "mla", existing: []),
                       "No tags here @mla")
    }

    func testRemoveMentionRemovesFirstMatchWithLeadingSpace() {
        XCTAssertEqual(XAccountability.removeMention(text: "Fix this @MLA_x @other now", handle: "mla_x"),
                       "Fix this @other now")
        XCTAssertEqual(XAccountability.removeMention(text: "a @abcd b", handle: "abc"), "a @abcd b")
        XCTAssertEqual(XAccountability.removeMention(text: "@a @a", handle: "a"), " @a")
    }

    func testHandleValidation() {
        XCTAssertEqual(XAccountability.normalizedHandle(" @Chennai_Corp "), "Chennai_Corp")
        XCTAssertEqual(XAccountability.normalizedHandle("abcdefghijklmno"), "abcdefghijklmno")
        XCTAssertNil(XAccountability.normalizedHandle("abcdefghijklmnop"))  // 16
        XCTAssertNil(XAccountability.normalizedHandle("@"))
        XCTAssertNil(XAccountability.normalizedHandle("bad-handle"))
        XCTAssertNil(XAccountability.normalizedHandle("தமிழ்"))
    }

    // MARK: - Intent URL

    func testIntentURLPercentEncodesPlusAndAmpersand() throws {
        let url = try XCTUnwrap(XAccountability.intentURL(text: "  a+b & c=d?#  ", url: "https://nammatn.in/i/5?s=ab",
                                                          inReplyTo: nil))
        XCTAssertEqual(url.absoluteString,
                       "https://x.com/intent/post?text=a%2Bb%20%26%20c%3Dd%3F%23&url=https%3A%2F%2Fnammatn.in%2Fi%2F5%3Fs%3Dab")
        let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems ?? []
        XCTAssertEqual(items.first { $0.name == "text" }?.value, "a+b & c=d?#")
    }

    func testIntentURLAddsReplyAndEncodesTamil() throws {
        let url = try XCTUnwrap(XAccountability.intentURL(text: "வணக்கம் @x", url: "https://nammatn.in/i/1",
                                                          inReplyTo: "1888"))
        let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems ?? []
        XCTAssertEqual(items.map(\.name), ["text", "url", "in_reply_to"])
        XCTAssertEqual(items[0].value, "வணக்கம் @x")
        XCTAssertEqual(items[2].value, "1888")
        XCTAssertNil(url.absoluteString.range(of: "வ"))
    }

    func testShareAndCopyText() {
        XCTAssertEqual(XAccountability.shareText(text: " hi ", url: "u"), "hi\nu")
        XCTAssertEqual(XAccountability.copyText(text: " hi ", url: "u"), "hi u")
    }

    // MARK: - Ladder

    func testStageRowStatePrecedence() {
        let now = Date(timeIntervalSince1970: 1_800_000_000)
        let past = now.addingTimeInterval(-86_400), future = now.addingTimeInterval(86_400)
        func state(posted: Bool = false, stage: String = "followup", days: Int = 7, dueAt: Date?, due: String?) -> XAccountability.StageRowState {
            XAccountability.stageRowState(posted: posted, stage: stage, days: days, dueAt: dueAt, dueStage: due, now: now)
        }
        XCTAssertEqual(state(posted: true, dueAt: past, due: "followup"), .posted)
        XCTAssertEqual(state(dueAt: past, due: "followup"), .dueNow)
        XCTAssertEqual(state(dueAt: past, due: "escalation_minister"), .skipped)
        XCTAssertEqual(state(stage: "initial", days: 0, dueAt: past, due: "followup"), .dayZero)
        XCTAssertEqual(state(dueAt: future, due: nil), .date(future))
    }

    func testStageRowStateFromGeneratedModel() {
        let now = XAccountability.parseDate("2026-11-04T10:00:00Z")!
        let st = API.XStage(stage: "escalation_minister", days: 14, dueAt: "2026-11-01T10:00:00.123456789+05:30", posted: false)
        XCTAssertEqual(XAccountability.stageRowState(st, dueStage: "escalation_cm", now: now), .skipped)
    }

    func testParseDateHandlesFractionalSeconds() {
        XCTAssertNotNil(XAccountability.parseDate("2026-11-04T10:00:00Z"))
        XCTAssertEqual(XAccountability.parseDate("2026-11-04T10:00:00.123456Z"),
                       XAccountability.parseDate("2026-11-04T10:00:00Z"))
        XCTAssertNil(XAccountability.parseDate("not a date"))
    }

    func testCardStage() {
        XCTAssertEqual(XAccountability.cardStage(dueStage: "escalation_cm", resolved: true), "escalation_cm")
        XCTAssertEqual(XAccountability.cardStage(dueStage: nil, resolved: true), "resolution")
        XCTAssertEqual(XAccountability.cardStage(dueStage: "", resolved: false), "initial")
    }

    func testCardStepsAndHeadline() {
        let steps = XAccountability.cardSteps(stages: [("initial", true), ("followup", false), ("escalation_minister", false)],
                                              cardStage: "followup", resolved: false)
        XCTAssertEqual(steps.map(\.state), [.done, .now, .next])
        let resolved = XAccountability.cardSteps(stages: [("initial", true)], cardStage: "resolution", resolved: true)
        XCTAssertEqual(resolved.map(\.stage), ["initial", "resolution"])
        XCTAssertEqual(resolved.last?.state, .now)
        XCTAssertEqual(XAccountability.headlineParts(cardStage: "escalation_minister").key, "Escalated to the Minister")
        XCTAssertTrue(XAccountability.headlineParts(cardStage: "followup").withDay)
        XCTAssertFalse(XAccountability.headlineParts(cardStage: "resolution").withDay)
    }

    func testLabels() {
        XCTAssertEqual(XAccountability.stageLabelKey("followup"), "7-day follow-up")
        XCTAssertEqual(XAccountability.stageLabelKey("escalation_cm"), "CM's Office")
        XCTAssertEqual(XAccountability.roleLabelKey("district"), "District administration")
        XCTAssertEqual(XAccountability.roleLabelKey("cm_office"), "CM's Office")
    }

    func testComposerTitle() {
        XCTAssertEqual(XAccountability.composerTitle(isReporter: false, draftStage: "supporter", ageDays: 3), .supporter)
        XCTAssertEqual(XAccountability.composerTitle(isReporter: true, draftStage: "initial", ageDays: 0), .initial)
        XCTAssertEqual(XAccountability.composerTitle(isReporter: true, draftStage: "resolution", ageDays: 9), .resolution)
        XCTAssertEqual(XAccountability.composerTitle(isReporter: true, draftStage: "followup", ageDays: 8), .escalate(day: 8))
    }

    // MARK: - Timeline / moderation / errors

    private func post(_ id: Int, _ stage: String, _ at: String) -> API.XPost {
        API.XPost(id: id, postId: "p\(id)", url: "https://x.com/a/status/\(id)", stage: stage, authorHandle: "a",
                  authorName: "", text: "", mentions: [], byReporter: false, official: stage == "response",
                  officialLabel: nil, recordedAt: at, canRemove: false)
    }

    func testTimelineMergesAndSortsAscending() {
        let merged = XAccountability.timeline(
            posts: [post(1, "initial", "2026-10-01T00:00:00Z"), post(2, "followup", "2026-10-09T00:00:00Z")],
            responses: [post(1, "response", "2026-10-05T00:00:00Z")])
        XCTAssertEqual(merged.map(\.stage), ["initial", "response", "followup"])
        XCTAssertEqual(XAccountability.removeKind(stage: "response"), "responses")
        XCTAssertEqual(XAccountability.removeKind(stage: "followup"), "posts")
        XCTAssertEqual(XAccountability.flagTargetType(stage: "response"), ModerationService.Target.xResponse.rawValue)
        XCTAssertEqual(XAccountability.flagTargetType(stage: "initial"), ModerationService.Target.xPost.rawValue)
    }

    func testErrorCodeMapping() {
        XCTAssertEqual(XAccountability.errorKey(code: "x_duplicate"), "This X post is already linked to a report.")
        XCTAssertEqual(XAccountability.errorKey(code: "x_wrong_author"), "The link’s account does not match the post’s author.")
        XCTAssertEqual(XAccountability.errorKeys.count, 16)
        XCTAssertNil(XAccountability.errorKey(code: "something_else"))
        XCTAssertNil(XAccountability.errorKey(code: nil))
        // An unmapped code without a usable message falls back to the generic text.
        let generic = IssueXTrackerViewModel.message(for: APIError(statusCode: 500, message: "boom"))
        XCTAssertEqual(generic, XAccountability.genericErrorKey.loc)
    }

    func testEveryErrorKeyIsLocalized() throws {
        let path = try XCTUnwrap(Bundle.main.path(forResource: "ta", ofType: "lproj"))
        let ta = try XCTUnwrap(Bundle(path: path))
        for key in XAccountability.errorKeys.values + [XAccountability.genericErrorKey] {
            let value = ta.localizedString(forKey: key, value: "<missing>", table: nil)
            XCTAssertNotEqual(value, "<missing>", "no Tamil for: \(key)")
            XCTAssertNotEqual(value, key, "untranslated: \(key)")
        }
    }

    // MARK: - Post-report invite, routing

    func testShareableAfterReport() {
        XCTAssertTrue(XAccountability.shareableAfterReport(isPublic: true, categorySlug: "roads-potholes"))
        XCTAssertTrue(XAccountability.shareableAfterReport(isPublic: true, categorySlug: nil))
        XCTAssertFalse(XAccountability.shareableAfterReport(isPublic: false, categorySlug: "roads-potholes"))
        for slug in ["women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying"] {
            XCTAssertFalse(XAccountability.shareableAfterReport(isPublic: true, categorySlug: slug))
        }
    }

    func testXAnchorDeepLinks() {
        XCTAssertEqual(DeepLink.parse(webURL: URL(string: "https://nammatn.in/issues/42#x")!), .issue(42, anchor: "x"))
        XCTAssertEqual(DeepLink.parse(webURL: URL(string: "https://nammatn.in/issues/42#other")!), .issue(42))
        XCTAssertEqual(DeepLink.parse(appURL: URL(string: "nammatn://issues/7#x")!), .issue(7, anchor: "x"))
        XCTAssertEqual(DeepLink.parse(pushUserInfo: ["issueId": 9, "type": "report_verified"]), .issue(9))
    }

    // MARK: - Share images

    func testBundledTamilFontIsRegistered() {
        XCTAssertNotNil(UIFont(name: "NotoSansTamil-Regular", size: 12))
        XCTAssertFalse(UIFont.fontNames(forFamilyName: XShareCardRenderer.fontFamily).isEmpty)
    }

    func testDisplayURLAndCoverRect() {
        XCTAssertEqual(XShareCardRenderer.displayURL("https://nammatn.in/i/12?s=abc"), "nammatn.in/i/12")
        XCTAssertEqual(XShareCardRenderer.displayURL("https://nammatn.in/issues/3/"), "nammatn.in/issues/3")
        let r = XShareCardRenderer.coverRect(CGSize(width: 200, height: 100), in: CGRect(x: 0, y: 0, width: 100, height: 100))
        XCTAssertEqual(r, CGRect(x: -50, y: 0, width: 200, height: 100))
    }

    @MainActor
    func testCardsRenderAtExactPixelSizes() throws {
        let data = XShareCardData(
            issueId: 123, title: "சாலையில் பெரிய குழி — Main Road pothole", description: "Deep pothole near the school gate.",
            photo: nil, categoryName: "Roads", statusLabel: "Verified", statusColor: AppColors.statusVerified,
            district: "Chennai", constituency: "Perambur", url: "https://nammatn.in/i/123?s=f",
            headline: "Day 15 · Escalated to the Minister",
            steps: [.init(label: "Reported", state: .done), .init(label: "7-day follow-up", state: .done),
                    .init(label: "Minister", state: .now), .init(label: "CM's Office", state: .next)],
            tagged: ["GCCpoll", "chennaicorp"])
        let portrait = try XCTUnwrap(XShareCardRenderer.portrait(data))
        XCTAssertEqual(portrait.size.width * portrait.scale, 1080)
        XCTAssertEqual(portrait.size.height * portrait.scale, 1350)
        let landscape = try XCTUnwrap(XShareCardRenderer.landscape(data))
        XCTAssertEqual(landscape.size.width * landscape.scale, 1200)
        XCTAssertEqual(landscape.size.height * landscape.scale, 630)
        XCTAssertNotNil(landscape.pngData())
    }
}

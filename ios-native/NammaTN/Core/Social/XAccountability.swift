import Foundation

/// Pure logic for the X accountability tracker (docs/x-accountability-native-spec.md).
/// Mirrors the web reference `src/app/shared/issues/issue-x-tracker.component.ts`
/// so the composer, counter, intent URL and ladder behave identically on iOS.
/// Everything here is side-effect free and unit-tested (XAccountabilityTests).
enum XAccountability {
    /// X's post limit (weighted characters).
    static let limit = 280
    /// Every link counts as 23 weighted characters on X (t.co wrapping).
    static let linkWeight = 23
    /// The section's scroll anchor on issue detail (`/issues/{id}#x`).
    static let anchor = "x"
    /// Notification / push types that open the issue scrolled to the X section.
    static let notificationTypes: Set<String> = ["x_escalation_due", "x_official_response"]
    /// Categories never invited to post on X after reporting (mirrors the web's
    /// REPORT_X_EXCLUDED and the server's eligibility rule).
    static let excludedReportCategories: Set<String> = [
        "women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying",
    ]

    // MARK: - Weighted length

    /// Weight of one Unicode scalar on X: 1 for scalars up to U+10FF and the
    /// general-punctuation ranges X treats as light, otherwise 2 (e.g. emoji).
    static func weight(of scalar: Unicode.Scalar) -> Int {
        let c = scalar.value
        if c <= 0x10FF || (0x2000...0x200D).contains(c) || (0x2010...0x201F).contains(c)
            || (0x2032...0x2037).contains(c) {
            return 1
        }
        return 2
    }

    /// X's weighted length: NFC-normalised, counted per Unicode scalar (code point),
    /// not per grapheme cluster or UTF-16 unit — so Tamil weighs 1 per code point.
    static func weightedLength(_ text: String) -> Int {
        text.precomposedStringWithCanonicalMapping.unicodeScalars.reduce(0) { $0 + weight(of: $1) }
    }

    /// The composer counter: trimmed text + a space + the 23-weight link.
    static func postWeight(_ text: String) -> Int {
        weightedLength(text.trimmingCharacters(in: .whitespacesAndNewlines)) + 1 + linkWeight
    }

    static func isOverLimit(_ text: String) -> Bool { postWeight(text) > limit }

    // MARK: - Mentions

    /// `@handle` not followed by another handle character, case-insensitive.
    private static func mentionRegex(_ handle: String, leadingSpace: Bool) -> NSRegularExpression? {
        let escaped = NSRegularExpression.escapedPattern(for: handle)
        let pattern = (leadingSpace ? "\\s*@" : "@") + escaped + "(?![A-Za-z0-9_])"
        return try? NSRegularExpression(pattern: pattern, options: [.caseInsensitive])
    }

    /// Insert `@handle` right after the end of the last existing tag found in the
    /// text (separated by a space); if none is found, append it to the
    /// right-trimmed text.
    static func insertMention(text: String, handle: String, existing: [String]) -> String {
        let ns = text as NSString
        var pos = -1
        for e in existing {
            guard let re = mentionRegex(e, leadingSpace: false),
                  let m = re.firstMatch(in: text, range: NSRange(location: 0, length: ns.length)) else { continue }
            pos = max(pos, m.range.location + m.range.length)
        }
        let token = "@" + handle
        if pos >= 0 {
            return ns.substring(to: pos) + " " + token + ns.substring(from: pos)
        }
        return trimTrailing(text) + " " + token
    }

    /// Remove the first `\s*@handle(?![A-Za-z0-9_])` (case-insensitive) from the text.
    static func removeMention(text: String, handle: String) -> String {
        guard let re = mentionRegex(handle, leadingSpace: true) else { return text }
        let ns = text as NSString
        guard let m = re.firstMatch(in: text, range: NSRange(location: 0, length: ns.length)) else { return text }
        return ns.replacingCharacters(in: m.range, with: "")
    }

    private static func trimTrailing(_ s: String) -> String {
        var out = Substring(s)
        while let last = out.last, last.isWhitespace { out.removeLast() }
        return String(out)
    }

    /// Strip a leading `@` and surrounding whitespace; nil unless the result is a
    /// valid X handle (`^[A-Za-z0-9_]{1,15}$`).
    static func normalizedHandle(_ raw: String) -> String? {
        var h = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        if h.hasPrefix("@") { h.removeFirst() }
        guard (1...15).contains(h.count),
              h.unicodeScalars.allSatisfy({ handleScalars.contains($0) }) else { return nil }
        return h
    }

    private static let handleScalars = CharacterSet(
        charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")

    // MARK: - Intent URL

    /// RFC 3986 unreserved characters — everything else in a query value is
    /// percent-encoded (URLComponents leaves `+`, `&`, `=` … untouched otherwise).
    private static let queryValueAllowed = CharacterSet(
        charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~")

    static func encodeQueryValue(_ value: String) -> String {
        value.addingPercentEncoding(withAllowedCharacters: queryValueAllowed) ?? value
    }

    /// `https://x.com/intent/post?text=…&url=…[&in_reply_to=…]`, built from the
    /// citizen's EDITED text (never the server's prebuilt intentUrl).
    static func intentURL(text: String, url: String, inReplyTo: String?) -> URL? {
        var items = [
            "text=" + encodeQueryValue(text.trimmingCharacters(in: .whitespacesAndNewlines)),
            "url=" + encodeQueryValue(url),
        ]
        if let reply = inReplyTo, !reply.isEmpty {
            items.append("in_reply_to=" + encodeQueryValue(reply))
        }
        var c = URLComponents()
        c.scheme = "https"
        c.host = "x.com"
        c.path = "/intent/post"
        c.percentEncodedQuery = items.joined(separator: "&")
        return c.url
    }

    /// "Post on X with image" / "Copy text" payloads.
    static func shareText(text: String, url: String) -> String {
        text.trimmingCharacters(in: .whitespacesAndNewlines) + "\n" + url
    }

    static func copyText(text: String, url: String) -> String {
        text.trimmingCharacters(in: .whitespacesAndNewlines) + " " + url
    }

    // MARK: - Escalation ladder

    enum StageRowState: Equatable {
        case posted
        case dueNow
        case skipped
        case dayZero
        case date(Date)
    }

    /// The first state that applies: posted → due now → skipped → day 0 → due date.
    /// Skipped = a past step never posted because a later one came due.
    static func stageRowState(posted: Bool, stage: String, days: Int, dueAt: Date?,
                              dueStage: String?, now: Date) -> StageRowState {
        if posted { return .posted }
        if dueStage == stage { return .dueNow }
        if days > 0, let dueAt, dueAt < now { return .skipped }
        if days == 0 { return .dayZero }
        return .date(dueAt ?? now)
    }

    static func stageRowState(_ s: API.XStage, dueStage: String?, now: Date = Date()) -> StageRowState {
        stageRowState(posted: s.posted, stage: s.stage, days: s.days, dueAt: parseDate(s.dueAt),
                      dueStage: dueStage, now: now)
    }

    /// The stage the share card shows (matches the server's link version).
    static func cardStage(dueStage: String?, resolved: Bool) -> String {
        if let d = dueStage, !d.isEmpty { return d }
        return resolved ? "resolution" : "initial"
    }

    static func cardStage(_ t: API.XTracker) -> String { cardStage(dueStage: t.dueStage, resolved: t.resolved) }

    /// Stage → English i18n key.
    static func stageLabelKey(_ stage: String) -> String {
        switch stage {
        case "initial": return "Reported"
        case "followup": return "7-day follow-up"
        case "escalation_minister": return "Minister"
        case "escalation_cm": return "CM's Office"
        case "resolution": return "Resolved"
        case "supporter": return "Supporter"
        case "response": return "Official response"
        default: return stage
        }
    }

    /// Recipient role → English i18n key.
    static func roleLabelKey(_ role: String) -> String {
        switch role {
        case "institution": return "Responsible office"
        case "district": return "District administration"
        case "mla": return "MLA"
        case "minister": return "Minister"
        case "chief_minister": return "Chief Minister"
        case "cm_office": return "CM's Office"
        default: return role
        }
    }

    /// Card headline by card stage, as (English key, prefixed with "Day N ·").
    static func headlineParts(cardStage: String) -> (key: String, withDay: Bool) {
        switch cardStage {
        case "followup": return ("Still unresolved", true)
        case "escalation_minister": return ("Escalated to the Minister", true)
        case "escalation_cm": return ("Escalated to the CM's Office", true)
        case "resolution": return ("Resolved", false)
        default: return ("Reported · responsible officials tagged", false)
        }
    }

    enum CardStepState: Equatable { case done, now, next }

    /// Steps for the share card: each stage marked now / done / next, plus a
    /// "Resolved" step when the issue is resolved.
    static func cardSteps(stages: [(stage: String, posted: Bool)], cardStage: String,
                          resolved: Bool) -> [(stage: String, state: CardStepState)] {
        var out = stages.map { s -> (stage: String, state: CardStepState) in
            (s.stage, s.stage == cardStage ? .now : (s.posted ? .done : .next))
        }
        if resolved { out.append(("resolution", .now)) }
        return out
    }

    // MARK: - Composer / timeline

    enum ComposerTitle: Equatable {
        case supporter, initial, resolution, escalate(day: Int)
    }

    static func composerTitle(isReporter: Bool, draftStage: String, ageDays: Int) -> ComposerTitle {
        if !isReporter { return .supporter }
        switch draftStage {
        case "initial": return .initial
        case "resolution": return .resolution
        default: return .escalate(day: ageDays)
        }
    }

    /// Posts + responses merged, oldest first.
    static func timeline(posts: [API.XPost], responses: [API.XPost]) -> [API.XPost] {
        (posts + responses).sorted { $0.recordedAt < $1.recordedAt }
    }

    /// Where a remove call goes for a timeline item.
    static func removeKind(stage: String) -> String { stage == "response" ? "responses" : "posts" }

    /// Moderation flag target type for a timeline item.
    static func flagTargetType(stage: String) -> String { stage == "response" ? "x_response" : "x_post" }

    /// Post-report invite (§8): public and not a confidential category.
    static func shareableAfterReport(isPublic: Bool, categorySlug: String?) -> Bool {
        isPublic && !excludedReportCategories.contains(categorySlug ?? "")
    }

    // MARK: - Errors

    /// Stable API error codes → English i18n keys (Tamil via the string tables).
    static func errorKey(code: String?) -> String? {
        guard let code else { return nil }
        return errorKeys[code]
    }

    static let genericErrorKey = "That did not work. Check the link and try again."

    static let errorKeys: [String: String] = [
        "x_post_not_found": "This X post is not public or does not exist.",
        "x_bad_link": "Paste the link of a single post on x.com (x.com/handle/status/…).",
        "x_unavailable": "X could not confirm this post right now. Try again shortly.",
        "x_duplicate": "This X post is already linked to a report.",
        "x_ineligible": "Only public, non-confidential reports without open flags or disputes can be shared on X.",
        "x_forbidden": "Only the person who added this, or an administrator, can remove it.",
        "x_unrelated": "This post does not link to this report. Post it with the report link so people can follow it.",
        "x_not_official": "Only replies from a known official X account can be recorded as a response.",
        "x_no_thread": "Post this report on X first; official responses attach to its posts.",
        "x_wrong_author": "The link’s account does not match the post’s author.",
        "x_stage_unavailable": "That step is not open for this report yet.",
        "x_bad_handle": "An X handle has 1–15 letters, numbers or underscores.",
        "x_bad_suggestion": "Choose whose account this is.",
        "x_unknown_tag": "That account is not one of the tags suggested for this report.",
        "x_duplicate_report": "You have already sent this suggestion.",
        "x_too_many_reports": "You have sent many suggestions today. Please try again tomorrow.",
    ]

    // MARK: - Dates

    /// Parses the server's RFC 3339 timestamps, with or without fractional seconds
    /// (Go emits up to nanosecond precision, which ISO8601DateFormatter rejects).
    static func parseDate(_ raw: String) -> Date? {
        let plain = ISO8601DateFormatter()
        plain.formatOptions = [.withInternetDateTime]
        if let d = plain.date(from: raw) { return d }
        // Drop the fractional part, keep the zone, and parse again.
        guard let dot = raw.firstIndex(of: ".") else { return nil }
        var end = raw.index(after: dot)
        while end < raw.endIndex, raw[end].isNumber { end = raw.index(after: end) }
        return plain.date(from: String(raw[..<dot]) + String(raw[end...]))
    }
}

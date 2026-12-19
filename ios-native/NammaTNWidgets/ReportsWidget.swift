import WidgetKit
import SwiftUI

// Home-screen widget: shows the citizen's "My reports" count and the near-pulse
// (issues near them, or the statewide total). Data comes from the App Group
// snapshot the app writes after its feed loads.

private let kBrand  = Color(red: 0.627, green: 0.0, blue: 0.0)     // brand crimson #A00000
private let kAccent = Color(red: 0.796, green: 0.835, blue: 0.882)   // civic slate #CBD5E1

struct ReportsEntry: TimelineEntry {
    let date: Date
    let snapshot: ReportSnapshot
}

struct ReportsProvider: TimelineProvider {
    func placeholder(in context: Context) -> ReportsEntry {
        ReportsEntry(date: .now, snapshot: .placeholder)
    }

    func getSnapshot(in context: Context, completion: @escaping (ReportsEntry) -> Void) {
        let snap = SharedStore.read() ?? .placeholder
        completion(ReportsEntry(date: .now, snapshot: snap))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<ReportsEntry>) -> Void) {
        let snap = SharedStore.read() ?? ReportSnapshot()
        let entry = ReportsEntry(date: .now, snapshot: snap)
        // Refresh roughly hourly; the app also reloads the snapshot whenever it's
        // foregrounded, so the widget rarely shows stale data for long.
        let next = Calendar.current.date(byAdding: .hour, value: 1, to: .now) ?? .now.addingTimeInterval(3600)
        completion(Timeline(entries: [entry], policy: .after(next)))
    }
}

struct ReportsWidgetView: View {
    @Environment(\.widgetFamily) private var family
    let entry: ReportsEntry

    private var nearLine: (value: Int, caption: String) {
        if entry.snapshot.nearCount > 0 {
            return (entry.snapshot.nearCount, "issues near you")
        }
        return (entry.snapshot.total, "total reports")
    }

    var body: some View {
        switch family {
        case .accessoryCircular:
            AccessoryCircularReportsView(myReports: entry.snapshot.myReports)
        case .accessoryRectangular:
            AccessoryRectangularReportsView(
                myReports: entry.snapshot.myReports,
                nearLine: nearLine
            )
        default:
            homeScreenBody
        }
    }

    private var homeScreenBody: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 6) {
                Image(systemName: "mappin.circle.fill")
                    .foregroundStyle(kAccent)
                Text(verbatim: "NammaTN")
                    .font(.system(.caption, weight: .bold))
                    .foregroundStyle(.white.opacity(0.95))
            }
            Spacer(minLength: 4)

            Text("\(entry.snapshot.myReports)")
                .font(.system(size: family == .systemSmall ? 40 : 48, weight: .bold))
                .foregroundStyle(.white)
                .contentTransition(.numericText())
            Text("My reports")
                .font(.system(.caption, weight: .medium))
                .foregroundStyle(.white.opacity(0.85))

            Spacer(minLength: 6)

            HStack(spacing: 5) {
                Image(systemName: "dot.radiowaves.left.and.right")
                    .font(.caption2)
                    .foregroundStyle(kAccent)
                (Text(verbatim: "\(nearLine.value) ") + Text(LocalizedStringKey(nearLine.caption)))
                    .font(.system(.caption2, weight: .medium))
                    .foregroundStyle(.white.opacity(0.8))
                    .lineLimit(1)
                    .minimumScaleFactor(0.7)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .containerBackground(for: .widget) {
            LinearGradient(colors: [kBrand, kBrand.opacity(0.82)],
                           startPoint: .top, endPoint: .bottom)
        }
    }
}

// MARK: - Lock Screen accessory widgets

/// Small circular Lock Screen widget: just the open-reports count. The system
/// renders accessory widgets in a single monochrome tint it picks, so this is
/// plain text/symbol content with no explicit colour.
struct AccessoryCircularReportsView: View {
    let myReports: Int

    var body: some View {
        VStack(spacing: 1) {
            Image(systemName: "mappin.circle.fill")
                .font(.caption2)
            Text("\(myReports)")
                .font(.system(.title3, weight: .bold))
                .contentTransition(.numericText())
        }
        .containerBackground(for: .widget) { Color.clear }
    }
}

/// Rectangular Lock Screen widget: open-reports count plus the near/total pulse
/// caption, mirroring the home-screen widget's two lines of content.
struct AccessoryRectangularReportsView: View {
    let myReports: Int
    let nearLine: (value: Int, caption: String)

    var body: some View {
        VStack(alignment: .leading, spacing: 1) {
            HStack(spacing: 4) {
                Image(systemName: "mappin.circle.fill")
                    .font(.caption2)
                Text(verbatim: "NammaTN")
                    .font(.system(.caption2, weight: .semibold))
            }
            (Text(verbatim: "\(myReports) ") + Text("My reports"))
                .font(.system(.subheadline, weight: .bold))
                .lineLimit(1)
                .minimumScaleFactor(0.8)
            (Text(verbatim: "\(nearLine.value) ") + Text(LocalizedStringKey(nearLine.caption)))
                .font(.caption2)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
        }
        .containerBackground(for: .widget) { Color.clear }
    }
}

struct ReportsWidget: Widget {
    let kind = "NammaTNReportsWidget"

    var body: some WidgetConfiguration {
        StaticConfiguration(kind: kind, provider: ReportsProvider()) { entry in
            ReportsWidgetView(entry: entry)
        }
        .configurationDisplayName("My Reports")
        .description("Your civic reports and what's happening near you.")
        .supportedFamilies([.systemSmall, .systemMedium, .accessoryCircular, .accessoryRectangular])
    }
}

import ActivityKit
import WidgetKit
import SwiftUI

// Live Activity UI for an open report's 5-stage progress — Lock Screen banner plus
// Dynamic Island (compact + expanded). Driven by `ReportActivityAttributes` which
// is shared with the app target that starts and updates the Activity.

private let kBrand  = Color(red: 0.627, green: 0.0, blue: 0.0)     // brand crimson #A00000
private let kAccent = Color(red: 0.796, green: 0.835, blue: 0.882)   // civic slate #CBD5E1

struct ReportLiveActivity: Widget {
    var body: some WidgetConfiguration {
        ActivityConfiguration(for: ReportActivityAttributes.self) { context in
            // Lock Screen / banner presentation.
            LockScreenLiveActivityView(
                title: context.attributes.title,
                state: context.state
            )
            .activityBackgroundTint(kBrand.opacity(0.16))
            .activitySystemActionForegroundColor(kBrand)

        } dynamicIsland: { context in
            DynamicIsland {
                // Expanded
                DynamicIslandExpandedRegion(.leading) {
                    Image(systemName: "mappin.circle.fill")
                        .font(.title3)
                        .foregroundStyle(kBrand)
                }
                DynamicIslandExpandedRegion(.trailing) {
                    Text("\(context.state.confirms)")
                        .font(.system(.body, weight: .bold))
                        .foregroundStyle(kBrand)
                    + Text(" ✓").font(.caption)
                }
                DynamicIslandExpandedRegion(.center) {
                    Text(context.attributes.title)
                        .font(.system(.caption, weight: .semibold))
                        .lineLimit(1)
                }
                DynamicIslandExpandedRegion(.bottom) {
                    VStack(spacing: 4) {
                        StageDots(stage: context.state.stage)
                        Text(LocalizedStringKey(context.state.stageTitle))
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                    }
                }
            } compactLeading: {
                Image(systemName: "mappin.circle.fill")
                    .foregroundStyle(kBrand)
            } compactTrailing: {
                Text("\(context.state.stage + 1)/\(ReportActivityAttributes.ProgressState.stageCount)")
                    .font(.system(.caption2, weight: .semibold))
                    .foregroundStyle(kBrand)
            } minimal: {
                Image(systemName: "mappin.circle.fill")
                    .foregroundStyle(kBrand)
            }
            .widgetURL(URL(string: "nammatn://issues/\(context.attributes.issueId)"))
        }
    }
}

private struct LockScreenLiveActivityView: View {
    let title: String
    let state: ReportActivityAttributes.ProgressState

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 6) {
                Image(systemName: "mappin.circle.fill").foregroundStyle(kBrand)
                Text(title)
                    .font(.system(.subheadline, weight: .semibold))
                    .lineLimit(1)
                Spacer()
                Text(state.statusLabel)
                    .font(.caption2.weight(.medium))
                    .foregroundStyle(kBrand)
                    .padding(.horizontal, 8).padding(.vertical, 3)
                    .background(kBrand.opacity(0.12), in: Capsule())
            }
            StageDots(stage: state.stage)
            Text(LocalizedStringKey(state.stageTitle))
                .font(.caption)
                .foregroundStyle(.secondary)
        }
        .padding(14)
    }
}

/// Five connected dots showing the report's lifecycle position.
private struct StageDots: View {
    let stage: Int
    private var count: Int { ReportActivityAttributes.ProgressState.stageCount }

    var body: some View {
        HStack(spacing: 4) {
            ForEach(0..<count, id: \.self) { i in
                Capsule()
                    .fill(i <= stage ? kBrand : Color.secondary.opacity(0.25))
                    .frame(height: 5)
            }
        }
    }
}

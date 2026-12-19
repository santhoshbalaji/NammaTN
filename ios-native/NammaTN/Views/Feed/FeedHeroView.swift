import SwiftUI

struct FeedHeroView: View {
    let user: AuthUser?
    let pulse: NearPulse
    let unreadCount: Int
    let onMapTap: () -> Void
    let onNotificationsTap: () -> Void
    /// On the Home tab, the statewide/near/open stats render inside the hero (one
    /// combined header block) instead of a separate white pill row below it. In the
    /// plain feed this is nil and the compact one-line pulse strip is shown instead.
    var homePulse: HomeNearPulse? = nil

    var body: some View {
        // The card sizes to its content (wordmark + one-line pulse strip). The sand
        // glow is a decorative .overlay, so it never inflates the card's height —
        // it previously lived inside the ZStack as a 160pt circle, which forced a
        // tall, mostly-empty red card.
        VStack(alignment: .leading, spacing: 8) {
                HStack {
                    // Wordmark
                    HStack(spacing: 8) {
                        Image("BrandGlyph")
                            .resizable()
                            .scaledToFit()
                            .frame(width: 28, height: 28)
                        Text("நம்ம தமிழ்நாடு")
                            .font(.system(.callout, weight: .bold))
                            .foregroundStyle(.white)
                    }
                    Spacer()
                    // Quick actions
                    Button(action: onMapTap) {
                        Image(systemName: "map")
                            .font(.system(.callout, weight: .medium))
                            .foregroundStyle(.white)
                            .padding(8)
                            .background(.white.opacity(0.18), in: RoundedRectangle(cornerRadius: 10))
                    }
                    Button(action: onNotificationsTap) {
                        ZStack(alignment: .topTrailing) {
                            Image(systemName: "bell")
                                .font(.system(.callout, weight: .medium))
                                .foregroundStyle(.white)
                                .padding(8)
                                .background(.white.opacity(0.18), in: RoundedRectangle(cornerRadius: 10))
                            if unreadCount > 0 {
                                Circle().fill(AppColors.civic)
                                    .frame(width: 8, height: 8)
                                    .offset(x: 2, y: -2)
                            }
                        }
                    }
                }

                // Home: statewide/near/open stats inside the card. Feed: one-line pulse.
                if let homePulse {
                    HeroStatsRow(pulse: homePulse)
                        .padding(.top, 2)
                } else {
                    PulseStripView(pulse: pulse, locationLabel: user?.locationLabel)
                }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(LinearGradient.brandHero)
        .overlay(alignment: .topTrailing) {
            Circle()
                .fill(
                    RadialGradient(colors: [AppColors.civic.opacity(0.25), .clear],
                                   center: .center, startRadius: 0, endRadius: 80)
                )
                .frame(width: 160, height: 160)
                .offset(x: 30, y: -40)
                .allowsHitTesting(false)
        }
        .clipShape(RoundedRectangle(cornerRadius: 20))
        .shadow(color: AppColors.brandFill.opacity(0.25), radius: 10, y: 4)
        .padding(.horizontal, 12)
    }
}

struct PulseStripView: View {
    let pulse: NearPulse
    let locationLabel: String?

    var body: some View {
        HStack(spacing: 8) {
            if let label = locationLabel, !label.isEmpty {
                Image(systemName: "mappin.and.ellipse")
                    .font(.system(.caption2))
                    .foregroundStyle(.white.opacity(0.7))
                Text(label)
                    .font(.system(.caption, weight: .medium))
                    .foregroundStyle(.white.opacity(0.9))
                    .lineLimit(1)
                Text("·")
                    .foregroundStyle(.white.opacity(0.4))
            }
            if pulse.nearCount > 0 {
                Text("\(pulse.nearCount) \("issues near you".loc)")
                    .font(.system(.caption))
                    .foregroundStyle(AppColors.civic)
            } else {
                Text("\(pulse.total) \("total reports".loc)")
                    .font(.system(.caption))
                    .foregroundStyle(.white.opacity(0.7))
            }
        }
    }
}

/// Compact statewide / near-you / open-nearby stats rendered on the hero's red
/// card, replacing the standalone white pill row on the Home tab.
struct HeroStatsRow: View {
    let pulse: HomeNearPulse

    var body: some View {
        HStack(spacing: 0) {
            stat("\(pulse.statewideTotal)", "statewide".loc)
            separator
            stat("\(pulse.nearTotal)", "near you".loc)
            separator
            stat("\(pulse.nearOpen)", "open nearby".loc)
        }
    }

    private func stat(_ value: String, _ label: String) -> some View {
        VStack(spacing: 1) {
            Text(value)
                .font(.system(.headline, weight: .bold))
                .foregroundStyle(.white)
                .contentTransition(.numericText())
            Text(label)
                .font(.caption2)
                .foregroundStyle(.white.opacity(0.75))
                .lineLimit(1)
        }
        .frame(maxWidth: .infinity)
    }

    private var separator: some View {
        Rectangle()
            .fill(.white.opacity(0.2))
            .frame(width: 1, height: 26)
    }
}

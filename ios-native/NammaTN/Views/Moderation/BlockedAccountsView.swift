import SwiftUI

/// Settings screen listing the accounts the citizen has blocked, with an unblock
/// control — the management surface for App Store Review Guideline 1.2's
/// "block abusive users" requirement.
struct BlockedAccountsView: View {
    @Environment(AppDependencies.self) private var deps

    @State private var ids: [String] = []
    @State private var isLoading = true
    @State private var errorText: String?
    @State private var working: Set<String> = []

    var body: some View {
        List {
            if let errorText {
                Text(errorText).foregroundStyle(.red).font(.footnote)
            }
            ForEach(ids, id: \.self) { id in
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("Blocked account".loc)
                        Text(id)
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                            .truncationMode(.middle)
                    }
                    Spacer()
                    Button("Unblock".loc) { Task { await unblock(id) } }
                        .buttonStyle(.bordered)
                        .disabled(working.contains(id))
                }
            }
        }
        .overlay {
            if isLoading {
                ProgressView()
            } else if ids.isEmpty && errorText == nil {
                ContentUnavailableView(
                    "No blocked accounts".loc,
                    systemImage: "person.crop.circle.badge.checkmark",
                    description: Text("When you block someone, their reports and comments stop showing up for you. You haven't blocked anyone yet.".loc))
            }
        }
        .navigationTitle("Blocked accounts".loc)
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        isLoading = true
        errorText = nil
        do {
            ids = try await deps.moderationService.blockedUserIDs()
        } catch {
            errorText = "Couldn't load your blocked accounts.".loc
        }
        isLoading = false
    }

    private func unblock(_ id: String) async {
        working.insert(id)
        defer { working.remove(id) }
        do {
            try await deps.moderationService.unblock(userID: id)
            withAnimation { ids.removeAll { $0 == id } }
        } catch {
            errorText = "Couldn't unblock that account. Please try again.".loc
        }
    }
}

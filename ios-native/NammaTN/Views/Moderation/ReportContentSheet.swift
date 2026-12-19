import SwiftUI

/// A sheet that lets a citizen report a piece of user-generated content
/// (a report, a proposal, or a consultation response) as objectionable —
/// satisfying App Store Review Guideline 1.2's "report" requirement.
struct ReportContentSheet: View {
    let target: ModerationService.Target
    let targetId: String

    @Environment(AppDependencies.self) private var deps
    @Environment(\.dismiss) private var dismiss

    @State private var reason: ModerationService.Reason = .spam
    @State private var note = ""
    @State private var isSubmitting = false
    @State private var didSubmit = false
    @State private var errorText: String?

    var body: some View {
        NavigationStack {
            Form {
                if didSubmit {
                    Section {
                        Label("Thanks — our team will review this.".loc, systemImage: "checkmark.circle.fill")
                            .foregroundStyle(.green)
                    }
                } else {
                    Section("Why are you reporting this?".loc) {
                        Picker("Reason".loc, selection: $reason) {
                            ForEach(ModerationService.Reason.allCases) { r in
                                Text(r.label).tag(r)
                            }
                        }
                        .pickerStyle(.inline)
                        .labelsHidden()
                    }

                    if reason == .other {
                        Section("Tell us more".loc) {
                            TextField("Add a note (optional)".loc, text: $note, axis: .vertical)
                                .lineLimit(2...5)
                        }
                    }

                    if let errorText {
                        Section {
                            Text(errorText).foregroundStyle(.red).font(.footnote)
                        }
                    }

                    Section {
                        Text("Reports are confidential. We remove content that breaks our community rules.".loc)
                            .font(.footnote)
                            .foregroundStyle(.secondary)
                    }
                }
            }
            .navigationTitle("Report".loc)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(didSubmit ? "Done".loc : "Cancel".loc) { dismiss() }
                }
                if !didSubmit {
                    ToolbarItem(placement: .confirmationAction) {
                        Button("Submit".loc) { Task { await submit() } }
                            .disabled(isSubmitting)
                    }
                }
            }
        }
    }

    private func submit() async {
        guard !isSubmitting else { return }
        isSubmitting = true
        errorText = nil
        do {
            try await deps.moderationService.flag(
                target: target,
                targetId: targetId,
                reason: reason,
                note: note.trimmingCharacters(in: .whitespacesAndNewlines))
            withAnimation { didSubmit = true }
            // Auto-dismiss shortly after confirming.
            try? await Task.sleep(for: .seconds(1.2))
            dismiss()
        } catch {
            errorText = "Couldn't submit your report. Please try again.".loc
        }
        isSubmitting = false
    }
}

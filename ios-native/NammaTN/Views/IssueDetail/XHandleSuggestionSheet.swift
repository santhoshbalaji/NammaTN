import SwiftUI

/// §6 handle suggestions: report a wrong researched account, or suggest a missing
/// official's X handle. Our team checks every suggestion before anyone is tagged.
struct XHandleSuggestionSheet: View {
    @Bindable var vm: IssueXTrackerViewModel
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            Form {
                if let fb = vm.feedback {
                    if fb.kind == .missing {
                        Section {
                            Picker("Whose account is it?".loc, selection: binding(\.office, fallback: "other|")) {
                                ForEach(Array((vm.tracker?.missing ?? []).enumerated()), id: \.offset) { _, m in
                                    Text(m.label).tag("\(m.role)|\(m.label)")
                                }
                                Text("Someone else".loc).tag("other|")
                            }
                            if fb.office.hasPrefix("other|") {
                                TextField("e.g. Zone 6 Assistant Engineer, GCC".loc, text: binding(\.other, fallback: ""))
                                    .onChange(of: fb.other) { _, v in
                                        if v.count > 120 { vm.feedback?.other = String(v.prefix(120)) }
                                    }
                                    .accessibilityLabel("Office or official".loc)
                            }
                        } header: {
                            if fb.office.hasPrefix("other|") { Text("Office or official".loc) }
                        }
                    }
                    Section(fb.kind == .wrong ? "Correct handle (if you know it)".loc : "X handle".loc) {
                        TextField("@handle", text: binding(\.handle, fallback: ""))
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                    }
                    Section("Where did you see it? (optional link)".loc) {
                        TextField("https://", text: binding(\.source, fallback: ""))
                            .keyboardType(.URL)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                    }
                    Section("Note (optional)".loc) {
                        TextField("Note (optional)".loc, text: binding(\.note, fallback: ""), axis: .vertical)
                            .lineLimit(1...4)
                    }
                    if let err = vm.errorText {
                        Section {
                            Text(err).font(.footnote).foregroundStyle(AppColors.statusCritical)
                        }
                    }
                    Section {
                        Text("Our team checks every suggestion against official sources before anyone is tagged automatically.".loc)
                            .font(.footnote)
                            .foregroundStyle(AppColors.ink2)
                    }
                }
            }
            .navigationTitle(title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel".loc) {
                        vm.feedback = nil
                        dismiss()
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button {
                        Task { if await vm.sendFeedback() { dismiss() } }
                    } label: {
                        if vm.busy { ProgressView() } else { Text("Send to NammaTN".loc) }
                    }
                    .disabled(vm.busy)
                }
            }
            .onAppear { vm.errorText = nil }
        }
    }

    private var title: String {
        guard let fb = vm.feedback else { return "" }
        return fb.kind == .wrong
            ? "\("Report a wrong account:".loc) @\(fb.currentHandle ?? "")"
            : "Suggest an official’s X handle".loc
    }

    private func binding(_ key: WritableKeyPath<IssueXTrackerViewModel.FeedbackForm, String>,
                         fallback: String) -> Binding<String> {
        Binding(
            get: { vm.feedback?[keyPath: key] ?? fallback },
            set: { vm.feedback?[keyPath: key] = $0 }
        )
    }
}

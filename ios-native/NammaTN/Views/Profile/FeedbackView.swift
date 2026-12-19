import SwiftUI

/// "Share feedback" — private product feedback to the NammaTN team (web
/// /feedback, PR #167). Not a civic grievance: it is never sent to a department,
/// Minister, MLA or their office.
struct FeedbackView: View {
    @Environment(AppDependencies.self) private var deps
    @Environment(AuthViewModel.self) private var authVM
    @Environment(\.dismiss) private var dismiss
    @State private var vm: FeedbackViewModel?

    var body: some View {
        Group {
            if let vm {
                if !vm.isEnabled {
                    ContentUnavailableView {
                        Label("Feedback is opening soon".loc, systemImage: "bubble.left.and.text.bubble.right")
                    } description: {
                        Text("We are preparing a private way to share ideas and report problems with the platform.".loc)
                    }
                } else if let receipt = vm.receipt {
                    FeedbackReceiptView(receipt: receipt, signedIn: vm.isSignedIn) { vm.startAnother() }
                } else {
                    FeedbackFormContent(vm: vm)
                }
            } else {
                LoadingView()
            }
        }
        .navigationTitle("Share feedback".loc)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .cancellationAction) {
                Button("Close".loc) { dismiss() }
            }
        }
        .task {
            if vm == nil { vm = FeedbackViewModel(deps: deps, isSignedIn: authVM.isAuthenticated) }
        }
    }
}

private struct FeedbackFormContent: View {
    @Bindable var vm: FeedbackViewModel

    var body: some View {
        Form {
            Section {
                Text("Found a rough edge, an incorrect detail or a useful idea? Send it directly to the team building NammaTN.".loc)
                    .font(.subheadline)
                    .foregroundStyle(AppColors.ink2)
                Text("It is not sent to any government department, Minister, MLA or their office.".loc)
                    .font(.caption)
                    .foregroundStyle(AppColors.ink3)
            }

            Section("What is this about?".loc) {
                Picker("What is this about?".loc, selection: $vm.category) {
                    ForEach(FeedbackForm.Category.allCases) { c in
                        Text(c.labelKey.loc).tag(c)
                    }
                }
                .pickerStyle(.inline)
                .labelsHidden()
                Text(vm.category.hintKey.loc)
                    .font(.caption)
                    .foregroundStyle(AppColors.ink3)
            }

            Section {
                HStack(spacing: 10) {
                    ForEach(1...5, id: \.self) { n in
                        Button {
                            Haptics.selection()
                            vm.rating = n
                        } label: {
                            Image(systemName: n <= vm.rating ? "star.fill" : "star")
                                .font(.title2)
                                .foregroundStyle(n <= vm.rating ? AppColors.civic : AppColors.ink3)
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel(FeedbackForm.ratingLabelKeys[n].loc)
                        .accessibilityAddTraits(n == vm.rating ? .isSelected : [])
                    }
                    Spacer()
                }
                Text(vm.ratingLabel)
                    .font(.caption)
                    .foregroundStyle(AppColors.ink2)
            } header: {
                Text("How did NammaTN feel today?".loc)
            } footer: {
                Text("Rate your experience from 1 to 5".loc)
            }

            Section {
                TextField("Tell us what happened, what you expected, or what you would change…".loc,
                          text: $vm.message, axis: .vertical)
                    .lineLimit(5...12)
                    .sentenceCase()
                Text("\(vm.characterCount) / \(FeedbackForm.maxLength)")
                    .font(.caption2.monospacedDigit())
                    .foregroundStyle(vm.characterCount > FeedbackForm.maxLength ? AppColors.statusCritical : AppColors.ink3)
            } header: {
                Text("What should we know?".loc)
            } footer: {
                Text("Please avoid passwords, Aadhaar numbers, phone numbers or other sensitive personal information.".loc)
            }

            Section {
                if vm.isSignedIn {
                    Toggle("The NammaTN team may contact me about this feedback".loc, isOn: $vm.allowContact)
                        .tint(AppColors.brand)
                    if vm.allowContact {
                        Text("We will use the email linked to your signed-in account only for this feedback.".loc)
                            .font(.caption)
                            .foregroundStyle(AppColors.ink3)
                    }
                } else {
                    Label("Submitting anonymously".loc, systemImage: "person.fill.questionmark")
                        .foregroundStyle(AppColors.ink2)
                    Text("No account or email will be attached. Sign in first if you want status updates and a reply.".loc)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink3)
                }
                Label("Your message is visible only to authorised NammaTN administrators.".loc, systemImage: "lock.fill")
                    .font(.caption)
                    .foregroundStyle(AppColors.ink3)
            }

            Section {
                if let err = vm.errorMessage {
                    Text(err)
                        .font(.caption)
                        .foregroundStyle(AppColors.statusCritical)
                }
                Button {
                    Haptics.tap()
                    Task { await vm.submit() }
                } label: {
                    HStack {
                        if vm.isSubmitting { ProgressView().tint(.white) }
                        Text(vm.isSubmitting ? "Sending…".loc : "Send feedback".loc)
                            .fontWeight(.semibold)
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 6)
                }
                .buttonStyle(.borderedProminent)
                .tint(AppColors.brandFill)
                .disabled(vm.isSubmitting)
                .listRowBackground(Color.clear)
                .listRowInsets(EdgeInsets())
            }
        }
    }
}

private struct FeedbackReceiptView: View {
    let receipt: API.ProductFeedbackReceipt
    let signedIn: Bool
    let onAnother: () -> Void

    var body: some View {
        VStack(spacing: 16) {
            Image(systemName: "checkmark.circle.fill")
                .font(.system(size: 48))
                .foregroundStyle(AppColors.statusResolved)
            Text("Thank you for helping us improve.".loc)
                .font(.title3.weight(.bold))
                .foregroundStyle(AppColors.ink)
                .multilineTextAlignment(.center)
            VStack(spacing: 4) {
                Text("Your reference number is".loc)
                    .font(.subheadline)
                    .foregroundStyle(AppColors.ink2)
                Text(receipt.referenceCode)
                    .font(.title2.monospaced().weight(.semibold))
                    .foregroundStyle(AppColors.ink)
                    .textSelection(.enabled)
            }
            Text(signedIn
                 ? "We will notify you when the team responds.".loc
                 : "Save this number for your records. Anonymous feedback cannot receive a reply in this first release.".loc)
                .font(.footnote)
                .foregroundStyle(AppColors.ink3)
                .multilineTextAlignment(.center)
            Button("Share more feedback".loc, action: onAnother)
                .buttonStyle(.bordered)
                .tint(AppColors.brand)
        }
        .padding(24)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(AppColors.page)
    }
}

import SwiftUI

/// Email / password sign-in reserved for staff and admin accounts.
/// Citizens sign in with Google from `LoginView`; there is no public
/// registration (mirrors the web app's separate /admin-login page).
struct StaffLoginView: View {
    @Environment(AuthViewModel.self) private var authVM
    @State private var email = ""
    @State private var password = ""
    @State private var isLoading = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                VStack(alignment: .leading, spacing: 6) {
                    Text("Staff sign in".loc)
                        .font(.title2.weight(.bold))
                        .foregroundStyle(AppColors.ink)
                    Text("Email and password sign-in is for staff and admin accounts only. If you're a citizen, go back and continue with Google.".loc)
                        .font(.subheadline)
                        .foregroundStyle(AppColors.ink2)
                }

                VStack(spacing: 12) {
                    TextField("Email address".loc, text: $email)
                        .keyboardType(.emailAddress)
                        .textContentType(.emailAddress)
                        .autocapitalization(.none)
                        .disableAutocorrection(true)
                        .textFieldStyle(.roundedBorder)
                    SecureField("Password".loc, text: $password)
                        .textContentType(.password)
                        .textFieldStyle(.roundedBorder)
                }

                if let err = authVM.errorMessage {
                    Text(err)
                        .font(.callout)
                        .foregroundStyle(.red)
                        .multilineTextAlignment(.leading)
                }

                Button {
                    Task {
                        Haptics.tap()
                        isLoading = true
                        await authVM.login(email: email, password: password)
                        isLoading = false
                    }
                } label: {
                    HStack {
                        if isLoading { ProgressView().tint(.white) }
                        Text(isLoading ? "Signing in…".loc : "Sign in".loc)
                            .fontWeight(.semibold)
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 14)
                }
                .buttonStyle(.borderedProminent)
                .tint(AppColors.brandFill)
                .disabled(email.isEmpty || password.isEmpty || isLoading)

                Spacer()
            }
            .padding(24)
        }
        .background(AppColors.page)
        .navigationTitle("Staff login".loc)
        .navigationBarTitleDisplayMode(.inline)
        .onAppear { authVM.errorMessage = nil }
    }
}

import SwiftUI

struct IssueIDWrapper: Identifiable {
    let id: Int
}

extension View {
    // textCapitalization is deprecated in iOS 16+; this adapter keeps call-sites clean.
    func sentenceCase() -> some View {
        self.textInputAutocapitalization(.sentences)
    }
}

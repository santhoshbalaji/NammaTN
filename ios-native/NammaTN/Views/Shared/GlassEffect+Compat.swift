import SwiftUI

/// Applies the iOS 26 Liquid Glass material to a floating control/navigation
/// surface, falling back to a translucent system material on iOS 17–25 so the
/// same call site works on every supported OS.
///
/// Implemented as a `ViewModifier` so call sites get a concrete
/// `ModifiedContent` back (the type-checker resolves trailing modifiers more
/// reliably than an opaque `@ViewBuilder` return in large view bodies).
struct GlassControl<ClipShape: Shape>: ViewModifier {
    let shape: ClipShape

    func body(content: Content) -> some View {
        if #available(iOS 26.0, *) {
            content.glassEffect(.regular, in: shape)
        } else {
            content.background(.regularMaterial, in: shape)
        }
    }
}

extension View {
    /// Use only on the navigation/control layer (floating buttons, control
    /// clusters, action bars) — never on content such as lists or media, and
    /// never nest one glass surface inside another (group siblings in a
    /// `GlassEffectContainer` instead).
    func glassControl<ClipShape: Shape>(in shape: ClipShape) -> some View {
        modifier(GlassControl(shape: shape))
    }
}

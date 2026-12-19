import UIKit

// Consistent haptic vocabulary using CoreHaptics via UIKit convenience APIs.
// Native TrueHaptics — much more precise than Flutter's HapticFeedback.
enum Haptics {
    static func selection()  { UISelectionFeedbackGenerator().selectionChanged() }
    static func tap()        { UIImpactFeedbackGenerator(style: .light).impactOccurred() }
    static func success()    { UINotificationFeedbackGenerator().notificationOccurred(.success) }
    static func warning()    { UINotificationFeedbackGenerator().notificationOccurred(.warning) }
    static func error()      { UINotificationFeedbackGenerator().notificationOccurred(.error) }
}

import WidgetKit
import SwiftUI

// The widget extension's entry point. Exposes both the home-screen timeline widget
// ("My reports" + near pulse) and the open-report Live Activity.
@main
struct NammaTNWidgetBundle: WidgetBundle {
    var body: some Widget {
        ReportsWidget()
        ReportLiveActivity()
    }
}

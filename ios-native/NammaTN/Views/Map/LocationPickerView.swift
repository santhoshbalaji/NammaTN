import SwiftUI
import MapKit

struct LocationPickerView: View {
    let onPick: (Double, Double) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var position = MapCameraPosition.region(MKCoordinateRegion(
        center: CLLocationCoordinate2D(latitude: 11.1271, longitude: 78.6569),
        span: MKCoordinateSpan(latitudeDelta: 0.05, longitudeDelta: 0.05)
    ))
    @State private var pickedCoord = CLLocationCoordinate2D(latitude: 11.1271, longitude: 78.6569)

    var body: some View {
        ZStack {
            MapReader { proxy in
                Map(position: $position)
                    .onTapGesture { point in
                        if let coord = proxy.convert(point, from: .local) {
                            pickedCoord = coord
                        }
                    }
            }

            // Fixed crosshair
            Image(systemName: "plus.circle.fill")
                .font(.system(size: 36))
                .foregroundStyle(AppColors.brand)
                .shadow(radius: 4)

            // Pin at picked location shown via overlay
            VStack {
                Spacer()
                PickerCard(
                    coord: pickedCoord,
                    onCancel: { dismiss() },
                    onUse: { onPick(pickedCoord.latitude, pickedCoord.longitude) }
                )
            }
        }
        .navigationTitle("Pick location".loc)
        .navigationBarTitleDisplayMode(.inline)
        .onChange(of: position) { _, newPos in
            if let region = newPos.region {
                pickedCoord = region.center
            }
        }
    }
}

private struct PickerCard: View {
    let coord: CLLocationCoordinate2D
    let onCancel: () -> Void
    let onUse: () -> Void

    var body: some View {
        VStack(spacing: 12) {
            Text("Tap the map to place the pin".loc)
                .font(.subheadline)
                .foregroundStyle(AppColors.ink2)
            Text(String(format: "Lat %.5f, Lng %.5f", coord.latitude, coord.longitude))
                .font(.caption.monospacedDigit())
                .foregroundStyle(AppColors.ink3)
            HStack(spacing: 12) {
                Button("Cancel".loc, action: onCancel)
                    .buttonStyle(.bordered)
                    .tint(AppColors.ink3)
                Button("Use this location".loc, action: onUse)
                    .buttonStyle(.borderedProminent)
                    .tint(AppColors.brandFill)
            }
        }
        .padding(20)
        .glassControl(in: RoundedRectangle(cornerRadius: 20))
        .padding(.horizontal, 16)
        .padding(.bottom, 20)
    }
}

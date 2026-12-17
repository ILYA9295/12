import SwiftUI

struct OfflineReadOnlyBanner: View {
    var body: some View {
        Label("Offline. Saved content is read-only. Actions are unavailable.", systemImage: "wifi.slash")
            .font(.callout)
            .frame(maxWidth: .infinity, minHeight: TouchTarget.minimum)
            .padding(.horizontal)
            .background(.regularMaterial)
            .accessibilityAddTraits(.isStaticText)
    }
}

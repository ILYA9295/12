import SwiftUI

enum AccessibilityIdentifiers {
    static let discoveryTab = "discovery-tab"
    static let matchesTab = "matches-tab"
    static let settingsTab = "settings-tab"
    static let connectionStatus = "connection-status"
    static let refreshButton = "refresh-button"
}

struct AccessibleButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .frame(minWidth: TouchTarget.minimum, minHeight: TouchTarget.minimum)
            .padding(.horizontal, 16)
            .background(.tint, in: RoundedRectangle(cornerRadius: 12))
            .foregroundStyle(.white)
            .opacity(configuration.isPressed ? 0.7 : 1)
            .contentShape(Rectangle())
    }
}

private struct OfflineCommandModifier: ViewModifier {
    @EnvironmentObject private var network: NetworkMonitor

    func body(content: Content) -> some View {
        content
            .disabled(!OfflinePolicy.commandsAvailable(isOnline: network.isOnline))
            .accessibilityHint(network.isOnline ? "" : "Available when online")
    }
}

extension View {
    func offlineCommand() -> some View {
        modifier(OfflineCommandModifier())
    }
}

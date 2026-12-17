import SwiftUI

struct RootTabView: View {
    let environment: AppEnvironment
    @EnvironmentObject private var network: NetworkMonitor

    var body: some View {
        TabView {
            NavigationStack {
                FoundationEmptyView(title: "discovery.title")
            }
            .tabItem {
                Label("Discovery", systemImage: "sparkles")
            }
            .accessibilityIdentifier(AccessibilityIdentifiers.discoveryTab)

            NavigationStack {
                FoundationEmptyView(title: "matches.title")
            }
            .tabItem {
                Label("Matches", systemImage: "heart")
            }
            .accessibilityIdentifier(AccessibilityIdentifiers.matchesTab)

            NavigationStack {
                ConnectionStatusView(environment: environment)
            }
            .tabItem {
                Label("Settings", systemImage: "gearshape")
            }
            .accessibilityIdentifier(AccessibilityIdentifiers.settingsTab)
        }
        .overlay(alignment: .top) {
            if !network.isOnline {
                OfflineReadOnlyBanner()
            }
        }
        .privacyShield()
    }
}

private struct FoundationEmptyView: View {
    let title: String

    var body: some View {
        ScrollView {
            VStack(spacing: 16) {
                Text(LocalizedStringKey(title))
                    .font(.largeTitle)
                    .accessibilityAddTraits(.isHeader)
                Text("No content available")
                    .font(.body)
                    .foregroundStyle(.secondary)
            }
            .frame(maxWidth: .infinity)
            .padding()
        }
        .navigationTitle(Text(LocalizedStringKey(title)))
    }
}

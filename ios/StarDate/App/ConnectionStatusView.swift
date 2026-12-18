import SwiftUI

struct ConnectionStatusView: View {
    let environment: AppEnvironment
    @EnvironmentObject private var network: NetworkMonitor
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var state = State.idle

    private enum State: Equatable {
        case idle
        case loading
        case ready(String)
        case unavailable
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                Text("Backend connection")
                    .font(.largeTitle)
                    .accessibilityAddTraits(.isHeader)
                statusText
                    .font(.body)
                    .accessibilityIdentifier(AccessibilityIdentifiers.connectionStatus)
                Button {
                    Task { await refresh() }
                } label: {
                    Label("Refresh", systemImage: "arrow.clockwise")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(AccessibleButtonStyle())
                .offlineCommand()
                .disabled(state == .loading)
                .accessibilityHint("Checks the backend when online")
                .accessibilityIdentifier(AccessibilityIdentifiers.refreshButton)
            }
            .padding()
        }
        .task { await refresh() }
        .onChange(of: network.isOnline) { _, online in
            if online {
                Task { await refresh() }
            }
        }
    }

    @ViewBuilder
    private var statusText: some View {
        switch state {
        case .idle:
            Text("Not checked")
        case .loading:
            Text("Checking connection")
        case .ready(let serverTime):
            Text("Connected. Server time: \(serverTime)")
        case .unavailable:
            Text("Unavailable. Try again later.")
        }
    }

    private func refresh() async {
        guard network.isOnline, let client = environment.apiClient else {
            state = .unavailable
            return
        }
        state = .loading
        do {
            let response = try await client.healthReady()
            updateState(.ready(response.serverTime))
        } catch {
            updateState(.unavailable)
        }
    }

    private func updateState(_ newState: State) {
        if MotionPolicy.shouldAnimate(reduceMotion: reduceMotion) {
            withAnimation(.default) { state = newState }
        } else {
            state = newState
        }
    }
}

import SwiftUI

private struct PrivacyShieldModifier: ViewModifier {
    @Environment(\.scenePhase) private var scenePhase

    func body(content: Content) -> some View {
        content.overlay {
            if PrivacyShieldPolicy.shouldShield(for: sceneState) {
                PrivacyShieldView()
                    .transition(.opacity)
            }
        }
    }

    private var sceneState: SceneState {
        switch scenePhase {
        case .active:
            return .active
        case .inactive:
            return .inactive
        case .background:
            return .background
        @unknown default:
            return .background
        }
    }
}

private struct PrivacyShieldView: View {
    var body: some View {
        ZStack {
            Color(.systemBackground)
                .ignoresSafeArea()
            VStack(spacing: 12) {
                Image(systemName: "lock.shield")
                    .font(.largeTitle)
                Text("StarDate")
                    .font(.title)
            }
            .accessibilityElement(children: .combine)
            .accessibilityLabel("Protected content")
        }
    }
}

extension View {
    func privacyShield() -> some View {
        modifier(PrivacyShieldModifier())
    }
}

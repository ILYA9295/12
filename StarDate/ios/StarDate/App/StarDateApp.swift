import SwiftUI

@main
struct StarDateApp: App {
    @StateObject private var network = NetworkMonitor()
    private let environment = AppEnvironment.live()

    var body: some Scene {
        WindowGroup {
            RootTabView(environment: environment)
                .environmentObject(network)
        }
    }
}

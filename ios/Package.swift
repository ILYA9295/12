// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "StarDateCore",
    defaultLocalization: "en",
    platforms: [.iOS(.v17)],
    products: [.library(name: "StarDateCore", targets: ["StarDateCore"])],
    targets: [
        .target(
            name: "StarDateCore",
            path: "StarDate",
            exclude: ["App", "Core/Accessibility", "Core/Storage", "Core/Networking/NetworkMonitor.swift"],
            sources: ["Core/Networking/APIClient.swift", "Core/Primitives"]
        ),
        .testTarget(
            name: "StarDateCoreTests",
            dependencies: ["StarDateCore"],
            path: "StarDateTests",
            exclude: ["KeychainAndCacheTests.swift"],
            sources: ["APIClientTests.swift", "FoundationPolicyTests.swift"]
        )
    ]
)

import XCTest
@testable import StarDate

final class KeychainAndCacheTests: XCTestCase {
    func testKeychainRoundTrip() throws {
        let store = KeychainStore(service: "app.stardate.tests.\(UUID().uuidString)")
        defer { try? store.delete(account: "refresh") }
        let value = Data("synthetic-token".utf8)
        try store.save(value, account: "refresh")
        XCTAssertEqual(try store.read(account: "refresh"), value)
        try store.delete(account: "refresh")
        XCTAssertNil(try store.read(account: "refresh"))
    }

    func testProtectedCacheRoundTripAndAttributes() async throws {
        let directory = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let cache = ProtectedFileCache(directory: directory)
        try await cache.save(Data("cached".utf8), key: "profile.json")
        let value = try await cache.read(key: "profile.json")
        XCTAssertEqual(value, Data("cached".utf8))
        let attributes = try FileManager.default.attributesOfItem(atPath: directory.appendingPathComponent("profile.json").path)
        XCTAssertEqual(attributes[.protectionKey] as? FileProtectionType, .complete)
        try await cache.delete(key: "profile.json")
        XCTAssertNil(try await cache.read(key: "profile.json"))
    }
}

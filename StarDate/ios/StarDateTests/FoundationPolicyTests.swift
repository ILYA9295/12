import XCTest
#if SWIFT_PACKAGE
@testable import StarDateCore
#else
@testable import StarDate
#endif

final class FoundationPolicyTests: XCTestCase {
    func testOfflineCommandsAreUnavailable() {
        XCTAssertFalse(OfflinePolicy.commandsAvailable(isOnline: false))
        XCTAssertTrue(OfflinePolicy.commandsAvailable(isOnline: true))
    }

    func testOfflineReadOnlyModes() {
        XCTAssertEqual(OfflinePolicy.readMode(isOnline: false, hasCachedContent: true), .offlineCached)
        XCTAssertEqual(OfflinePolicy.readMode(isOnline: false, hasCachedContent: false), .offlineEmpty)
        XCTAssertEqual(OfflinePolicy.readMode(isOnline: true, hasCachedContent: false), .online)
    }

    func testAccessibilityAndMotionPolicies() {
        XCTAssertEqual(TouchTarget.minimum, 44)
        XCTAssertFalse(MotionPolicy.shouldAnimate(reduceMotion: true))
        XCTAssertTrue(MotionPolicy.shouldAnimate(reduceMotion: false))
    }

    func testPrivacyShieldPolicy() {
        XCTAssertFalse(PrivacyShieldPolicy.shouldShield(for: .active))
        XCTAssertTrue(PrivacyShieldPolicy.shouldShield(for: .inactive))
        XCTAssertTrue(PrivacyShieldPolicy.shouldShield(for: .background))
    }
}

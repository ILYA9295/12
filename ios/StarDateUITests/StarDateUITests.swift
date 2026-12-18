import XCTest

@MainActor
final class StarDateUITests: XCTestCase {
    func testNavigationAndAccessibleRefreshControl() {
        let app = XCUIApplication()
        app.launch()

        XCTAssertTrue(app.tabBars.buttons["Discovery"].exists)
        app.tabBars.buttons["Matches"].tap()
        XCTAssertTrue(app.navigationBars["Matches"].exists)
        app.tabBars.buttons["Settings"].tap()
        let refresh = app.buttons["refresh-button"]
        XCTAssertTrue(refresh.waitForExistence(timeout: 5))
        XCTAssertGreaterThanOrEqual(refresh.frame.height, 44)
        XCTAssertTrue(app.staticTexts["connection-status"].exists)
    }
}

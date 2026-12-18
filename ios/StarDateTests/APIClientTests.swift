import XCTest
import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif
#if SWIFT_PACKAGE
@testable import StarDateCore
#else
@testable import StarDate
#endif

final class APIClientTests: XCTestCase {
    func testHealthResponseAndRequestID() async throws {
        let body = Data(#"{"status":"OK","server_time":"2026-12-16T08:00:00Z"}"#.utf8)
        let transport = StubTransport(status: 200, body: body)
        let client = URLSessionAPIClient(
            configuration: APIClientConfiguration(baseURL: URL(string: "https://example.com/api/v1")!),
            transport: transport
        )

        let response = try await client.healthLive()

        XCTAssertEqual(response.status, "OK")
        XCTAssertEqual(response.serverTime, "2026-12-16T08:00:00Z")
        let request = await transport.lastRequest
        XCTAssertEqual(request?.url?.path, "/api/v1/health/live")
        XCTAssertNotNil(request?.value(forHTTPHeaderField: "X-Request-ID"))
    }

    func testSafeServerError() async {
        let body = Data(#"{"error":{"code":"UNAVAILABLE","request_id":"test-1","server_time":"2026-12-16T08:00:00Z"}}"#.utf8)
        let transport = StubTransport(status: 503, body: body)
        let client = URLSessionAPIClient(
            configuration: APIClientConfiguration(baseURL: URL(string: "https://example.com/api/v1")!),
            transport: transport
        )

        do {
            _ = try await client.healthReady()
            XCTFail("Expected a server error")
        } catch let error as APIError {
            XCTAssertEqual(error, .requestFailed(status: 503, code: "UNAVAILABLE"))
        } catch {
            XCTFail("Unexpected error: \(error)")
        }
    }
}

actor StubTransport: HTTPTransport {
    private let status: Int
    private let body: Data
    private(set) var lastRequest: URLRequest?

    init(status: Int, body: Data) {
        self.status = status
        self.body = body
    }

    func data(for request: URLRequest) async throws -> (Data, URLResponse) {
        lastRequest = request
        let response = HTTPURLResponse(
            url: request.url!,
            statusCode: status,
            httpVersion: nil,
            headerFields: nil
        )!
        return (body, response)
    }
}

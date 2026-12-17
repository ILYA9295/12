import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

public struct HealthResponse: Codable, Equatable, Sendable {
    public let status: String
    public let serverTime: String

    enum CodingKeys: String, CodingKey {
        case status
        case serverTime = "server_time"
    }
}

public struct APIErrorEnvelope: Codable, Equatable, Sendable {
    public struct Detail: Codable, Equatable, Sendable {
        public let code: String
        public let requestID: String
        public let serverTime: String

        enum CodingKeys: String, CodingKey {
            case code
            case requestID = "request_id"
            case serverTime = "server_time"
        }
    }

    public let error: Detail
}

public enum APIError: Error, Equatable {
    case bodyTooLarge
    case invalidResponse
    case requestFailed(status: Int, code: String?)
}

public struct APIClientConfiguration: Sendable {
    public let baseURL: URL
    public let timeout: TimeInterval
    public let maximumBodyBytes: Int

    public init(baseURL: URL, timeout: TimeInterval = 10, maximumBodyBytes: Int = 1_048_576) {
        self.baseURL = baseURL
        self.timeout = timeout
        self.maximumBodyBytes = maximumBodyBytes
    }
}

public protocol HTTPTransport: Sendable {
    func data(for request: URLRequest) async throws -> (Data, URLResponse)
}

public struct URLSessionTransport: HTTPTransport, @unchecked Sendable {
    private let session: URLSession

    public init(session: URLSession = .shared) {
        self.session = session
    }

    public func data(for request: URLRequest) async throws -> (Data, URLResponse) {
        try await session.data(for: request)
    }
}

public protocol APIClienting: Sendable {
    func healthLive() async throws -> HealthResponse
    func healthReady() async throws -> HealthResponse
}

public actor URLSessionAPIClient: APIClienting {
    private let configuration: APIClientConfiguration
    private let transport: any HTTPTransport

    public init(configuration: APIClientConfiguration, transport: any HTTPTransport = URLSessionTransport()) {
        self.configuration = configuration
        self.transport = transport
    }

    public func healthLive() async throws -> HealthResponse {
        try await get("health/live")
    }

    public func healthReady() async throws -> HealthResponse {
        try await get("health/ready")
    }

    public func get<Response: Decodable>(_ path: String) async throws -> Response {
        var request = URLRequest(url: configuration.baseURL.appendingPathComponent(path))
        request.httpMethod = "GET"
        request.timeoutInterval = configuration.timeout
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue(UUID().uuidString, forHTTPHeaderField: "X-Request-ID")
        return try await perform(request)
    }

    public func post<Body: Encodable, Response: Decodable>(_ path: String, body: Body) async throws -> Response {
        let data = try JSONEncoder().encode(body)
        guard data.count <= configuration.maximumBodyBytes else {
            throw APIError.bodyTooLarge
        }
        var request = URLRequest(url: configuration.baseURL.appendingPathComponent(path))
        request.httpMethod = "POST"
        request.timeoutInterval = configuration.timeout
        request.httpBody = data
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.setValue(UUID().uuidString, forHTTPHeaderField: "X-Request-ID")
        return try await perform(request)
    }

    private func perform<Response: Decodable>(_ request: URLRequest) async throws -> Response {
        let (data, response) = try await transport.data(for: request)
        guard let http = response as? HTTPURLResponse else {
            throw APIError.invalidResponse
        }
        guard (200..<300).contains(http.statusCode) else {
            let envelope = try? JSONDecoder().decode(APIErrorEnvelope.self, from: data)
            throw APIError.requestFailed(status: http.statusCode, code: envelope?.error.code)
        }
        return try JSONDecoder().decode(Response.self, from: data)
    }
}

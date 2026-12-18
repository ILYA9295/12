import Foundation

struct AppEnvironment {
    let apiClient: (any APIClienting)?
    let credentials: any CredentialStoring
    let cache: any ProtectedCaching

    @MainActor
    static func live() -> AppEnvironment {
        let cacheDirectory = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("StarDateCache", isDirectory: true)
        let cache = try? ProtectedFileCache(directory: cacheDirectory)
        return AppEnvironment(
            apiClient: makeClient(),
            credentials: KeychainStore(),
            cache: cache ?? UnavailableCache()
        )
    }

    private static func makeClient() -> (any APIClienting)? {
        guard let value = Bundle.main.object(forInfoDictionaryKey: "API_BASE_URL") as? String,
              let url = URL(string: value),
              let scheme = url.scheme?.lowercased(),
              scheme == "https" || (scheme == "http" && url.host == "localhost") else {
            return nil
        }
        return URLSessionAPIClient(configuration: APIClientConfiguration(baseURL: url))
    }
}

private actor UnavailableCache: ProtectedCaching {
    func save(_ data: Data, key: String) throws {
        throw ProtectedCacheError.unavailable
    }

    func read(key: String) throws -> Data? {
        throw ProtectedCacheError.unavailable
    }

    func delete(key: String) throws {
        throw ProtectedCacheError.unavailable
    }
}

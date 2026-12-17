import Foundation

public enum ProtectedCacheError: Error {
    case invalidKey
    case unavailable
}

public protocol ProtectedCaching {
    func save(_ data: Data, key: String) async throws
    func read(key: String) async throws -> Data?
    func delete(key: String) async throws
}

public actor ProtectedFileCache: ProtectedCaching {
    private let directory: URL
    private let fileManager = FileManager.default

    public init(directory: URL) throws {
        self.directory = directory
        try fileManager.createDirectory(
            at: directory,
            withIntermediateDirectories: true,
            attributes: [.protectionKey: FileProtectionType.complete]
        )
        try excludeFromBackup(directory)
    }

    public func save(_ data: Data, key: String) throws {
        let target = try url(for: key)
        try data.write(to: target, options: [.atomic, .completeFileProtection])
        try fileManager.setAttributes([.protectionKey: FileProtectionType.complete], ofItemAtPath: target.path)
        try excludeFromBackup(target)
    }

    public func read(key: String) throws -> Data? {
        let target = try url(for: key)
        guard fileManager.fileExists(atPath: target.path) else {
            return nil
        }
        return try Data(contentsOf: target)
    }

    public func delete(key: String) throws {
        let target = try url(for: key)
        if fileManager.fileExists(atPath: target.path) {
            try fileManager.removeItem(at: target)
        }
    }

    private func url(for key: String) throws -> URL {
        let allowed = CharacterSet.alphanumerics.union(CharacterSet(charactersIn: ".-_"))
        guard !key.isEmpty, key.count <= 128, key.unicodeScalars.allSatisfy(allowed.contains) else {
            throw ProtectedCacheError.invalidKey
        }
        return directory.appendingPathComponent(key)
    }

    private func excludeFromBackup(_ url: URL) throws {
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        try url.setResourceValues(values)
    }
}

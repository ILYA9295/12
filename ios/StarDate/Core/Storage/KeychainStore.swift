import Foundation
import Security

public enum KeychainError: Error, Equatable {
    case invalidAccount
    case unexpectedStatus(OSStatus)
}

public protocol CredentialStoring {
    func save(_ data: Data, account: String) throws
    func read(account: String) throws -> Data?
    func delete(account: String) throws
}

public final class KeychainStore: CredentialStoring {
    private let service: String

    public init(service: String = "app.stardate.credentials") {
        self.service = service
    }

    public func save(_ data: Data, account: String) throws {
        let query = try baseQuery(account: account)
        var attributes = query
        attributes[kSecValueData as String] = data
        attributes[kSecAttrAccessible as String] = kSecAttrAccessibleWhenUnlockedThisDeviceOnly
        let status = SecItemAdd(attributes as CFDictionary, nil)
        if status == errSecDuplicateItem {
            let update = [
                kSecValueData as String: data,
                kSecAttrAccessible as String: kSecAttrAccessibleWhenUnlockedThisDeviceOnly
            ] as CFDictionary
            try check(SecItemUpdate(query as CFDictionary, update))
            return
        }
        try check(status)
    }

    public func read(account: String) throws -> Data? {
        var query = try baseQuery(account: account)
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var result: CFTypeRef?
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        if status == errSecItemNotFound {
            return nil
        }
        try check(status)
        return result as? Data
    }

    public func delete(account: String) throws {
        let status = SecItemDelete(try baseQuery(account: account) as CFDictionary)
        if status != errSecItemNotFound {
            try check(status)
        }
    }

    private func baseQuery(account: String) throws -> [String: Any] {
        guard !account.isEmpty, account.count <= 128 else {
            throw KeychainError.invalidAccount
        }
        return [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecAttrSynchronizable as String: false
        ]
    }

    private func check(_ status: OSStatus) throws {
        guard status == errSecSuccess else {
            throw KeychainError.unexpectedStatus(status)
        }
    }
}

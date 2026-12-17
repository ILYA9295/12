import Foundation

public enum ReadMode: Equatable, Sendable {
    case online
    case offlineCached
    case offlineEmpty
}

public enum OfflinePolicy {
    public static func commandsAvailable(isOnline: Bool) -> Bool {
        isOnline
    }

    public static func readMode(isOnline: Bool, hasCachedContent: Bool) -> ReadMode {
        if isOnline {
            return .online
        }
        return hasCachedContent ? .offlineCached : .offlineEmpty
    }
}

public enum TouchTarget {
    public static let minimum = 44.0
}

public enum MotionPolicy {
    public static func shouldAnimate(reduceMotion: Bool) -> Bool {
        !reduceMotion
    }
}

public enum SceneState: Sendable {
    case active
    case inactive
    case background
}

public enum PrivacyShieldPolicy {
    public static func shouldShield(for state: SceneState) -> Bool {
        state != .active
    }
}

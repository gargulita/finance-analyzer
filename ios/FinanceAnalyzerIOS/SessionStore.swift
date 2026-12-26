import Foundation
import Combine

@MainActor
final class SessionStore: ObservableObject {
    @Published private(set) var token: String?
    @Published private(set) var expiresAt: Date?
    @Published private(set) var role: String?
    @Published private(set) var userID: Int64?

    let logoutPublisher = PassthroughSubject<Void, Never>()

    private enum Keys {
        static let token = "accessToken"
        static let expiresAt = "expiresAt"
        static let role = "role"
        static let userID = "userID"
    }

    init() {
        token = UserDefaults.standard.string(forKey: Keys.token)
        expiresAt = UserDefaults.standard.object(forKey: Keys.expiresAt) as? Date
        role = UserDefaults.standard.string(forKey: Keys.role)

        if UserDefaults.standard.object(forKey: Keys.userID) != nil {
            userID = Int64(UserDefaults.standard.integer(forKey: Keys.userID))
        }

        if let expiresAt, expiresAt <= Date() {
            clear()
        }
    }

    var isAuthorized: Bool {
        guard let token, !token.isEmpty else { return false }
        guard let expiresAt else { return true }
        return expiresAt > Date()
    }

    var tokenOrThrow: String {
        get throws {
            guard let token, !token.isEmpty else { throw APIError.missingToken }
            return token
        }
    }

    func save(token: String, expiresAt: Date, role: String?) {
        let payload = decodePayload(from: token)

        self.token = token
        self.expiresAt = expiresAt
        self.role = role ?? payload?.role
        self.userID = payload?.resolvedUserID

        UserDefaults.standard.set(token, forKey: Keys.token)
        UserDefaults.standard.set(expiresAt, forKey: Keys.expiresAt)
        UserDefaults.standard.set(self.role, forKey: Keys.role)

        if let userID {
            UserDefaults.standard.set(Int(userID), forKey: Keys.userID)
        }
    }

    func logout() {
        clear()
        logoutPublisher.send(())
    }

    private func clear() {
        token = nil
        expiresAt = nil
        role = nil
        userID = nil

        UserDefaults.standard.removeObject(forKey: Keys.token)
        UserDefaults.standard.removeObject(forKey: Keys.expiresAt)
        UserDefaults.standard.removeObject(forKey: Keys.role)
        UserDefaults.standard.removeObject(forKey: Keys.userID)
    }

    private func decodePayload(from token: String) -> JWTPayload? {
        let parts = token.split(separator: ".")
        guard parts.count >= 2 else { return nil }

        var payload = String(parts[1])
        payload = payload.replacingOccurrences(of: "-", with: "+")
        payload = payload.replacingOccurrences(of: "_", with: "/")

        while payload.count % 4 != 0 {
            payload.append("=")
        }

        guard let data = Data(base64Encoded: payload) else { return nil }
        return try? JSONDecoder().decode(JWTPayload.self, from: data)
    }
}

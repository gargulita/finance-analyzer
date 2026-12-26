import Foundation

enum TransactionType: String, Codable, CaseIterable, Identifiable {
    case income
    case expense

    var id: String { rawValue }

    var title: String {
        switch self {
        case .income:
            return "Доход"
        case .expense:
            return "Расход"
        }
    }
}

struct TokenPair: Codable {
    let accessToken: String
    let expiresAt: Date

    enum CodingKeys: String, CodingKey {
        case accessToken = "access_token"
        case expiresAt = "expires_at"
    }
}

struct User: Codable, Identifiable, Hashable {
    let id: Int64
    let email: String
    let role: String
    let createdAt: Date?
    let updatedAt: Date?

    enum CodingKeys: String, CodingKey {
        case id
        case email
        case role
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
}

struct FinanceTransaction: Codable, Identifiable, Hashable {
    let id: Int64
    let userID: Int64
    let type: TransactionType
    let category: String
    let amountCents: Int64
    let currency: String
    let occurredAt: Date
    let note: String
    let createdAt: Date?
    let updatedAt: Date?

    enum CodingKeys: String, CodingKey {
        case id
        case userID = "user_id"
        case type
        case category
        case amountCents = "amount_cents"
        case currency
        case occurredAt = "occurred_at"
        case note
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
}

struct Budget: Codable, Identifiable, Hashable {
    let id: Int64
    let userID: Int64
    let month: String
    let category: String
    let limitCents: Int64
    let currency: String
    let createdAt: Date?
    let updatedAt: Date?

    enum CodingKeys: String, CodingKey {
        case id
        case userID = "user_id"
        case month
        case category
        case limitCents = "limit_cents"
        case currency
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
}

struct Report: Codable, Identifiable, Hashable {
    let id: Int64
    let userID: Int64
    let month: String
    let totalIncomeCents: Int64
    let totalExpenseCents: Int64
    let expensesByCategory: [String: Int64]
    let createdAt: Date?
    let updatedAt: Date?

    enum CodingKeys: String, CodingKey {
        case id
        case userID = "user_id"
        case month
        case totalIncomeCents = "total_income_cents"
        case totalExpenseCents = "total_expense_cents"
        case expensesByCategory = "expenses_by_category"
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
}

struct ListResponse<T: Codable>: Codable {
    let items: [T]
    let total: Int
    let limit: Int
    let offset: Int
}

struct APIErrorResponse: Codable {
    let code: String
    let message: String
}

struct JWTPayload: Codable {
    let userID: Int64?
    let id: Int64?
    let sub: String?
    let role: String?

    var resolvedUserID: Int64? {
        if let userID {
            return userID
        }

        if let id {
            return id
        }

        if let sub, let parsed = Int64(sub) {
            return parsed
        }

        return nil
    }

    enum CodingKeys: String, CodingKey {
        case userID = "user_id"
        case id
        case sub
        case role
    }
}

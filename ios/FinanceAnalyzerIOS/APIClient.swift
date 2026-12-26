import Foundation

enum APIError: LocalizedError {
    case invalidURL
    case missingToken
    case badStatus(Int, String)
    case decodingFailed
    case transport(Error)

    var errorDescription: String? {
        switch self {
        case .invalidURL:
            return "Некорректный URL."
        case .missingToken:
            return "Нет токена авторизации."
        case .badStatus(_, let message):
            return message
        case .decodingFailed:
            return "Не удалось прочитать ответ сервера."
        case .transport(let error):
            return error.localizedDescription
        }
    }
}

final class APIClient {
    static let shared = APIClient()
    static let baseURL = URL(string: ProcessInfo.processInfo.environment["FINANCE_API_URL"] ?? "http://127.0.0.1:18080/api")!

    private let session: URLSession
    private let decoder: JSONDecoder
    private let encoder: JSONEncoder

    private init() {
        let config = URLSessionConfiguration.default
        config.timeoutIntervalForRequest = 20
        config.timeoutIntervalForResource = 30
        self.session = URLSession(configuration: config)

        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .financeDate
        self.decoder = decoder

        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        self.encoder = encoder
    }

    func request<T: Decodable>(
        path: String,
        method: String = "GET",
        token: String? = nil,
        query: [URLQueryItem] = [],
        body: Encodable? = nil
    ) async throws -> T {
        var components = URLComponents(url: Self.baseURL.appendingPathComponent(path), resolvingAgainstBaseURL: false)
        components?.queryItems = query.isEmpty ? nil : query

        guard let url = components?.url else { throw APIError.invalidURL }

        var request = URLRequest(url: url)
        request.httpMethod = method
        request.setValue("application/json", forHTTPHeaderField: "Accept")

        if let token {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }

        if let body {
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = try encoder.encode(AnyEncodable(body))
        }

        do {
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else {
                throw APIError.badStatus(-1, "Нет HTTP-ответа.")
            }

            guard (200..<300).contains(http.statusCode) else {
                let serverError = try? decoder.decode(APIErrorResponse.self, from: data)
                throw APIError.badStatus(http.statusCode, serverError?.message ?? "Ошибка сервера: \(http.statusCode)")
            }

            do {
                return try decoder.decode(T.self, from: data)
            } catch {
                throw APIError.decodingFailed
            }
        } catch let error as APIError {
            throw error
        } catch {
            throw APIError.transport(error)
        }
    }
}

struct EmptyResponse: Codable {}

struct AnyEncodable: Encodable {
    private let encodeClosure: (Encoder) throws -> Void

    init(_ wrapped: Encodable) {
        self.encodeClosure = wrapped.encode
    }

    func encode(to encoder: Encoder) throws {
        try encodeClosure(encoder)
    }
}

extension JSONDecoder.DateDecodingStrategy {
    // Go emits RFC3339 timestamps both with and without fractional seconds.
    static var financeDate: Self {
        .custom { decoder in
            let field = try decoder.singleValueContainer()
            let text = try field.decode(String.self)
            let formatter = ISO8601DateFormatter()
            formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
            if let date = formatter.date(from: text) ?? ISO8601DateFormatter().date(from: text) {
                return date
            }
            throw DecodingError.dataCorruptedError(in: field, debugDescription: "Expected RFC3339")
        }
    }
}

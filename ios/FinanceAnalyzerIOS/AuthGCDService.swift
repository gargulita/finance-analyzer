import Foundation

final class AuthGCDService {

    private let encoder: JSONEncoder

    init() {
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        self.encoder = encoder
    }

    func login(
        email: String,
        password: String,
        completion: @escaping (Result<TokenPair, Error>) -> Void
    ) {
        let payload = AuthPayload(email: email, password: password)

        post(
            path: "auth/login",
            payload: payload,
            completion: completion
        )
    }

    func registerThenLogin(
        email: String,
        password: String,
        completion: @escaping (Result<TokenPair, Error>) -> Void
    ) {
        let payload = AuthPayload(email: email, password: password)

        post(path: "users", payload: payload) { [weak self] (result: Result<User, Error>) in
            switch result {
            case .success:
                self?.login(email: email, password: password, completion: completion)
            case .failure(let error):
                completion(.failure(error))
            }
        }
    }

    private func post<T: Decodable, P: Encodable>(
        path: String,
        payload: P,
        completion: @escaping (Result<T, Error>) -> Void
    ) {
        let url = APIClient.baseURL.appendingPathComponent(path)

        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try? encoder.encode(payload)

        URLSession.shared.dataTask(with: request) { data, response, error in
            DispatchQueue.global(qos: .userInitiated).async {
                let result: Result<T, Error>

                if let error {
                    result = .failure(error)
                } else if let http = response as? HTTPURLResponse,
                          !(200..<300).contains(http.statusCode) {
                    let message = Self.extractErrorMessage(from: data)
                        ?? "Ошибка сервера: \(http.statusCode)"

                    result = .failure(APIError.badStatus(http.statusCode, message))
                } else if let data {
                    let decoder = JSONDecoder()
                    decoder.dateDecodingStrategy = .financeDate

                    do {
                        let decoded = try decoder.decode(T.self, from: data)
                        result = .success(decoded)
                    } catch {
                        result = .failure(APIError.decodingFailed)
                    }
                } else {
                    result = .failure(APIError.decodingFailed)
                }

                DispatchQueue.main.async {
                    completion(result)
                }
            }
        }.resume()
    }

    private static func extractErrorMessage(from data: Data?) -> String? {
        guard let data else { return nil }

        let object = try? JSONSerialization.jsonObject(with: data)
        let dictionary = object as? [String: Any]

        return dictionary?["message"] as? String
    }
}

private struct AuthPayload: Encodable {
    let email: String
    let password: String
}


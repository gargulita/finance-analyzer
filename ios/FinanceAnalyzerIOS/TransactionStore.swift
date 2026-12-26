import Foundation
import SwiftUI
import Combine

@MainActor
final class TransactionStore: ObservableObject {
    @Published private(set) var items: [FinanceTransaction] = []
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?
    @Published var selectedID: Int64?

    private let session: SessionStore
    private let pageSize = 20
    private var total = 0
    private var offset = 0
    private var favorites: Set<Int64> = []

    private enum Keys {
        static let favorites = "favoriteTransactionIDs"
    }

    init(session: SessionStore) {
        self.session = session
        self.favorites = Set(UserDefaults.standard.array(forKey: Keys.favorites) as? [Int64] ?? [])
    }

    var canLoadMore: Bool {
        items.count < total || total == 0
    }

    func reset() {
        items = []
        errorMessage = nil
        selectedID = nil
        offset = 0
        total = 0
    }

    func isFavorite(_ id: Int64) -> Bool {
        favorites.contains(id)
    }

    func toggleFavorite(_ id: Int64) {
        if favorites.contains(id) {
            favorites.remove(id)
        } else {
            favorites.insert(id)
        }

        UserDefaults.standard.set(Array(favorites), forKey: Keys.favorites)
        objectWillChange.send()
    }

    func loadInitialIfNeeded() async {
        guard items.isEmpty else { return }
        await refresh()
    }

    func refresh() async {
        offset = 0
        total = 0
        await loadPage(reset: true)
    }

    func loadMoreIfNeeded(current item: FinanceTransaction?) async {
        guard let item else { return }
        guard canLoadMore, !isLoading else { return }

        let thresholdIndex = items.index(items.endIndex, offsetBy: -5, limitedBy: items.startIndex) ?? items.startIndex

        if let currentIndex = items.firstIndex(where: { $0.id == item.id }),
           currentIndex >= thresholdIndex {
            await loadPage(reset: false)
        }
    }

    func loadDetail(id: Int64) async -> FinanceTransaction? {
        if let local = items.first(where: { $0.id == id }) {
            return local
        }

        do {
            let token = try session.tokenOrThrow

            let detail: FinanceTransaction = try await APIClient.shared.request(
                path: "transactions/\(id)",
                token: token
            )

            upsert(detail)
            return detail
        } catch {
            errorMessage = error.localizedDescription
            return nil
        }
    }

    func createTransaction(
        type: TransactionType,
        category: String,
        amountCents: Int64,
        currency: String,
        occurredAt: Date,
        note: String
    ) async -> Bool {
        do {
            let token = try session.tokenOrThrow

            let request = CreateTransactionRequest(
                type: type.rawValue,
                category: category,
                amountCents: amountCents,
                currency: currency,
                occurredAt: occurredAt,
                note: note
            )

            let created: FinanceTransaction = try await APIClient.shared.request(
                path: "transactions",
                method: "POST",
                token: token,
                body: request
            )

            items.insert(created, at: 0)
            selectedID = created.id
            total += 1
            return true
        } catch {
            errorMessage = error.localizedDescription
            return false
        }
    }

    private func loadPage(reset: Bool) async {
        guard !isLoading else { return }

        isLoading = true
        errorMessage = nil

        do {
            let token = try session.tokenOrThrow

            let response: ListResponse<FinanceTransaction> = try await APIClient.shared.request(
                path: "transactions",
                token: token,
                query: [
                    URLQueryItem(name: "limit", value: "\(pageSize)"),
                    URLQueryItem(name: "offset", value: "\(offset)")
                ]
            )

            if reset {
                items = response.items
            } else {
                let existingIDs = Set(items.map(\.id))
                items += response.items.filter { !existingIDs.contains($0.id) }
            }

            total = response.total
            offset = items.count

            if selectedID == nil {
                selectedID = items.first?.id
            }
        } catch {
            errorMessage = error.localizedDescription
        }

        isLoading = false
    }

    private func upsert(_ item: FinanceTransaction) {
        if let index = items.firstIndex(where: { $0.id == item.id }) {
            items[index] = item
        } else {
            items.insert(item, at: 0)
        }
    }
}

private struct CreateTransactionRequest: Encodable {
    let type: String
    let category: String
    let amountCents: Int64
    let currency: String
    let occurredAt: Date
    let note: String

    enum CodingKeys: String, CodingKey {
        case type
        case category
        case amountCents = "amount_cents"
        case currency
        case occurredAt = "occurred_at"
        case note
    }
}

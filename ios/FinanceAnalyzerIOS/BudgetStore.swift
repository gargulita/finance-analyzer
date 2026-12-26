import Foundation
import Combine

@MainActor
final class BudgetStore: ObservableObject {
    @Published private(set) var items: [Budget] = []
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?

    private let session: SessionStore
    private let pageSize = 20
    private var offset = 0
    private var total = 0

    init(session: SessionStore) {
        self.session = session
    }

    func reset() {
        items = []
        errorMessage = nil
        offset = 0
        total = 0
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

    func loadMoreIfNeeded(current item: Budget?) async {
        guard let item else { return }
        guard !isLoading else { return }
        guard items.count < total || total == 0 else { return }

        let thresholdIndex = items.index(
            items.endIndex,
            offsetBy: -5,
            limitedBy: items.startIndex
        ) ?? items.startIndex

        if let currentIndex = items.firstIndex(where: { $0.id == item.id }),
           currentIndex >= thresholdIndex {
            await loadPage(reset: false)
        }
    }

    func loadDetail(id: Int64) async -> Budget? {
        if let local = items.first(where: { $0.id == id }) {
            return local
        }

        do {
            let token = try session.tokenOrThrow

            let budget: Budget = try await APIClient.shared.request(
                path: "budgets/\(id)",
                token: token
            )

            upsert(budget)
            return budget
        } catch {
            errorMessage = error.localizedDescription
            return nil
        }
    }

    func upsertBudget(
        month: Date,
        category: String,
        limitCents: Int64,
        currency: String
    ) async -> Bool {
        do {
            let token = try session.tokenOrThrow

            let request = UpsertBudgetRequest(
                month: month.startOfDayUTCISO8601,
                category: category,
                limitCents: limitCents,
                currency: currency
            )

            let saved: Budget = try await APIClient.shared.request(
                path: "budgets",
                method: "POST",
                token: token,
                body: request
            )

            upsert(saved)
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

            let response: ListResponse<Budget> = try await APIClient.shared.request(
                path: "budgets",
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
        } catch {
            errorMessage = error.localizedDescription
        }

        isLoading = false
    }

    private func upsert(_ budget: Budget) {
        if let index = items.firstIndex(where: { $0.id == budget.id }) {
            items[index] = budget
        } else {
            items.insert(budget, at: 0)
            total += 1
        }
    }
}

private struct UpsertBudgetRequest: Encodable {
    let month: String
    let category: String
    let limitCents: Int64
    let currency: String

    enum CodingKeys: String, CodingKey {
        case month
        case category
        case limitCents = "limit_cents"
        case currency
    }
}

private extension Date {
    var startOfDayUTCISO8601: String {
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = TimeZone(secondsFromGMT: 0)!

        let components = calendar.dateComponents([.year, .month, .day], from: self)
        let date = calendar.date(from: components) ?? self

        let formatter = ISO8601DateFormatter()
        formatter.timeZone = TimeZone(secondsFromGMT: 0)
        formatter.formatOptions = [.withInternetDateTime]

        return formatter.string(from: date)
    }
}

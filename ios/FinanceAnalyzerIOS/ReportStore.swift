import Foundation
import Combine

@MainActor
final class ReportStore: ObservableObject {
    @Published private(set) var items: [Report] = []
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

    func loadMoreIfNeeded(current item: Report?) async {
        guard let item else { return }
        guard !isLoading else { return }
        guard items.count < total || total == 0 else { return }

        let thresholdIndex = items.index(items.endIndex, offsetBy: -5, limitedBy: items.startIndex) ?? items.startIndex

        if let currentIndex = items.firstIndex(where: { $0.id == item.id }),
           currentIndex >= thresholdIndex {
            await loadPage(reset: false)
        }
    }

    func loadDetail(id: Int64) async -> Report? {
        if let local = items.first(where: { $0.id == id }) {
            return local
        }

        do {
            let token = try session.tokenOrThrow

            let report: Report = try await APIClient.shared.request(
                path: "reports/\(id)",
                token: token
            )

            upsert(report)
            return report
        } catch {
            errorMessage = error.localizedDescription
            return nil
        }
    }

    private func loadPage(reset: Bool) async {
        guard !isLoading else { return }

        isLoading = true
        errorMessage = nil

        do {
            let token = try session.tokenOrThrow

            let response: ListResponse<Report> = try await APIClient.shared.request(
                path: "reports",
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

    private func upsert(_ report: Report) {
        if let index = items.firstIndex(where: { $0.id == report.id }) {
            items[index] = report
        } else {
            items.insert(report, at: 0)
            total += 1
        }
    }
}

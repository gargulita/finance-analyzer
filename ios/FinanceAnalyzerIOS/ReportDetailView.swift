import SwiftUI

struct ReportDetailView: View {
    @EnvironmentObject private var store: ReportStore

    let reportID: Int64

    @State private var report: Report?
    @State private var isLoading = false

    var body: some View {
        Group {
            if let report = report ?? store.items.first(where: { $0.id == reportID }) {
                List {
                    Section("Итоги") {
                        row("ID", "\(report.id)")
                        row("User ID", "\(report.userID)")
                        row("Месяц", report.month)
                        row("Доход", report.totalIncomeCents.money("RUB"))
                        row("Расход", report.totalExpenseCents.money("RUB"))
                    }

                    Section("Расходы по категориям") {
                        if report.expensesByCategory.isEmpty {
                            Text("Нет данных")
                                .foregroundStyle(.secondary)
                        } else {
                            ForEach(report.expensesByCategory.sorted(by: { $0.key < $1.key }), id: \.key) { category, cents in
                                row(category, cents.money("RUB"))
                            }
                        }
                    }

                    Section("Системные поля") {
                        if let createdAt = report.createdAt {
                            row("Создано", createdAt.formatted(date: .abbreviated, time: .shortened))
                        }

                        if let updatedAt = report.updatedAt {
                            row("Обновлено", updatedAt.formatted(date: .abbreviated, time: .shortened))
                        }
                    }
                }
                .navigationTitle("Отчёт")
            } else if isLoading {
                ProgressView("Загрузка...")
            } else {
                ContentUnavailableView("Не найдено", systemImage: "exclamationmark.triangle")
            }
        }
        .task(id: reportID) {
            isLoading = true
            report = await store.loadDetail(id: reportID)
            isLoading = false
        }
    }

    private func row(_ title: String, _ value: String) -> some View {
        HStack {
            Text(title)
                .foregroundStyle(.secondary)
            Spacer()
            Text(value)
                .fontWeight(.medium)
        }
    }
}

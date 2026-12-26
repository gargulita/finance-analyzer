import SwiftUI

struct BudgetDetailView: View {
    @EnvironmentObject private var store: BudgetStore

    let budgetID: Int64

    @State private var budget: Budget?
    @State private var isLoading = false
    @State private var isShowingEdit = false

    var body: some View {
        Group {
            if let currentBudget = budget ?? store.items.first(where: { $0.id == budgetID }) {
                List {
                    Section("Основное") {
                        row("ID", "\(currentBudget.id)")
                        row("User ID", "\(currentBudget.userID)")
                        row("Месяц", currentBudget.month.cleanBudgetMonth)
                        row("Категория", currentBudget.category)
                        row("Лимит", currentBudget.limitCents.money(currentBudget.currency))
                        row("Валюта", currentBudget.currency)
                    }

                    Section("Системные поля") {
                        if let createdAt = currentBudget.createdAt {
                            row("Создано", createdAt.formatted(date: .abbreviated, time: .shortened))
                        }

                        if let updatedAt = currentBudget.updatedAt {
                            row("Обновлено", updatedAt.formatted(date: .abbreviated, time: .shortened))
                        }
                    }

                    Section {
                        Button {
                            isShowingEdit = true
                        } label: {
                            Label("Изменить бюджет", systemImage: "pencil")
                        }
                    }
                }
                .navigationTitle("Бюджет")
                .sheet(isPresented: $isShowingEdit) {
                    NavigationStack {
                        BudgetFormView(existingBudget: currentBudget)
                    }
                }
            } else if isLoading {
                ProgressView("Загрузка...")
            } else {
                ContentUnavailableView("Не найдено", systemImage: "exclamationmark.triangle")
            }
        }
        .task(id: budgetID) {
            isLoading = true
            budget = await store.loadDetail(id: budgetID)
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
                .multilineTextAlignment(.trailing)
        }
    }
}

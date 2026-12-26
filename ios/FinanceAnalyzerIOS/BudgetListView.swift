import SwiftUI

struct BudgetListView: View {
    @EnvironmentObject private var session: SessionStore
    @EnvironmentObject private var store: BudgetStore

    @State private var isShowingForm = false

    var body: some View {
        NavigationStack {
            List {
                if let error = store.errorMessage {
                    Section {
                        Text(error)
                            .foregroundStyle(.red)
                    }
                }

                ForEach(store.items) { budget in
                    NavigationLink {
                        BudgetDetailView(budgetID: budget.id)
                    } label: {
                        VStack(alignment: .leading, spacing: 6) {
                            Text(budget.category)
                                .font(.headline)

                            Text("Месяц: \(budget.month.cleanBudgetMonth)")
                                .font(.subheadline)
                                .foregroundStyle(.secondary)

                            Text("Лимит: \(budget.limitCents.money(budget.currency))")
                                .font(.subheadline.bold())
                        }
                        .padding(.vertical, 4)
                    }
                    .task {
                        await store.loadMoreIfNeeded(current: budget)
                    }
                }

                if store.isLoading {
                    HStack {
                        Spacer()
                        ProgressView()
                        Spacer()
                    }
                }
            }
            .navigationTitle("Бюджеты")
            .toolbar {
                ToolbarItem(placement: .topBarLeading) {
                    Button(role: .destructive) {
                        session.logout()
                    } label: {
                        Label("Выйти", systemImage: "rectangle.portrait.and.arrow.right")
                    }
                }

                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        isShowingForm = true
                    } label: {
                        Image(systemName: "plus")
                    }
                }
            }
            .refreshable {
                await store.refresh()
            }
            .task {
                await store.loadInitialIfNeeded()
            }
            .sheet(isPresented: $isShowingForm) {
                NavigationStack {
                    BudgetFormView()
                }
            }
            .overlay {
                if store.items.isEmpty && !store.isLoading {
                    ContentUnavailableView(
                        "Бюджетов нет",
                        systemImage: "chart.pie",
                        description: Text("Нажми +, чтобы создать бюджет.")
                    )
                }
            }
        }
    }
}

extension String {
    var cleanBudgetMonth: String {
        if count >= 10 {
            return String(prefix(10))
        }

        return self
    }
}

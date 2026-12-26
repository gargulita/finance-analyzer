import SwiftUI

struct FinanceRootView: View {
    var body: some View {
        TabView {
            TransactionsSplitView()
                .tabItem {
                    Label("Транзакции", systemImage: "list.bullet")
                }

            BudgetListView()
                .tabItem {
                    Label("Бюджеты", systemImage: "chart.pie")
                }

            ReportListView()
                .tabItem {
                    Label("Отчёты", systemImage: "doc.text")
                }

            ProfileView()
                .tabItem {
                    Label("Профиль", systemImage: "person")
                }
        }
    }
}

private struct TransactionsSplitView: View {
    @EnvironmentObject private var session: SessionStore
    @EnvironmentObject private var store: TransactionStore

    @State private var isShowingCreate = false

    var body: some View {
        NavigationSplitView {
            list
                .navigationTitle("Транзакции")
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
                            isShowingCreate = true
                        } label: {
                            Image(systemName: "plus")
                        }
                    }
                }
                .sheet(isPresented: $isShowingCreate) {
                    NavigationStack {
                        CreateTransactionView()
                    }
                }
        } detail: {
            if let selectedID = store.selectedID {
                TransactionDetailView(transactionID: selectedID)
            } else {
                ContentUnavailableView(
                    "Нет выбранной транзакции",
                    systemImage: "creditcard",
                    description: Text("Выбери элемент из списка.")
                )
            }
        }
        .task {
            await store.loadInitialIfNeeded()
        }
    }

    private var list: some View {
        List(selection: $store.selectedID) {
            if let error = store.errorMessage {
                Section {
                    Text(error)
                        .foregroundStyle(.red)
                }
            }

            ForEach(store.items) { item in
                NavigationLink(value: item.id) {
                    TransactionRowView(transaction: item)
                }
                .tag(item.id)
                .swipeActions(edge: .trailing, allowsFullSwipe: true) {
                    Button {
                        withAnimation(.spring()) {
                            store.toggleFavorite(item.id)
                        }
                    } label: {
                        Label(
                            store.isFavorite(item.id) ? "Убрать" : "В избранное",
                            systemImage: store.isFavorite(item.id) ? "star.slash" : "star.fill"
                        )
                    }
                    .tint(.yellow)
                }
                .task {
                    await store.loadMoreIfNeeded(current: item)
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
        .refreshable {
            await store.refresh()
        }
        .overlay {
            if store.items.isEmpty && !store.isLoading {
                ContentUnavailableView(
                    "Пока нет транзакций",
                    systemImage: "tray",
                    description: Text("Нажми +, чтобы создать первую транзакцию.")
                )
            }
        }
    }
}

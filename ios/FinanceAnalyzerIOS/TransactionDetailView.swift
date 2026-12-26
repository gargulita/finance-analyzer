import SwiftUI

struct TransactionDetailView: View {
    @EnvironmentObject private var store: TransactionStore

    let transactionID: Int64

    @State private var detail: FinanceTransaction?
    @State private var isLoading = false

    var body: some View {
        Group {
            if let item = detail ?? store.items.first(where: { $0.id == transactionID }) {
                ScrollView {
                    VStack(alignment: .leading, spacing: 20) {
                        header(item)
                        infoCard(item)
                        noteCard(item)
                    }
                    .padding()
                }
                .navigationTitle("Детали")
                .toolbar {
                    ToolbarItem(placement: .topBarTrailing) {
                        Button {
                            withAnimation(.spring()) {
                                store.toggleFavorite(item.id)
                            }
                        } label: {
                            Image(systemName: store.isFavorite(item.id) ? "star.fill" : "star")
                        }
                    }
                }
            } else if isLoading {
                ProgressView("Загрузка...")
            } else {
                ContentUnavailableView("Не найдено", systemImage: "exclamationmark.triangle")
            }
        }
        .task(id: transactionID) {
            isLoading = true
            detail = await store.loadDetail(id: transactionID)
            isLoading = false
        }
    }

    private func header(_ item: FinanceTransaction) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text(item.category)
                    .font(.largeTitle.bold())

                Spacer()

                if store.isFavorite(item.id) {
                    Image(systemName: "star.fill")
                        .font(.title2)
                        .foregroundStyle(.yellow)
                        .transition(.scale.combined(with: .opacity))
                }
            }

            Text(item.amountCents.money(item.currency))
                .font(.system(size: 38, weight: .heavy, design: .rounded))
                .foregroundStyle(item.type == .income ? .green : .red)

            Text(item.type == .income ? "Доход" : "Расход")
                .font(.headline)
                .padding(.horizontal, 12)
                .padding(.vertical, 7)
                .background(item.type == .income ? .green.opacity(0.15) : .red.opacity(0.15))
                .clipShape(Capsule())
        }
    }

    private func infoCard(_ item: FinanceTransaction) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            DetailLine(title: "ID", value: "\(item.id)")
            DetailLine(title: "User ID", value: "\(item.userID)")
            DetailLine(title: "Валюта", value: item.currency)
            DetailLine(title: "Дата операции", value: item.occurredAt.formatted(date: .long, time: .shortened))

            if let createdAt = item.createdAt {
                DetailLine(title: "Создано", value: createdAt.formatted(date: .abbreviated, time: .shortened))
            }
        }
        .padding()
        .background(.thinMaterial)
        .clipShape(RoundedRectangle(cornerRadius: 20))
    }

    private func noteCard(_ item: FinanceTransaction) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Заметка")
                .font(.headline)

            Text(item.note.isEmpty ? "Без заметки" : item.note)
                .foregroundStyle(item.note.isEmpty ? .secondary : .primary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding()
        .background(.thinMaterial)
        .clipShape(RoundedRectangle(cornerRadius: 20))
    }
}

private struct DetailLine: View {
    let title: String
    let value: String

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(title)
                .foregroundStyle(.secondary)
            Spacer()
            Text(value)
                .fontWeight(.medium)
                .multilineTextAlignment(.trailing)
        }
    }
}

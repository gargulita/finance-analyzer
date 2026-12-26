import SwiftUI

struct TransactionRowView: View {
    @EnvironmentObject private var store: TransactionStore

    let transaction: FinanceTransaction

    var body: some View {
        HStack(spacing: 12) {
            ZStack {
                Circle()
                    .fill(transaction.type == .income ? .green.opacity(0.15) : .red.opacity(0.15))
                    .frame(width: 44, height: 44)

                Image(systemName: transaction.type == .income ? "arrow.down.left" : "arrow.up.right")
                    .font(.headline)
                    .foregroundStyle(transaction.type == .income ? .green : .red)
            }

            VStack(alignment: .leading, spacing: 4) {
                HStack {
                    Text(transaction.category)
                        .font(.headline)

                    if store.isFavorite(transaction.id) {
                        Image(systemName: "star.fill")
                            .foregroundStyle(.yellow)
                            .transition(.scale.combined(with: .opacity))
                    }
                }

                Text(transaction.note.isEmpty ? formattedDate : transaction.note)
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
            }

            Spacer()

            Text(transaction.amountCents.money(transaction.currency))
                .font(.subheadline.monospacedDigit().bold())
                .foregroundStyle(transaction.type == .income ? .green : .red)
        }
        .padding(.vertical, 6)
    }

    private var formattedDate: String {
        transaction.occurredAt.formatted(date: .abbreviated, time: .shortened)
    }
}

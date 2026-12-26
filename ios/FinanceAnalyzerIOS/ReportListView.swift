import SwiftUI

struct ReportListView: View {
    @EnvironmentObject private var store: ReportStore

    var body: some View {
        NavigationStack {
            List {
                if let error = store.errorMessage {
                    Section {
                        Text(error)
                            .foregroundStyle(.red)
                    }
                }

                ForEach(store.items) { report in
                    NavigationLink {
                        ReportDetailView(reportID: report.id)
                    } label: {
                        VStack(alignment: .leading, spacing: 8) {
                            Text(report.month)
                                .font(.headline)

                            HStack {
                                Text("Доход: \(report.totalIncomeCents.money("RUB"))")
                                    .foregroundStyle(.green)

                                Spacer()

                                Text("Расход: \(report.totalExpenseCents.money("RUB"))")
                                    .foregroundStyle(.red)
                            }
                            .font(.subheadline.bold())
                        }
                        .padding(.vertical, 4)
                    }
                    .task {
                        await store.loadMoreIfNeeded(current: report)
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
            .navigationTitle("Отчёты")
            .refreshable {
                await store.refresh()
            }
            .task {
                await store.loadInitialIfNeeded()
            }
            .overlay {
                if store.items.isEmpty && !store.isLoading {
                    ContentUnavailableView(
                        "Отчётов нет",
                        systemImage: "doc.text",
                    )
                }
            }
        }
    }
}

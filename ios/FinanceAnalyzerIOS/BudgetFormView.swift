import SwiftUI

struct BudgetFormView: View {
    @Environment(\.dismiss) private var dismiss
    @EnvironmentObject private var store: BudgetStore

    private let existingBudget: Budget?

    @State private var month = Date()
    @State private var category = "food"
    @State private var limit = ""
    @State private var currency = "RUB"
    @State private var isSaving = false

    init(existingBudget: Budget? = nil) {
        self.existingBudget = existingBudget

        if let existingBudget {
            _month = State(initialValue: existingBudget.month.dateFromBackendMonth ?? Date())
            _category = State(initialValue: existingBudget.category)
            _limit = State(initialValue: String(Double(existingBudget.limitCents) / 100.0))
            _currency = State(initialValue: existingBudget.currency)
        }
    }

    var body: some View {
        Form {
            Section("Бюджет") {
                DatePicker("Месяц", selection: $month, displayedComponents: [.date])

                TextField("Категория", text: $category)
                    .textInputAutocapitalization(.never)

                TextField("Лимит, например 5000", text: $limit)
                    .keyboardType(.decimalPad)

                TextField("Валюта", text: $currency)
                    .textInputAutocapitalization(.characters)
            }

            if let error = store.errorMessage {
                Section {
                    Text(error)
                        .foregroundStyle(.red)
                }
            }
        }
        .navigationTitle(existingBudget == nil ? "Новый бюджет" : "Изменить бюджет")
        .toolbar {
            ToolbarItem(placement: .cancellationAction) {
                Button("Отмена") {
                    dismiss()
                }
            }

            ToolbarItem(placement: .confirmationAction) {
                Button {
                    Task {
                        await save()
                    }
                } label: {
                    if isSaving {
                        ProgressView()
                    } else {
                        Text("Сохранить")
                    }
                }
                .disabled(!isValid || isSaving)
            }
        }
    }

    private var isValid: Bool {
        !category.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty &&
        limitCents != nil &&
        !currency.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    private var limitCents: Int64? {
        let normalized = limit.replacingOccurrences(of: ",", with: ".")
        guard let value = Double(normalized), value > 0 else { return nil }
        return Int64((value * 100).rounded())
    }

    private func save() async {
        guard let limitCents else { return }

        isSaving = true

        let success = await store.upsertBudget(
            month: month,
            category: category.trimmingCharacters(in: .whitespacesAndNewlines),
            limitCents: limitCents,
            currency: currency.trimmingCharacters(in: .whitespacesAndNewlines).uppercased()
        )

        isSaving = false

        if success {
            await store.refresh()
            dismiss()
        }
    }
}

private extension String {
    var dateFromBackendMonth: Date? {
        let formatter = ISO8601DateFormatter()
        return formatter.date(from: self)
    }
}

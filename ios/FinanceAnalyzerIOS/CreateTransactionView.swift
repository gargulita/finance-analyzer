import SwiftUI

struct CreateTransactionView: View {
    @Environment(\.dismiss) private var dismiss
    @EnvironmentObject private var store: TransactionStore

    @State private var type: TransactionType = .expense
    @State private var category = "food"
    @State private var amount = ""
    @State private var currency = "RUB"
    @State private var occurredAt = Date()
    @State private var note = ""
    @State private var isSaving = false

    var body: some View {
        Form {
            Section("Тип") {
                Picker("Тип", selection: $type) {
                    ForEach(TransactionType.allCases) { type in
                        Text(type.title).tag(type)
                    }
                }
                .pickerStyle(.segmented)
            }

            Section("Данные") {
                TextField("Категория", text: $category)

                TextField("Сумма, например 2500.50", text: $amount)
                    .keyboardType(.decimalPad)

                TextField("Валюта", text: $currency)
                    .textInputAutocapitalization(.characters)

                DatePicker("Дата", selection: $occurredAt, displayedComponents: [.date, .hourAndMinute])

                TextField("Заметка", text: $note, axis: .vertical)
                    .lineLimit(3)
            }

            if let error = store.errorMessage {
                Section {
                    Text(error)
                        .foregroundStyle(.red)
                }
            }
        }
        .navigationTitle("Новая транзакция")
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
        amountCents != nil &&
        !currency.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    private var amountCents: Int64? {
        let normalized = amount.replacingOccurrences(of: ",", with: ".")
        guard let value = Double(normalized), value > 0 else { return nil }
        return Int64((value * 100).rounded())
    }

    private func save() async {
        guard let amountCents else { return }

        isSaving = true

        let success = await store.createTransaction(
            type: type,
            category: category.trimmingCharacters(in: .whitespacesAndNewlines),
            amountCents: amountCents,
            currency: currency.trimmingCharacters(in: .whitespacesAndNewlines).uppercased(),
            occurredAt: occurredAt,
            note: note.trimmingCharacters(in: .whitespacesAndNewlines)
        )

        isSaving = false

        if success {
            dismiss()
        }
    }
}

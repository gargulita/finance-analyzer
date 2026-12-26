import Foundation

extension Int64 {
    func money(_ currency: String) -> String {
        let value = Decimal(self) / Decimal(100)

        let formatter = NumberFormatter()
        formatter.numberStyle = .currency
        formatter.currencyCode = currency
        formatter.maximumFractionDigits = 2
        formatter.minimumFractionDigits = 2

        return formatter.string(from: value as NSDecimalNumber) ?? "\(value) \(currency)"
    }
}

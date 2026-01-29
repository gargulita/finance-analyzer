package domain

import "testing"

func TestTransactionType_IsValid(t *testing.T) {
	tests := []struct {
		name string
		tt   TransactionType
		want bool
	}{
		{"income", TransactionIncome, true},
		{"expense", TransactionExpense, true},
		{"empty", TransactionType(""), false},
		{"unknown", TransactionType("other"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tt.IsValid(); got != tt.want {
				t.Fatalf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

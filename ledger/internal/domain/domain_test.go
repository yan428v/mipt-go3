package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestTransactionValidate(t *testing.T) {
	t.Parallel()
	date := time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		transaction Transaction
		wantErr     error
	}{
		{name: "valid", transaction: Transaction{Amount: 450, Category: "еда", Description: "ланч", Date: date}, wantErr: nil},
		{name: "valid without description", transaction: Transaction{Amount: 0.01, Category: "еда", Date: date}, wantErr: nil},
		{name: "zero amount", transaction: Transaction{Amount: 0, Category: "еда", Date: date}, wantErr: ErrValidation},
		{name: "negative amount", transaction: Transaction{Amount: -50, Category: "еда", Date: date}, wantErr: ErrValidation},
		{name: "empty category", transaction: Transaction{Amount: 450, Category: "", Date: date}, wantErr: ErrValidation},
		{name: "blank category", transaction: Transaction{Amount: 450, Category: "  ", Date: date}, wantErr: ErrValidation},
		{name: "missing date", transaction: Transaction{Amount: 450, Category: "еда"}, wantErr: ErrValidation},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := test.transaction.Validate()
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		budget  Budget
		wantErr error
	}{
		{name: "valid", budget: Budget{Category: "еда", Limit: 5000}, wantErr: nil},
		{name: "zero limit", budget: Budget{Category: "еда", Limit: 0}, wantErr: ErrValidation},
		{name: "negative limit", budget: Budget{Category: "еда", Limit: -1}, wantErr: ErrValidation},
		{name: "empty category", budget: Budget{Category: "", Limit: 5000}, wantErr: ErrValidation},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := test.budget.Validate()
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestBudgetCheckLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		limit   float64
		spent   float64
		amount  float64
		wantErr error
	}{
		{name: "within limit", limit: 5000, spent: 3000, amount: 1500, wantErr: nil},
		{name: "exactly at limit", limit: 5000, spent: 4500, amount: 500, wantErr: nil},
		{name: "over limit", limit: 5000, spent: 4500, amount: 1000, wantErr: ErrBudgetExceeded},
		{name: "first transaction over limit", limit: 100, spent: 0, amount: 100.01, wantErr: ErrBudgetExceeded},
		{name: "float sum equal to limit", limit: 0.3, spent: 0.1, amount: 0.2, wantErr: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			budget := Budget{Category: "еда", Limit: test.limit}
			err := budget.CheckLimit(test.spent, test.amount)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("CheckLimit(%v, %v) error = %v, want %v", test.spent, test.amount, err, test.wantErr)
			}
		})
	}
}

func TestValidatePeriod(t *testing.T) {
	t.Parallel()
	day := time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		from    time.Time
		to      time.Time
		wantErr error
	}{
		{name: "from before to", from: day, to: day.AddDate(0, 0, 20), wantErr: nil},
		{name: "single day", from: day, to: day, wantErr: nil},
		{name: "to before from", from: day, to: day.AddDate(0, 0, -1), wantErr: ErrValidation},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := ValidatePeriod(test.from, test.to)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidatePeriod() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestNewReportSummary(t *testing.T) {
	t.Parallel()
	from := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 9, 30, 0, 0, 0, 0, time.UTC)
	limit := 5000.0
	usedPercent := 90.0

	tests := []struct {
		name    string
		totals  []CategoryTotal
		budgets []Budget
		want    ReportSummary
	}{
		{
			name:    "no expenses",
			totals:  []CategoryTotal{},
			budgets: []Budget{{Category: "еда", Limit: 5000}},
			want:    ReportSummary{From: from, To: to, Categories: []CategorySummary{}, Total: 0},
		},
		{
			name:    "category with and without budget",
			totals:  []CategoryTotal{{Category: "еда", Spent: 4500}, {Category: "одежда", Spent: 10000.5}},
			budgets: []Budget{{Category: "еда", Limit: 5000}, {Category: "транспорт", Limit: 2000}},
			want: ReportSummary{
				From: from,
				To:   to,
				Categories: []CategorySummary{
					{Category: "еда", Spent: 4500, BudgetLimit: &limit, BudgetUsedPercent: &usedPercent},
					{Category: "одежда", Spent: 10000.5},
				},
				Total: 14500.5,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got := NewReportSummary(from, to, test.totals, test.budgets)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("NewReportSummary() = %+v, want %+v", got, test.want)
			}
		})
	}
}

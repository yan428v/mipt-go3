package service

import (
	"cmp"
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"slices"
	"testing"
	"time"

	"ledger/internal/domain"
)

type memoryBudgets struct {
	budgets   map[string]domain.Budget
	listCalls int
}

func (m *memoryBudgets) Upsert(_ context.Context, budget domain.Budget) error {
	m.budgets[budget.Category] = budget
	return nil
}

func (m *memoryBudgets) FindByCategory(_ context.Context, category string) (domain.Budget, bool, error) {
	budget, ok := m.budgets[category]
	return budget, ok, nil
}

func (m *memoryBudgets) List(context.Context) ([]domain.Budget, error) {
	m.listCalls++
	budgets := []domain.Budget{}
	for _, budget := range m.budgets {
		budgets = append(budgets, budget)
	}
	slices.SortFunc(budgets, func(a domain.Budget, b domain.Budget) int { return cmp.Compare(a.Category, b.Category) })
	return budgets, nil
}

type memoryExpenses struct {
	transactions []domain.Transaction
	reportCalls  int
}

func (m *memoryExpenses) Add(_ context.Context, transaction domain.Transaction) (domain.Transaction, error) {
	transaction.ID = int64(len(m.transactions) + 1)
	m.transactions = append(m.transactions, transaction)
	return transaction, nil
}

func (m *memoryExpenses) List(context.Context) ([]domain.Transaction, error) {
	return slices.Clone(m.transactions), nil
}

func (m *memoryExpenses) SumByCategory(_ context.Context, category string) (float64, error) {
	var spent float64
	for _, transaction := range m.transactions {
		if transaction.Category == category {
			spent += transaction.Amount
		}
	}
	return spent, nil
}

func (m *memoryExpenses) SumByCategoryBetween(_ context.Context, from time.Time, to time.Time) ([]domain.CategoryTotal, error) {
	m.reportCalls++
	spentByCategory := map[string]float64{}
	for _, transaction := range m.transactions {
		if !transaction.Date.Before(from) && !transaction.Date.After(to) {
			spentByCategory[transaction.Category] += transaction.Amount
		}
	}
	totals := []domain.CategoryTotal{}
	for category, spent := range spentByCategory {
		totals = append(totals, domain.CategoryTotal{Category: category, Spent: spent})
	}
	slices.SortFunc(totals, func(a domain.CategoryTotal, b domain.CategoryTotal) int { return cmp.Compare(a.Category, b.Category) })
	return totals, nil
}

type memoryCache struct {
	values map[string][]byte
}

func (m *memoryCache) Get(_ context.Context, key string) ([]byte, bool, error) {
	value, ok := m.values[key]
	return value, ok, nil
}

func (m *memoryCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	m.values[key] = value
	return nil
}

func (m *memoryCache) Delete(_ context.Context, key string) error {
	delete(m.values, key)
	return nil
}

type fixture struct {
	service  *Service
	budgets  *memoryBudgets
	expenses *memoryExpenses
	cache    *memoryCache
}

func newFixture() fixture {
	budgets := &memoryBudgets{budgets: map[string]domain.Budget{}}
	expenses := &memoryExpenses{}
	cache := &memoryCache{values: map[string][]byte{}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return fixture{service: New(budgets, expenses, cache, logger), budgets: budgets, expenses: expenses, cache: cache}
}

func day(dayOfMonth int) time.Time {
	return time.Date(2025, 9, dayOfMonth, 0, 0, 0, 0, time.UTC)
}

func TestAddTransaction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		transaction domain.Transaction
		wantErr     error
		wantStored  int
	}{
		{name: "within limit", transaction: domain.Transaction{Amount: 1000, Category: "еда", Date: day(11)}, wantErr: nil, wantStored: 2},
		{name: "exactly at limit", transaction: domain.Transaction{Amount: 2000, Category: "еда", Date: day(11)}, wantErr: nil, wantStored: 2},
		{name: "over limit is not stored", transaction: domain.Transaction{Amount: 2000.01, Category: "еда", Date: day(11)}, wantErr: domain.ErrBudgetExceeded, wantStored: 1},
		{name: "category without budget is not limited", transaction: domain.Transaction{Amount: 100000, Category: "одежда", Date: day(11)}, wantErr: nil, wantStored: 2},
		{name: "invalid is not stored", transaction: domain.Transaction{Amount: -1, Category: "еда", Date: day(11)}, wantErr: domain.ErrValidation, wantStored: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			f := newFixture()
			if _, err := f.service.SetBudget(ctx, domain.Budget{Category: "еда", Limit: 5000}); err != nil {
				t.Fatalf("SetBudget() error = %v", err)
			}
			if _, err := f.service.AddTransaction(ctx, domain.Transaction{Amount: 3000, Category: "еда", Date: day(10)}); err != nil {
				t.Fatalf("AddTransaction() of the first transaction error = %v", err)
			}

			_, err := f.service.AddTransaction(ctx, test.transaction)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("AddTransaction() error = %v, want %v", err, test.wantErr)
			}
			if stored := len(f.expenses.transactions); stored != test.wantStored {
				t.Fatalf("stored transactions = %d, want %d", stored, test.wantStored)
			}
		})
	}
}

func TestSetBudgetRejectsInvalid(t *testing.T) {
	t.Parallel()
	f := newFixture()
	_, err := f.service.SetBudget(context.Background(), domain.Budget{Category: "еда", Limit: 0})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SetBudget() error = %v, want %v", err, domain.ErrValidation)
	}
	if len(f.budgets.budgets) != 0 {
		t.Fatalf("invalid budget was stored: %+v", f.budgets.budgets)
	}
}

func TestListBudgetsUsesCacheUntilSetBudget(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture()
	if _, err := f.service.SetBudget(ctx, domain.Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatalf("SetBudget() error = %v", err)
	}

	for call := 1; call <= 2; call++ {
		budgets, err := f.service.ListBudgets(ctx)
		if err != nil {
			t.Fatalf("ListBudgets() call %d error = %v", call, err)
		}
		if want := []domain.Budget{{Category: "еда", Limit: 5000}}; !reflect.DeepEqual(budgets, want) {
			t.Fatalf("ListBudgets() call %d = %+v, want %+v", call, budgets, want)
		}
	}
	if f.budgets.listCalls != 1 {
		t.Fatalf("repository was read %d times, want 1: the second call must be a cache hit", f.budgets.listCalls)
	}

	if _, err := f.service.SetBudget(ctx, domain.Budget{Category: "еда", Limit: 6000}); err != nil {
		t.Fatalf("SetBudget() error = %v", err)
	}
	budgets, err := f.service.ListBudgets(ctx)
	if err != nil {
		t.Fatalf("ListBudgets() after SetBudget error = %v", err)
	}
	if want := []domain.Budget{{Category: "еда", Limit: 6000}}; !reflect.DeepEqual(budgets, want) {
		t.Fatalf("ListBudgets() after SetBudget = %+v, want %+v", budgets, want)
	}
	if f.budgets.listCalls != 2 {
		t.Fatalf("repository was read %d times, want 2: SetBudget must invalidate the cache", f.budgets.listCalls)
	}
}

func TestGetReportSummaryUsesCachePerPeriod(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture()
	if _, err := f.service.SetBudget(ctx, domain.Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatalf("SetBudget() error = %v", err)
	}
	if _, err := f.service.AddTransaction(ctx, domain.Transaction{Amount: 4500, Category: "еда", Date: day(10)}); err != nil {
		t.Fatalf("AddTransaction() error = %v", err)
	}

	limit := 5000.0
	usedPercent := 90.0
	want := domain.ReportSummary{
		From:       day(1),
		To:         day(30),
		Categories: []domain.CategorySummary{{Category: "еда", Spent: 4500, BudgetLimit: &limit, BudgetUsedPercent: &usedPercent}},
		Total:      4500,
	}
	for call := 1; call <= 2; call++ {
		report, err := f.service.GetReportSummary(ctx, day(1), day(30))
		if err != nil {
			t.Fatalf("GetReportSummary() call %d error = %v", call, err)
		}
		if !reflect.DeepEqual(report, want) {
			t.Fatalf("GetReportSummary() call %d = %+v, want %+v", call, report, want)
		}
	}
	if f.expenses.reportCalls != 1 {
		t.Fatalf("report was computed %d times, want 1: the second call must be a cache hit", f.expenses.reportCalls)
	}
	if _, ok := f.cache.values["report:summary:2025-09-01:2025-09-30"]; !ok {
		t.Fatalf("report is not cached under report:summary:2025-09-01:2025-09-30, keys: %v", f.cache.values)
	}

	if _, err := f.service.GetReportSummary(ctx, day(1), day(15)); err != nil {
		t.Fatalf("GetReportSummary() for another period error = %v", err)
	}
	if f.expenses.reportCalls != 2 {
		t.Fatalf("report was computed %d times, want 2: another period is another cache key", f.expenses.reportCalls)
	}

	if _, err := f.service.GetReportSummary(ctx, day(30), day(1)); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("GetReportSummary() with to before from error = %v, want %v", err, domain.ErrValidation)
	}
}

func TestImportTransactions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture()
	if _, err := f.service.SetBudget(ctx, domain.Budget{Category: "еда", Limit: 500}); err != nil {
		t.Fatalf("SetBudget() error = %v", err)
	}

	rows := []domain.ImportRow{
		{Line: 2, Transaction: domain.Transaction{Amount: 450, Category: "еда", Date: day(10)}},
		{Line: 3, Err: errors.New(`amount must be a number, got "много"`)},
		{Line: 4, Transaction: domain.Transaction{Amount: -20, Category: "еда", Date: day(10)}},
		{Line: 5, Transaction: domain.Transaction{Amount: 100, Category: "еда", Date: day(10)}},
		{Line: 6, Transaction: domain.Transaction{Amount: 60, Category: "транспорт", Date: day(10)}},
	}
	result, err := f.service.ImportTransactions(ctx, rows)
	if err != nil {
		t.Fatalf("ImportTransactions() error = %v", err)
	}

	if result.Accepted != 2 || result.Rejected != 3 {
		t.Fatalf("ImportTransactions() accepted=%d rejected=%d, want accepted=2 rejected=3", result.Accepted, result.Rejected)
	}
	rejectedLines := []int{}
	for _, importError := range result.Errors {
		rejectedLines = append(rejectedLines, importError.Line)
	}
	if want := []int{3, 4, 5}; !slices.Equal(rejectedLines, want) {
		t.Fatalf("rejected lines = %v, want %v", rejectedLines, want)
	}
	if stored := len(f.expenses.transactions); stored != 2 {
		t.Fatalf("stored transactions = %d, want 2", stored)
	}
}

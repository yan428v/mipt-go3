package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ledger/internal/domain"
)

const (
	budgetsCacheKey = "budgets:all"
	budgetsCacheTTL = 30 * time.Second
	reportCacheTTL  = 30 * time.Second
)

type Service struct {
	budgets  domain.BudgetRepository
	expenses domain.ExpenseRepository
	cache    domain.Cache
	logger   *slog.Logger
}

func New(budgets domain.BudgetRepository, expenses domain.ExpenseRepository, cache domain.Cache, logger *slog.Logger) *Service {
	return &Service{budgets: budgets, expenses: expenses, cache: cache, logger: logger}
}

func (s *Service) AddTransaction(ctx context.Context, transaction domain.Transaction) (domain.Transaction, error) {
	if err := transaction.Validate(); err != nil {
		return domain.Transaction{}, err
	}

	budget, hasBudget, err := s.budgets.FindByCategory(ctx, transaction.Category)
	if err != nil {
		return domain.Transaction{}, err
	}
	if hasBudget {
		spent, err := s.expenses.SumByCategory(ctx, transaction.Category)
		if err != nil {
			return domain.Transaction{}, err
		}
		if err := budget.CheckLimit(spent, transaction.Amount); err != nil {
			return domain.Transaction{}, err
		}
	}

	return s.expenses.Add(ctx, transaction)
}

func (s *Service) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return s.expenses.List(ctx)
}

func (s *Service) SetBudget(ctx context.Context, budget domain.Budget) (domain.Budget, error) {
	if err := budget.Validate(); err != nil {
		return domain.Budget{}, err
	}
	if err := s.budgets.Upsert(ctx, budget); err != nil {
		return domain.Budget{}, err
	}
	if err := s.cache.Delete(ctx, budgetsCacheKey); err != nil {
		return domain.Budget{}, err
	}
	s.logger.Info("budgets cache invalidated", "key", budgetsCacheKey)
	return budget, nil
}

func (s *Service) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	cached, found, err := s.cache.Get(ctx, budgetsCacheKey)
	if err != nil {
		return nil, err
	}
	if found {
		s.logger.Info("budgets cache hit", "key", budgetsCacheKey)
		var budgets []domain.Budget
		if err := json.Unmarshal(cached, &budgets); err != nil {
			return nil, fmt.Errorf("decode cached budgets key=%s: %w", budgetsCacheKey, err)
		}
		return budgets, nil
	}
	s.logger.Info("budgets cache miss", "key", budgetsCacheKey)

	budgets, err := s.budgets.List(ctx)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(budgets)
	if err != nil {
		return nil, fmt.Errorf("encode budgets for cache key=%s: %w", budgetsCacheKey, err)
	}
	if err := s.setCache(ctx, budgetsCacheKey, encoded, budgetsCacheTTL); err != nil {
		return nil, err
	}
	return budgets, nil
}

func (s *Service) GetReportSummary(ctx context.Context, from time.Time, to time.Time) (domain.ReportSummary, error) {
	if err := domain.ValidatePeriod(from, to); err != nil {
		return domain.ReportSummary{}, err
	}

	key := fmt.Sprintf("report:summary:%s:%s", from.Format(time.DateOnly), to.Format(time.DateOnly))
	cached, found, err := s.cache.Get(ctx, key)
	if err != nil {
		return domain.ReportSummary{}, err
	}
	if found {
		s.logger.Info("report cache hit", "key", key)
		var report domain.ReportSummary
		if err := json.Unmarshal(cached, &report); err != nil {
			return domain.ReportSummary{}, fmt.Errorf("decode cached report key=%s: %w", key, err)
		}
		return report, nil
	}
	s.logger.Info("report cache miss", "key", key)

	totals, err := s.expenses.SumByCategoryBetween(ctx, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}
	budgets, err := s.budgets.List(ctx)
	if err != nil {
		return domain.ReportSummary{}, err
	}
	report := domain.NewReportSummary(from, to, totals, budgets)
	encoded, err := json.Marshal(report)
	if err != nil {
		return domain.ReportSummary{}, fmt.Errorf("encode report for cache key=%s: %w", key, err)
	}
	if err := s.setCache(ctx, key, encoded, reportCacheTTL); err != nil {
		return domain.ReportSummary{}, err
	}
	return report, nil
}

func (s *Service) ImportTransactions(ctx context.Context, rows []domain.ImportRow) (domain.ImportResult, error) {
	result := domain.ImportResult{Errors: []domain.ImportError{}}
	for _, row := range rows {
		rowErr := row.Err
		if rowErr == nil {
			_, rowErr = s.AddTransaction(ctx, row.Transaction)
			if rowErr != nil && !errors.Is(rowErr, domain.ErrValidation) && !errors.Is(rowErr, domain.ErrBudgetExceeded) {
				return domain.ImportResult{}, fmt.Errorf("import line %d: %w", row.Line, rowErr)
			}
		}
		if rowErr != nil {
			result.Rejected++
			result.Errors = append(result.Errors, domain.ImportError{Line: row.Line, Message: rowErr.Error()})
			continue
		}
		result.Accepted++
	}
	return result, nil
}

func (s *Service) setCache(ctx context.Context, key string, encoded []byte, ttl time.Duration) error {
	if err := s.cache.Set(ctx, key, encoded, ttl); err != nil {
		return err
	}
	s.logger.Info("cache set", "key", key, "ttl", ttl.String())
	return nil
}

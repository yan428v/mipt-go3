package domain

import (
	"fmt"
	"math"
	"time"
)

type CategoryTotal struct {
	Category string
	Spent    float64
}

type CategorySummary struct {
	Category          string   `json:"category"`
	Spent             float64  `json:"spent"`
	BudgetLimit       *float64 `json:"budget_limit"`
	BudgetUsedPercent *float64 `json:"budget_used_percent"`
}

type ReportSummary struct {
	From       time.Time         `json:"from"`
	To         time.Time         `json:"to"`
	Categories []CategorySummary `json:"categories"`
	Total      float64           `json:"total"`
}

func ValidatePeriod(from time.Time, to time.Time) error {
	if to.Before(from) {
		return fmt.Errorf(
			"%w: 'to' (%s) must not be before 'from' (%s)",
			ErrValidation, to.Format(time.DateOnly), from.Format(time.DateOnly),
		)
	}
	return nil
}

func NewReportSummary(from time.Time, to time.Time, totals []CategoryTotal, budgets []Budget) ReportSummary {
	limits := make(map[string]float64, len(budgets))
	for _, budget := range budgets {
		limits[budget.Category] = budget.Limit
	}

	categories := make([]CategorySummary, 0, len(totals))
	var total float64
	for _, categoryTotal := range totals {
		summary := CategorySummary{Category: categoryTotal.Category, Spent: categoryTotal.Spent}
		if limit, ok := limits[categoryTotal.Category]; ok {
			usedPercent := roundToCents(categoryTotal.Spent / limit * 100)
			summary.BudgetLimit = &limit
			summary.BudgetUsedPercent = &usedPercent
		}
		categories = append(categories, summary)
		total += categoryTotal.Spent
	}

	return ReportSummary{From: from, To: to, Categories: categories, Total: roundToCents(total)}
}

func roundToCents(value float64) float64 {
	return math.Round(value*100) / 100
}

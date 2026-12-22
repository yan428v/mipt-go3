package domain

import (
	"fmt"
	"math"
	"strings"
)

type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

func (b Budget) Validate() error {
	if strings.TrimSpace(b.Category) == "" {
		return fmt.Errorf("%w: category must not be empty", ErrValidation)
	}
	if b.Limit <= 0 {
		return fmt.Errorf("%w: limit must be positive, got %.2f", ErrValidation, b.Limit)
	}
	return nil
}

func (b Budget) CheckLimit(spent float64, amount float64) error {
	if toCents(spent+amount) > toCents(b.Limit) {
		return fmt.Errorf(
			"%w: category=%q limit=%.2f spent=%.2f amount=%.2f",
			ErrBudgetExceeded, b.Category, b.Limit, spent, amount,
		)
	}
	return nil
}

func toCents(value float64) int64 {
	return int64(math.Round(value * 100))
}

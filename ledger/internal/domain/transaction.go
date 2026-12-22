package domain

import (
	"fmt"
	"strings"
	"time"
)

type Transaction struct {
	ID          int64
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}

func (t Transaction) Validate() error {
	if t.Amount <= 0 {
		return fmt.Errorf("%w: amount must be positive, got %.2f", ErrValidation, t.Amount)
	}
	if strings.TrimSpace(t.Category) == "" {
		return fmt.Errorf("%w: category must not be empty", ErrValidation)
	}
	if t.Date.IsZero() {
		return fmt.Errorf("%w: date must be set", ErrValidation)
	}
	return nil
}

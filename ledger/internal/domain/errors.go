package domain

import "errors"

var ErrValidation = errors.New("validation failed")

var ErrBudgetExceeded = errors.New("budget exceeded")

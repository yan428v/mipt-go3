package api

import (
	authv1 "gateway/auth/v1"
	ledgerv1 "gateway/ledger/v1"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type CreateTransactionRequest struct {
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type TransactionResponse struct {
	ID          int64   `json:"id"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type CreateBudgetRequest struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type BudgetResponse struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type CategorySummaryResponse struct {
	Category          string   `json:"category"`
	Spent             float64  `json:"spent"`
	BudgetLimit       *float64 `json:"budget_limit"`
	BudgetUsedPercent *float64 `json:"budget_used_percent"`
}

type ReportSummaryResponse struct {
	From       string                    `json:"from"`
	To         string                    `json:"to"`
	Categories []CategorySummaryResponse `json:"categories"`
	Total      float64                   `json:"total"`
}

type ImportErrorResponse struct {
	Line  int32  `json:"line"`
	Error string `json:"error"`
}

type ImportResponse struct {
	Accepted int32                 `json:"accepted"`
	Rejected int32                 `json:"rejected"`
	Errors   []ImportErrorResponse `json:"errors"`
}

type CredentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func toTransactionResponse(transaction *ledgerv1.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:          transaction.GetId(),
		Amount:      transaction.GetAmount(),
		Category:    transaction.GetCategory(),
		Description: transaction.GetDescription(),
		Date:        transaction.GetDate(),
	}
}

func toTransactionResponses(transactions []*ledgerv1.Transaction) []TransactionResponse {
	responses := make([]TransactionResponse, 0, len(transactions))
	for _, transaction := range transactions {
		responses = append(responses, toTransactionResponse(transaction))
	}
	return responses
}

func toBudgetResponse(budget *ledgerv1.Budget) BudgetResponse {
	return BudgetResponse{Category: budget.GetCategory(), Limit: budget.GetLimit()}
}

func toBudgetResponses(budgets []*ledgerv1.Budget) []BudgetResponse {
	responses := make([]BudgetResponse, 0, len(budgets))
	for _, budget := range budgets {
		responses = append(responses, toBudgetResponse(budget))
	}
	return responses
}

func toReportSummaryResponse(report *ledgerv1.ReportSummaryResponse) ReportSummaryResponse {
	categories := make([]CategorySummaryResponse, 0, len(report.GetCategories()))
	for _, category := range report.GetCategories() {
		categories = append(categories, CategorySummaryResponse{
			Category:          category.GetCategory(),
			Spent:             category.GetSpent(),
			BudgetLimit:       category.BudgetLimit,
			BudgetUsedPercent: category.BudgetUsedPercent,
		})
	}
	return ReportSummaryResponse{From: report.GetFrom(), To: report.GetTo(), Categories: categories, Total: report.GetTotal()}
}

func toImportResponse(result *ledgerv1.ImportTransactionsResponse) ImportResponse {
	importErrors := make([]ImportErrorResponse, 0, len(result.GetErrors()))
	for _, importError := range result.GetErrors() {
		importErrors = append(importErrors, ImportErrorResponse{Line: importError.GetLine(), Error: importError.GetError()})
	}
	return ImportResponse{Accepted: result.GetAccepted(), Rejected: result.GetRejected(), Errors: importErrors}
}

func toRegisterResponse(user *authv1.RegisterResponse) RegisterResponse {
	return RegisterResponse{ID: user.GetId(), Username: user.GetUsername()}
}

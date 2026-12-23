package grpcserver

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"ledger/internal/csvio"
	"ledger/internal/domain"
	"ledger/internal/service"
	ledgerv1 "ledger/ledger/v1"
)

type Server struct {
	ledgerv1.UnimplementedLedgerServiceServer
	service *service.Service
	logger  *slog.Logger
}

func New(service *service.Service, logger *slog.Logger) *Server {
	return &Server{service: service, logger: logger}
}

func (s *Server) AddTransaction(ctx context.Context, request *ledgerv1.CreateTransactionRequest) (*ledgerv1.Transaction, error) {
	date, err := parseDate("date", request.GetDate())
	if err != nil {
		return nil, err
	}
	transaction, err := s.service.AddTransaction(ctx, domain.Transaction{
		Amount:      request.GetAmount(),
		Category:    request.GetCategory(),
		Description: request.GetDescription(),
		Date:        date,
	})
	if err != nil {
		return nil, s.toStatus("AddTransaction", err)
	}
	return toProtoTransaction(transaction), nil
}

func (s *Server) ListTransactions(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ListTransactionsResponse, error) {
	transactions, err := s.service.ListTransactions(ctx)
	if err != nil {
		return nil, s.toStatus("ListTransactions", err)
	}
	response := &ledgerv1.ListTransactionsResponse{Transactions: make([]*ledgerv1.Transaction, 0, len(transactions))}
	for _, transaction := range transactions {
		response.Transactions = append(response.Transactions, toProtoTransaction(transaction))
	}
	return response, nil
}

func (s *Server) SetBudget(ctx context.Context, request *ledgerv1.CreateBudgetRequest) (*ledgerv1.Budget, error) {
	budget, err := s.service.SetBudget(ctx, domain.Budget{Category: request.GetCategory(), Limit: request.GetLimit()})
	if err != nil {
		return nil, s.toStatus("SetBudget", err)
	}
	return &ledgerv1.Budget{Category: budget.Category, Limit: budget.Limit}, nil
}

func (s *Server) ListBudgets(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ListBudgetsResponse, error) {
	budgets, err := s.service.ListBudgets(ctx)
	if err != nil {
		return nil, s.toStatus("ListBudgets", err)
	}
	response := &ledgerv1.ListBudgetsResponse{Budgets: make([]*ledgerv1.Budget, 0, len(budgets))}
	for _, budget := range budgets {
		response.Budgets = append(response.Budgets, &ledgerv1.Budget{Category: budget.Category, Limit: budget.Limit})
	}
	return response, nil
}

func (s *Server) GetReportSummary(ctx context.Context, request *ledgerv1.ReportSummaryRequest) (*ledgerv1.ReportSummaryResponse, error) {
	from, err := parseDate("from", request.GetFrom())
	if err != nil {
		return nil, err
	}
	to, err := parseDate("to", request.GetTo())
	if err != nil {
		return nil, err
	}
	report, err := s.service.GetReportSummary(ctx, from, to)
	if err != nil {
		return nil, s.toStatus("GetReportSummary", err)
	}

	response := &ledgerv1.ReportSummaryResponse{
		From:       report.From.Format(time.DateOnly),
		To:         report.To.Format(time.DateOnly),
		Categories: make([]*ledgerv1.CategorySummary, 0, len(report.Categories)),
		Total:      report.Total,
	}
	for _, category := range report.Categories {
		response.Categories = append(response.Categories, &ledgerv1.CategorySummary{
			Category:          category.Category,
			Spent:             category.Spent,
			BudgetLimit:       category.BudgetLimit,
			BudgetUsedPercent: category.BudgetUsedPercent,
		})
	}
	return response, nil
}

func (s *Server) ImportTransactions(ctx context.Context, request *ledgerv1.ImportTransactionsRequest) (*ledgerv1.ImportTransactionsResponse, error) {
	rows, err := csvio.ParseTransactions(bytes.NewReader(request.GetCsv()))
	if err != nil {
		return nil, s.toStatus("ImportTransactions", err)
	}
	result, err := s.service.ImportTransactions(ctx, rows)
	if err != nil {
		return nil, s.toStatus("ImportTransactions", err)
	}

	response := &ledgerv1.ImportTransactionsResponse{
		Accepted: int32(result.Accepted),
		Rejected: int32(result.Rejected),
		Errors:   make([]*ledgerv1.ImportError, 0, len(result.Errors)),
	}
	for _, importError := range result.Errors {
		response.Errors = append(response.Errors, &ledgerv1.ImportError{Line: int32(importError.Line), Error: importError.Message})
	}
	return response, nil
}

func (s *Server) ExportTransactions(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ExportTransactionsResponse, error) {
	transactions, err := s.service.ListTransactions(ctx)
	if err != nil {
		return nil, s.toStatus("ExportTransactions", err)
	}
	var buffer bytes.Buffer
	if err := csvio.WriteTransactions(&buffer, transactions); err != nil {
		return nil, s.toStatus("ExportTransactions", err)
	}
	return &ledgerv1.ExportTransactionsResponse{Csv: buffer.Bytes()}, nil
}

func (s *Server) toStatus(method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrBudgetExceeded):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	default:
		s.logger.Error("request failed", "method", method, "error", err.Error())
		return status.Error(codes.Internal, err.Error())
	}
}

func parseDate(field string, value string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, status.Errorf(codes.InvalidArgument, "%s must be a date in YYYY-MM-DD format, got %q", field, value)
	}
	return date, nil
}

func toProtoTransaction(transaction domain.Transaction) *ledgerv1.Transaction {
	return &ledgerv1.Transaction{
		Id:          transaction.ID,
		Amount:      transaction.Amount,
		Category:    transaction.Category,
		Description: transaction.Description,
		Date:        transaction.Date.Format(time.DateOnly),
	}
}

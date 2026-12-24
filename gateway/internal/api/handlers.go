package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"

	authv1 "gateway/auth/v1"
	ledgerv1 "gateway/ledger/v1"
)

type handler struct {
	ledger ledgerv1.LedgerServiceClient
	auth   authv1.AuthServiceClient
	logger *slog.Logger
}

func (h *handler) register(w http.ResponseWriter, r *http.Request) {
	var request CredentialsRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	user, err := h.auth.Register(r.Context(), &authv1.RegisterRequest{Username: request.Username, Password: request.Password})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRegisterResponse(user))
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var request CredentialsRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	response, err := h.auth.Login(r.Context(), &authv1.LoginRequest{Username: request.Username, Password: request.Password})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, LoginResponse{Token: response.GetToken()})
}

func (h *handler) createBudget(w http.ResponseWriter, r *http.Request) {
	var request CreateBudgetRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	budget, err := h.ledger.SetBudget(r.Context(), &ledgerv1.CreateBudgetRequest{Category: request.Category, Limit: request.Limit})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBudgetResponse(budget))
}

func (h *handler) listBudgets(w http.ResponseWriter, r *http.Request) {
	response, err := h.ledger.ListBudgets(r.Context(), &emptypb.Empty{})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBudgetResponses(response.GetBudgets()))
}

func (h *handler) createTransaction(w http.ResponseWriter, r *http.Request) {
	var request CreateTransactionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateDate("date", request.Date); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	transaction, err := h.ledger.AddTransaction(r.Context(), &ledgerv1.CreateTransactionRequest{
		Amount:      request.Amount,
		Category:    request.Category,
		Description: request.Description,
		Date:        request.Date,
	})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTransactionResponse(transaction))
}

func (h *handler) listTransactions(w http.ResponseWriter, r *http.Request) {
	response, err := h.ledger.ListTransactions(r.Context(), &emptypb.Empty{})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toTransactionResponses(response.GetTransactions()))
}

func (h *handler) exportTransactions(w http.ResponseWriter, r *http.Request) {
	response, err := h.ledger.ExportTransactions(r.Context(), &emptypb.Empty{})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="transactions.csv"`)
	w.Write(response.GetCsv())
}

func (h *handler) importTransactions(w http.ResponseWriter, r *http.Request) {
	csvBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("read request body: %v", err))
		return
	}
	result, err := h.ledger.ImportTransactions(r.Context(), &ledgerv1.ImportTransactionsRequest{Csv: csvBody})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toImportResponse(result))
}

func (h *handler) reportSummary(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if err := validateDate("from", from); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateDate("to", to); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	report, err := h.ledger.GetReportSummary(r.Context(), &ledgerv1.ReportSummaryRequest{From: from, To: to})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toReportSummaryResponse(report))
}

func decodeJSON[T any](r *http.Request, target *T) error {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}

func validateDate(field string, value string) error {
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		return fmt.Errorf("%s must be a date in YYYY-MM-DD format, got %q", field, value)
	}
	return nil
}

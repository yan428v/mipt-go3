package api

import (
	"log/slog"
	"net/http"

	authv1 "gateway/auth/v1"
	ledgerv1 "gateway/ledger/v1"
)

func NewRouter(ledger ledgerv1.LedgerServiceClient, auth authv1.AuthServiceClient, jwtSecret []byte, logger *slog.Logger) http.Handler {
	h := &handler{ledger: ledger, auth: auth, logger: logger}

	protected := http.NewServeMux()
	protected.HandleFunc("POST /api/budgets", h.createBudget)
	protected.HandleFunc("GET /api/budgets", h.listBudgets)
	protected.HandleFunc("POST /api/transactions", h.createTransaction)
	protected.HandleFunc("GET /api/transactions", h.listTransactions)
	protected.HandleFunc("GET /api/transactions/export.csv", h.exportTransactions)
	protected.HandleFunc("POST /api/transactions/import", h.importTransactions)
	protected.HandleFunc("GET /api/reports/summary", h.reportSummary)
	protected.HandleFunc("/", notFound)

	api := http.NewServeMux()
	api.HandleFunc("POST /api/auth/register", h.register)
	api.HandleFunc("POST /api/auth/login", h.login)
	api.Handle("/api/", requireJWT(jwtSecret)(protected))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", ping)
	mux.Handle("/api/", logRequests(logger)(api))
	mux.HandleFunc("/", notFound)

	return mux
}

func ping(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("pong"))
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not found")
}

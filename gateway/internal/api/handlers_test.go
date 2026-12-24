package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	authv1 "gateway/auth/v1"
	ledgerv1 "gateway/ledger/v1"
)

const jsonContentType = "application/json; charset=utf-8"

var testSecret = []byte("test-secret")

type fakeLedger struct {
	ledgerv1.LedgerServiceClient
	err          error
	transaction  *ledgerv1.Transaction
	transactions []*ledgerv1.Transaction
	budget       *ledgerv1.Budget
	budgets      []*ledgerv1.Budget
	report       *ledgerv1.ReportSummaryResponse
	importResult *ledgerv1.ImportTransactionsResponse
	csv          []byte
	importedCSV  []byte
}

func (f *fakeLedger) AddTransaction(context.Context, *ledgerv1.CreateTransactionRequest, ...grpc.CallOption) (*ledgerv1.Transaction, error) {
	return f.transaction, f.err
}

func (f *fakeLedger) ListTransactions(context.Context, *emptypb.Empty, ...grpc.CallOption) (*ledgerv1.ListTransactionsResponse, error) {
	return &ledgerv1.ListTransactionsResponse{Transactions: f.transactions}, f.err
}

func (f *fakeLedger) SetBudget(context.Context, *ledgerv1.CreateBudgetRequest, ...grpc.CallOption) (*ledgerv1.Budget, error) {
	return f.budget, f.err
}

func (f *fakeLedger) ListBudgets(context.Context, *emptypb.Empty, ...grpc.CallOption) (*ledgerv1.ListBudgetsResponse, error) {
	return &ledgerv1.ListBudgetsResponse{Budgets: f.budgets}, f.err
}

func (f *fakeLedger) GetReportSummary(context.Context, *ledgerv1.ReportSummaryRequest, ...grpc.CallOption) (*ledgerv1.ReportSummaryResponse, error) {
	return f.report, f.err
}

func (f *fakeLedger) ImportTransactions(_ context.Context, request *ledgerv1.ImportTransactionsRequest, _ ...grpc.CallOption) (*ledgerv1.ImportTransactionsResponse, error) {
	f.importedCSV = request.GetCsv()
	return f.importResult, f.err
}

func (f *fakeLedger) ExportTransactions(context.Context, *emptypb.Empty, ...grpc.CallOption) (*ledgerv1.ExportTransactionsResponse, error) {
	return &ledgerv1.ExportTransactionsResponse{Csv: f.csv}, f.err
}

type fakeAuth struct {
	authv1.AuthServiceClient
	err   error
	user  *authv1.RegisterResponse
	token string
}

func (f *fakeAuth) Register(context.Context, *authv1.RegisterRequest, ...grpc.CallOption) (*authv1.RegisterResponse, error) {
	return f.user, f.err
}

func (f *fakeAuth) Login(context.Context, *authv1.LoginRequest, ...grpc.CallOption) (*authv1.LoginResponse, error) {
	return &authv1.LoginResponse{Token: f.token}, f.err
}

type request struct {
	method string
	path   string
	body   string
	token  string
}

func serve(ledger *fakeLedger, auth *fakeAuth, req request) *httptest.ResponseRecorder {
	router := NewRouter(ledger, auth, testSecret, slog.New(slog.NewTextHandler(io.Discard, nil)))
	httpRequest := httptest.NewRequest(req.method, req.path, strings.NewReader(req.body))
	if req.token != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+req.token)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httpRequest)
	return recorder
}

func signToken(t *testing.T, secret []byte, expiresAt time.Time) string {
	t.Helper()
	claims := jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(expiresAt)}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func validToken(t *testing.T) string {
	t.Helper()
	return signToken(t, testSecret, time.Now().Add(time.Hour))
}

func assertResponse(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantBody string) {
	t.Helper()
	if recorder.Code != wantStatus {
		t.Fatalf("status = %d, want %d, body = %s", recorder.Code, wantStatus, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != jsonContentType {
		t.Errorf("Content-Type = %q, want %q", got, jsonContentType)
	}
	if got := strings.TrimSpace(recorder.Body.String()); got != wantBody {
		t.Errorf("body = %s, want %s", got, wantBody)
	}
}

func assertErrorResponse(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if recorder.Code != wantStatus {
		t.Fatalf("status = %d, want %d, body = %s", recorder.Code, wantStatus, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != jsonContentType {
		t.Errorf("Content-Type = %q, want %q", got, jsonContentType)
	}
	if body := recorder.Body.String(); !strings.HasPrefix(body, `{"error":"`) {
		t.Errorf("body = %s, want JSON of the form {\"error\":\"...\"}", body)
	}
}

func TestPing(t *testing.T) {
	t.Parallel()
	recorder := serve(&fakeLedger{}, &fakeAuth{}, request{method: http.MethodGet, path: "/ping"})
	if recorder.Code != http.StatusOK || recorder.Body.String() != "pong" {
		t.Fatalf("GET /ping = %d %q, want 200 \"pong\"", recorder.Code, recorder.Body.String())
	}
}

func TestProtectedEndpointsRequireJWT(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "no token", token: "", wantStatus: http.StatusUnauthorized},
		{name: "malformed token", token: "not-a-jwt", wantStatus: http.StatusUnauthorized},
		{name: "wrong secret", token: signToken(t, []byte("other-secret"), time.Now().Add(time.Hour)), wantStatus: http.StatusUnauthorized},
		{name: "expired token", token: signToken(t, testSecret, time.Now().Add(-time.Hour)), wantStatus: http.StatusUnauthorized},
		{name: "valid token", token: validToken(t), wantStatus: http.StatusOK},
	}

	paths := []string{"/api/budgets", "/api/transactions", "/api/transactions/export.csv", "/api/reports/summary?from=2025-09-01&to=2025-09-30"}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			for _, path := range paths {
				recorder := serve(&fakeLedger{report: &ledgerv1.ReportSummaryResponse{}}, &fakeAuth{}, request{method: http.MethodGet, path: path, token: test.token})
				if recorder.Code != test.wantStatus {
					t.Errorf("GET %s status = %d, want %d", path, recorder.Code, test.wantStatus)
				}
				if test.wantStatus == http.StatusUnauthorized {
					assertErrorResponse(t, recorder, http.StatusUnauthorized)
				}
			}
		})
	}
}

func TestAuthEndpoints(t *testing.T) {
	t.Parallel()

	t.Run("register ok", func(t *testing.T) {
		t.Parallel()
		auth := &fakeAuth{user: &authv1.RegisterResponse{Id: 1, Username: "yan"}}
		recorder := serve(&fakeLedger{}, auth, request{method: http.MethodPost, path: "/api/auth/register", body: `{"username":"yan","password":"secret-password"}`})
		assertResponse(t, recorder, http.StatusCreated, `{"id":1,"username":"yan"}`)
	})
	t.Run("register bad json", func(t *testing.T) {
		t.Parallel()
		recorder := serve(&fakeLedger{}, &fakeAuth{}, request{method: http.MethodPost, path: "/api/auth/register", body: `{"username":`})
		assertErrorResponse(t, recorder, http.StatusBadRequest)
	})
	t.Run("register duplicate", func(t *testing.T) {
		t.Parallel()
		auth := &fakeAuth{err: status.Error(codes.AlreadyExists, "user already exists")}
		recorder := serve(&fakeLedger{}, auth, request{method: http.MethodPost, path: "/api/auth/register", body: `{"username":"yan","password":"secret-password"}`})
		assertResponse(t, recorder, http.StatusConflict, `{"error":"user already exists"}`)
	})
	t.Run("login ok", func(t *testing.T) {
		t.Parallel()
		recorder := serve(&fakeLedger{}, &fakeAuth{token: "signed.jwt.token"}, request{method: http.MethodPost, path: "/api/auth/login", body: `{"username":"yan","password":"secret-password"}`})
		assertResponse(t, recorder, http.StatusOK, `{"token":"signed.jwt.token"}`)
	})
	t.Run("login wrong password", func(t *testing.T) {
		t.Parallel()
		auth := &fakeAuth{err: status.Error(codes.Unauthenticated, "invalid username or password")}
		recorder := serve(&fakeLedger{}, auth, request{method: http.MethodPost, path: "/api/auth/login", body: `{"username":"yan","password":"wrong-password"}`})
		assertResponse(t, recorder, http.StatusUnauthorized, `{"error":"invalid username or password"}`)
	})
}

func TestBudgets(t *testing.T) {
	t.Parallel()

	createTests := []struct {
		name       string
		body       string
		ledger     *fakeLedger
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ok",
			body:       `{"category":"еда","limit":5000}`,
			ledger:     &fakeLedger{budget: &ledgerv1.Budget{Category: "еда", Limit: 5000}},
			wantStatus: http.StatusCreated,
			wantBody:   `{"category":"еда","limit":5000}`,
		},
		{
			name:       "bad json",
			body:       `{"category":"еда","limit":"много"}`,
			ledger:     &fakeLedger{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error from ledger",
			body:       `{"category":"еда","limit":0}`,
			ledger:     &fakeLedger{err: status.Error(codes.InvalidArgument, "validation failed: limit must be positive, got 0.00")},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"validation failed: limit must be positive, got 0.00"}`,
		},
		{
			name:       "internal error from ledger",
			body:       `{"category":"еда","limit":5000}`,
			ledger:     &fakeLedger{err: status.Error(codes.Internal, "upsert budget: connection refused")},
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"error":"internal server error"}`,
		},
	}

	for _, test := range createTests {
		t.Run("create "+test.name, func(t *testing.T) {
			t.Parallel()
			recorder := serve(test.ledger, &fakeAuth{}, request{method: http.MethodPost, path: "/api/budgets", body: test.body, token: validToken(t)})
			if test.wantBody == "" {
				assertErrorResponse(t, recorder, test.wantStatus)
				return
			}
			assertResponse(t, recorder, test.wantStatus, test.wantBody)
		})
	}

	t.Run("list", func(t *testing.T) {
		t.Parallel()
		ledger := &fakeLedger{budgets: []*ledgerv1.Budget{{Category: "еда", Limit: 5000}}}
		recorder := serve(ledger, &fakeAuth{}, request{method: http.MethodGet, path: "/api/budgets", token: validToken(t)})
		assertResponse(t, recorder, http.StatusOK, `[{"category":"еда","limit":5000}]`)
	})
	t.Run("list empty", func(t *testing.T) {
		t.Parallel()
		recorder := serve(&fakeLedger{}, &fakeAuth{}, request{method: http.MethodGet, path: "/api/budgets", token: validToken(t)})
		assertResponse(t, recorder, http.StatusOK, `[]`)
	})
}

func TestTransactions(t *testing.T) {
	t.Parallel()
	lunch := &ledgerv1.Transaction{Id: 1, Amount: 450, Category: "еда", Description: "ланч", Date: "2025-09-10"}
	const lunchJSON = `{"id":1,"amount":450,"category":"еда","description":"ланч","date":"2025-09-10"}`

	createTests := []struct {
		name       string
		body       string
		ledger     *fakeLedger
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ok",
			body:       `{"amount":450,"category":"еда","description":"ланч","date":"2025-09-10"}`,
			ledger:     &fakeLedger{transaction: lunch},
			wantStatus: http.StatusCreated,
			wantBody:   lunchJSON,
		},
		{
			name:       "bad json",
			body:       `{"amount":450,`,
			ledger:     &fakeLedger{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "bad date",
			body:       `{"amount":450,"category":"еда","description":"ланч","date":"10.09.2025"}`,
			ledger:     &fakeLedger{},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"date must be a date in YYYY-MM-DD format, got \"10.09.2025\""}`,
		},
		{
			name:       "validation error from ledger",
			body:       `{"amount":-50,"category":"еда","description":"ланч","date":"2025-09-10"}`,
			ledger:     &fakeLedger{err: status.Error(codes.InvalidArgument, "validation failed: amount must be positive, got -50.00")},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"validation failed: amount must be positive, got -50.00"}`,
		},
		{
			name:       "budget exceeded",
			body:       `{"amount":6000,"category":"еда","description":"банкет","date":"2025-09-10"}`,
			ledger:     &fakeLedger{err: status.Error(codes.FailedPrecondition, "budget exceeded")},
			wantStatus: http.StatusConflict,
			wantBody:   `{"error":"budget exceeded"}`,
		},
		{
			name:       "ledger deadline exceeded",
			body:       `{"amount":450,"category":"еда","description":"ланч","date":"2025-09-10"}`,
			ledger:     &fakeLedger{err: status.Error(codes.DeadlineExceeded, "context deadline exceeded")},
			wantStatus: http.StatusGatewayTimeout,
			wantBody:   `{"error":"context deadline exceeded"}`,
		},
		{
			name:       "internal error from ledger",
			body:       `{"amount":450,"category":"еда","description":"ланч","date":"2025-09-10"}`,
			ledger:     &fakeLedger{err: status.Error(codes.Internal, "insert expense: connection refused")},
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"error":"internal server error"}`,
		},
	}

	for _, test := range createTests {
		t.Run("create "+test.name, func(t *testing.T) {
			t.Parallel()
			recorder := serve(test.ledger, &fakeAuth{}, request{method: http.MethodPost, path: "/api/transactions", body: test.body, token: validToken(t)})
			if test.wantBody == "" {
				assertErrorResponse(t, recorder, test.wantStatus)
				return
			}
			assertResponse(t, recorder, test.wantStatus, test.wantBody)
		})
	}

	t.Run("list", func(t *testing.T) {
		t.Parallel()
		ledger := &fakeLedger{transactions: []*ledgerv1.Transaction{lunch}}
		recorder := serve(ledger, &fakeAuth{}, request{method: http.MethodGet, path: "/api/transactions", token: validToken(t)})
		assertResponse(t, recorder, http.StatusOK, "["+lunchJSON+"]")
	})
	t.Run("list empty", func(t *testing.T) {
		t.Parallel()
		recorder := serve(&fakeLedger{}, &fakeAuth{}, request{method: http.MethodGet, path: "/api/transactions", token: validToken(t)})
		assertResponse(t, recorder, http.StatusOK, `[]`)
	})
}

func TestReportSummary(t *testing.T) {
	t.Parallel()
	limit := 5000.0
	usedPercent := 9.0
	report := &ledgerv1.ReportSummaryResponse{
		From: "2025-09-01",
		To:   "2025-09-30",
		Categories: []*ledgerv1.CategorySummary{
			{Category: "еда", Spent: 450, BudgetLimit: &limit, BudgetUsedPercent: &usedPercent},
			{Category: "одежда", Spent: 1000},
		},
		Total: 1450,
	}

	tests := []struct {
		name       string
		path       string
		ledger     *fakeLedger
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ok",
			path:       "/api/reports/summary?from=2025-09-01&to=2025-09-30",
			ledger:     &fakeLedger{report: report},
			wantStatus: http.StatusOK,
			wantBody: `{"from":"2025-09-01","to":"2025-09-30","categories":[` +
				`{"category":"еда","spent":450,"budget_limit":5000,"budget_used_percent":9},` +
				`{"category":"одежда","spent":1000,"budget_limit":null,"budget_used_percent":null}],"total":1450}`,
		},
		{
			name:       "missing from",
			path:       "/api/reports/summary?to=2025-09-30",
			ledger:     &fakeLedger{},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"from must be a date in YYYY-MM-DD format, got \"\""}`,
		},
		{
			name:       "bad to",
			path:       "/api/reports/summary?from=2025-09-01&to=30.09.2025",
			ledger:     &fakeLedger{},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"to must be a date in YYYY-MM-DD format, got \"30.09.2025\""}`,
		},
		{
			name:       "to before from rejected by ledger",
			path:       "/api/reports/summary?from=2025-09-30&to=2025-09-01",
			ledger:     &fakeLedger{err: status.Error(codes.InvalidArgument, "validation failed: 'to' must not be before 'from'")},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"validation failed: 'to' must not be before 'from'"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			recorder := serve(test.ledger, &fakeAuth{}, request{method: http.MethodGet, path: test.path, token: validToken(t)})
			assertResponse(t, recorder, test.wantStatus, test.wantBody)
		})
	}
}

func TestExportTransactions(t *testing.T) {
	t.Parallel()
	const csv = "date,amount,category,description\n2025-09-10,450.00,еда,ланч\n"

	recorder := serve(&fakeLedger{csv: []byte(csv)}, &fakeAuth{}, request{method: http.MethodGet, path: "/api/transactions/export.csv", token: validToken(t)})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/csv; charset=utf-8", got)
	}
	if recorder.Body.String() != csv {
		t.Errorf("body = %q, want %q", recorder.Body.String(), csv)
	}
}

func TestImportTransactions(t *testing.T) {
	t.Parallel()
	const csv = "date,amount,category,description\n2025-09-10,450.00,еда,ланч\n2025-09-10,много,еда,ланч\n"

	t.Run("ok with rejected line", func(t *testing.T) {
		t.Parallel()
		ledger := &fakeLedger{importResult: &ledgerv1.ImportTransactionsResponse{
			Accepted: 1,
			Rejected: 1,
			Errors:   []*ledgerv1.ImportError{{Line: 3, Error: "amount must be a number"}},
		}}
		recorder := serve(ledger, &fakeAuth{}, request{method: http.MethodPost, path: "/api/transactions/import", body: csv, token: validToken(t)})
		assertResponse(t, recorder, http.StatusOK, `{"accepted":1,"rejected":1,"errors":[{"line":3,"error":"amount must be a number"}]}`)
		if string(ledger.importedCSV) != csv {
			t.Errorf("ledger received %q, want %q", ledger.importedCSV, csv)
		}
	})
	t.Run("invalid file", func(t *testing.T) {
		t.Parallel()
		ledger := &fakeLedger{err: status.Error(codes.InvalidArgument, "validation failed: csv is empty")}
		recorder := serve(ledger, &fakeAuth{}, request{method: http.MethodPost, path: "/api/transactions/import", body: "", token: validToken(t)})
		assertResponse(t, recorder, http.StatusBadRequest, `{"error":"validation failed: csv is empty"}`)
	})
}

func TestUnknownRoute(t *testing.T) {
	t.Parallel()
	recorder := serve(&fakeLedger{}, &fakeAuth{}, request{method: http.MethodGet, path: "/api/unknown", token: validToken(t)})
	assertResponse(t, recorder, http.StatusNotFound, `{"error":"not found"}`)
}

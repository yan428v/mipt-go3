package csvio

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"ledger/internal/domain"
)

func TestParseTransactions(t *testing.T) {
	t.Parallel()

	type wantRow struct {
		line        int
		transaction domain.Transaction
		hasErr      bool
	}
	lunch := domain.Transaction{Amount: 450.5, Category: "еда", Description: "ланч, кофе", Date: time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC)}

	tests := []struct {
		name     string
		input    string
		wantErr  error
		wantRows []wantRow
	}{
		{name: "empty file", input: "", wantErr: domain.ErrValidation},
		{name: "wrong header", input: "amount,date,category,description\n", wantErr: domain.ErrValidation},
		{name: "header only", input: "date,amount,category,description\n", wantRows: []wantRow{}},
		{
			name:     "valid row with quoted comma",
			input:    "date,amount,category,description\n2025-09-10,450.50,еда,\"ланч, кофе\"\n",
			wantRows: []wantRow{{line: 2, transaction: lunch}},
		},
		{
			name: "bad rows are reported with their line and do not stop parsing",
			input: "date,amount,category,description\n" +
				"10.09.2025,450.50,еда,ланч\n" +
				"2025-09-10,много,еда,ланч\n" +
				"2025-09-10,450.50\n" +
				"2025-09-10,450.50,еда,\"ланч, кофе\"\n",
			wantRows: []wantRow{{line: 2, hasErr: true}, {line: 3, hasErr: true}, {line: 4, hasErr: true}, {line: 5, transaction: lunch}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			rows, err := ParseTransactions(strings.NewReader(test.input))
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ParseTransactions() error = %v, want %v", err, test.wantErr)
			}
			if len(rows) != len(test.wantRows) {
				t.Fatalf("ParseTransactions() returned %d rows, want %d: %+v", len(rows), len(test.wantRows), rows)
			}
			for i, want := range test.wantRows {
				got := rows[i]
				if got.Line != want.line || (got.Err != nil) != want.hasErr || got.Transaction != want.transaction {
					t.Errorf("row %d = %+v, want line=%d hasErr=%v transaction=%+v", i, got, want.line, want.hasErr, want.transaction)
				}
			}
		})
	}
}

func TestWriteTransactions(t *testing.T) {
	t.Parallel()
	transactions := []domain.Transaction{
		{ID: 2, Amount: 450.5, Category: "еда", Description: "ланч, кофе", Date: time.Date(2025, 9, 10, 0, 0, 0, 0, time.UTC)},
		{ID: 1, Amount: 60, Category: "транспорт", Description: "", Date: time.Date(2025, 9, 9, 0, 0, 0, 0, time.UTC)},
	}
	want := "date,amount,category,description\n" +
		"2025-09-10,450.50,еда,\"ланч, кофе\"\n" +
		"2025-09-09,60.00,транспорт,\n"

	var buffer bytes.Buffer
	if err := WriteTransactions(&buffer, transactions); err != nil {
		t.Fatalf("WriteTransactions() error = %v", err)
	}
	if buffer.String() != want {
		t.Fatalf("WriteTransactions() = %q, want %q", buffer.String(), want)
	}
}

package csvio

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"ledger/internal/domain"
)

var header = []string{"date", "amount", "category", "description"}

func ParseTransactions(r io.Reader) ([]domain.ImportRow, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	firstRecord, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: csv is empty", domain.ErrValidation)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: read csv header: %v", domain.ErrValidation, err)
	}
	if !slices.Equal(trimFields(firstRecord), header) {
		return nil, fmt.Errorf("%w: csv header must be %q, got %q", domain.ErrValidation, strings.Join(header, ","), strings.Join(firstRecord, ","))
	}

	rows := []domain.ImportRow{}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		var parseErr *csv.ParseError
		if errors.As(err, &parseErr) {
			rows = append(rows, domain.ImportRow{Line: parseErr.StartLine, Err: err})
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read csv: %w", err)
		}
		line, _ := reader.FieldPos(0)
		transaction, err := parseRecord(trimFields(record))
		rows = append(rows, domain.ImportRow{Line: line, Transaction: transaction, Err: err})
	}
}

func WriteTransactions(w io.Writer, transactions []domain.Transaction) error {
	writer := csv.NewWriter(w)
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("write csv header: %w", err)
	}
	for _, transaction := range transactions {
		record := []string{
			transaction.Date.Format(time.DateOnly),
			strconv.FormatFloat(transaction.Amount, 'f', 2, 64),
			transaction.Category,
			transaction.Description,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write csv record id=%d: %w", transaction.ID, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush csv: %w", err)
	}
	return nil
}

func parseRecord(record []string) (domain.Transaction, error) {
	if len(record) != len(header) {
		return domain.Transaction{}, fmt.Errorf("expected %d fields, got %d", len(header), len(record))
	}
	date, err := time.Parse(time.DateOnly, record[0])
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("date must be YYYY-MM-DD, got %q", record[0])
	}
	amount, err := strconv.ParseFloat(record[1], 64)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("amount must be a number, got %q", record[1])
	}
	return domain.Transaction{Date: date, Amount: amount, Category: record[2], Description: record[3]}, nil
}

func trimFields(record []string) []string {
	trimmed := make([]string, len(record))
	for i, field := range record {
		trimmed[i] = strings.TrimSpace(field)
	}
	return trimmed
}

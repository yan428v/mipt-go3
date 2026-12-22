package domain

type ImportRow struct {
	Line        int
	Transaction Transaction
	Err         error
}

type ImportError struct {
	Line    int
	Message string
}

type ImportResult struct {
	Accepted int
	Rejected int
	Errors   []ImportError
}

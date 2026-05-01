package port

import "context"

type ReceiptAnalysisResult struct {
	AmountCents int64
	Currency    string
	Category    string
	Description string
	Confidence  float64
}

type ReceiptAnalyzer interface {
	Analyze(ctx context.Context, imageBytes []byte, mimeType string) (*ReceiptAnalysisResult, error)
}

type FinancialAdvisor interface {
	Advise(ctx context.Context, question string) (string, error)
}

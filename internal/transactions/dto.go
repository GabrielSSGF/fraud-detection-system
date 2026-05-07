package transactions

type CreateTransactionRequest struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type TransactionResponse struct {
	ID        string  `json:"id"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

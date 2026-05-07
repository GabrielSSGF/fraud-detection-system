package transactions

import "time"

type Transaction struct {
	ID        string
	UserID    string
	Amount    float64
	Currency  string
	Status    string
	CreatedAt time.Time
}

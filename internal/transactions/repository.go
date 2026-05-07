package transactions

import "context"

type Repository interface {
	Create(ctx context.Context, tx Transaction) error
	FindByID(ctx context.Context, id string) (*Transaction, error)
	ListByUserID(
		ctx context.Context,
		userID string,
		limit int,
		cursor string,
	) ([]Transaction, error)
}

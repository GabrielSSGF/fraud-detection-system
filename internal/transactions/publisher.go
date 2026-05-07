package transactions

import "context"

type Publisher interface {
	PublishTransactionCreated(
		ctx context.Context,
		tx Transaction,
	) error
}

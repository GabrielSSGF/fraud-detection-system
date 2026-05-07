package transactions

import "context"

type Service struct {
	repo      Repository
	publisher Publisher
}

func NewService(
	repo Repository,
	publisher Publisher,
) *Service {
	return &Service{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *Service) Create(
	ctx context.Context,
	req CreateTransactionRequest,
	userID string,
) error {
	// TODO:
	// 1. validate
	// 2. persist
	// 3. publish event

	return nil
}

func (s *Service) GetByID(
	ctx context.Context,
	id string,
) (*Transaction, error) {
	// TODO
	return nil, nil
}

func (s *Service) List(
	ctx context.Context,
	userID string,
	limit int,
	cursor string,
) ([]Transaction, error) {
	// TODO
	return nil, nil
}

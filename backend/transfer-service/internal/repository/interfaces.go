package repository

import (
	"context"
	"transfer-service/internal/domain"
)

type TransferRepository interface {
	Create(ctx context.Context, transfer *domain.Transfer) error
	GetByID(ctx context.Context, id string) (*domain.Transfer, error)
	Update(ctx context.Context, transfer *domain.Transfer) error
	List(ctx context.Context, limit, offset int) ([]*domain.Transfer, error)
	ListIDs(ctx context.Context, limit, offset int) ([]string, error)
}

type IdempotencyRepository interface {
	Create(ctx context.Context, record *domain.IdempotencyRecord) error
	GetByKey(ctx context.Context, key string) (*domain.IdempotencyRecord, error)
	Update(ctx context.Context, record *domain.IdempotencyRecord) error
	DeleteExpired(ctx context.Context) error
}

type OutboxRepository interface {
	Create(ctx context.Context, event *domain.OutboxEvent) error
	GetUnpublished(ctx context.Context, limit int) ([]*domain.OutboxEvent, error)
	MarkAsPublished(ctx context.Context, eventID string) error
}

type LocationRepository interface {
	GetCapacity(ctx context.Context, location string) (current, max int, err error)
	ValidateLocation(ctx context.Context, location string) error
}

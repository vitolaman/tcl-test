package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"transfer-service/internal/domain"

	_ "github.com/lib/pq"
)

type SQLTransferRepository struct {
	db *sql.DB
}

func NewSQLTransferRepository(db *sql.DB) *SQLTransferRepository {
	return &SQLTransferRepository{db: db}
}

func (r *SQLTransferRepository) Create(ctx context.Context, transfer *domain.Transfer) error {
	query := `
		INSERT INTO transfers (
			id, pallet_id, from_location, to_location, status,
			requested_by, approved_by, completed_by,
			requested_at, approved_at, completed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.ExecContext(ctx, query,
		transfer.ID, transfer.PalletID, transfer.FromLocation, transfer.ToLocation,
		transfer.Status, transfer.RequestedBy, transfer.ApprovedBy, transfer.CompletedBy,
		transfer.RequestedAt, transfer.ApprovedAt, transfer.CompletedAt,
	)

	return err
}

func (r *SQLTransferRepository) GetByID(ctx context.Context, id string) (*domain.Transfer, error) {
	query := `
		SELECT id, pallet_id, from_location, to_location, status,
			   requested_by, approved_by, completed_by,
			   requested_at, approved_at, completed_at
		FROM transfers 
		WHERE id = $1
	`

	transfer := &domain.Transfer{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&transfer.ID, &transfer.PalletID, &transfer.FromLocation, &transfer.ToLocation,
		&transfer.Status, &transfer.RequestedBy, &transfer.ApprovedBy, &transfer.CompletedBy,
		&transfer.RequestedAt, &transfer.ApprovedAt, &transfer.CompletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transfer not found: %s", id)
	}
	if err != nil {
		return nil, err
	}

	transfer.Timeline = r.buildTimeline(transfer)

	return transfer, nil
}

func (r *SQLTransferRepository) Update(ctx context.Context, transfer *domain.Transfer) error {
	query := `
		UPDATE transfers SET
			status = $1, approved_by = $2, completed_by = $3,
			approved_at = $4, completed_at = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`

	_, err := r.db.ExecContext(ctx, query,
		transfer.Status, transfer.ApprovedBy, transfer.CompletedBy,
		transfer.ApprovedAt, transfer.CompletedAt, transfer.ID,
	)

	return err
}

func (r *SQLTransferRepository) List(ctx context.Context, limit, offset int) ([]*domain.Transfer, error) {
	query := `
		SELECT id, pallet_id, from_location, to_location, status,
			   requested_by, approved_by, completed_by,
			   requested_at, approved_at, completed_at
		FROM transfers 
		ORDER BY requested_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transfers []*domain.Transfer
	for rows.Next() {
		transfer := &domain.Transfer{}
		err := rows.Scan(
			&transfer.ID, &transfer.PalletID, &transfer.FromLocation, &transfer.ToLocation,
			&transfer.Status, &transfer.RequestedBy, &transfer.ApprovedBy, &transfer.CompletedBy,
			&transfer.RequestedAt, &transfer.ApprovedAt, &transfer.CompletedAt,
		)
		if err != nil {
			return nil, err
		}

		transfer.Timeline = r.buildTimeline(transfer)
		transfers = append(transfers, transfer)
	}

	return transfers, rows.Err()
}

func (r *SQLTransferRepository) ListIDs(ctx context.Context, limit, offset int) ([]string, error) {
	query := `
		SELECT id
		FROM transfers 
		ORDER BY requested_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transferIDs []string
	for rows.Next() {
		var id string
		err := rows.Scan(&id)
		if err != nil {
			return nil, err
		}
		transferIDs = append(transferIDs, id)
	}

	return transferIDs, rows.Err()
}

func (r *SQLTransferRepository) buildTimeline(transfer *domain.Transfer) []domain.TimelineEntry {
	var timeline []domain.TimelineEntry

	timeline = append(timeline, domain.TimelineEntry{
		Status:    domain.StatusRequested,
		Timestamp: transfer.RequestedAt,
		Actor:     transfer.RequestedBy,
	})

	if transfer.ApprovedAt != nil && transfer.ApprovedBy != nil {
		timeline = append(timeline, domain.TimelineEntry{
			Status:    domain.StatusAccepted,
			Timestamp: *transfer.ApprovedAt,
			Actor:     *transfer.ApprovedBy,
		})
	}

	if transfer.CompletedAt != nil && transfer.CompletedBy != nil {
		timeline = append(timeline, domain.TimelineEntry{
			Status:    domain.StatusCompleted,
			Timestamp: *transfer.CompletedAt,
			Actor:     *transfer.CompletedBy,
		})
	}

	return timeline
}

type SQLIdempotencyRepository struct {
	db *sql.DB
}

func NewSQLIdempotencyRepository(db *sql.DB) *SQLIdempotencyRepository {
	return &SQLIdempotencyRepository{db: db}
}

func (r *SQLIdempotencyRepository) Create(ctx context.Context, record *domain.IdempotencyRecord) error {
	query := `
		INSERT INTO idempotency_records (
			idempotency_key, transfer_id, request_status,
			response_body, expires_at
		) VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.ExecContext(ctx, query,
		record.Key, record.TransferID, record.RequestStatus,
		record.ResponseBody, record.ExpiresAt,
	)

	return err
}

func (r *SQLIdempotencyRepository) GetByKey(ctx context.Context, key string) (*domain.IdempotencyRecord, error) {
	query := `
		SELECT idempotency_key, transfer_id, request_status,
			   response_body, expires_at, created_at
		FROM idempotency_records 
		WHERE idempotency_key = $1
	`

	record := &domain.IdempotencyRecord{}
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&record.Key, &record.TransferID, &record.RequestStatus,
		&record.ResponseBody, &record.ExpiresAt, &record.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("idempotency record not found: %s", key)
	}

	return record, err
}

func (r *SQLIdempotencyRepository) Update(ctx context.Context, record *domain.IdempotencyRecord) error {
	query := `
		UPDATE idempotency_records SET
			request_status = $1, response_body = $2
		WHERE idempotency_key = $3
	`

	_, err := r.db.ExecContext(ctx, query,
		record.RequestStatus, record.ResponseBody, record.Key,
	)

	return err
}

func (r *SQLIdempotencyRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM idempotency_records WHERE expires_at < $1`
	_, err := r.db.ExecContext(ctx, query, time.Now().UTC())
	return err
}

type SQLOutboxRepository struct {
	db *sql.DB
}

func NewSQLOutboxRepository(db *sql.DB) *SQLOutboxRepository {
	return &SQLOutboxRepository{db: db}
}

func (r *SQLOutboxRepository) Create(ctx context.Context, event *domain.OutboxEvent) error {
	query := `
		INSERT INTO transfer_outbox (
			id, event_type, event_version, correlation_id,
			payload, metadata, published
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.ExecContext(ctx, query,
		event.ID, event.EventType, event.EventVersion, event.CorrelationID,
		event.Payload, event.Metadata, event.Published,
	)

	return err
}

func (r *SQLOutboxRepository) GetUnpublished(ctx context.Context, limit int) ([]*domain.OutboxEvent, error) {
	query := `
		SELECT id, event_type, event_version, correlation_id,
			   payload, metadata, published, created_at, published_at
		FROM transfer_outbox 
		WHERE published = false
		ORDER BY created_at ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domain.OutboxEvent
	for rows.Next() {
		event := &domain.OutboxEvent{}
		err := rows.Scan(
			&event.ID, &event.EventType, &event.EventVersion, &event.CorrelationID,
			&event.Payload, &event.Metadata, &event.Published, &event.CreatedAt, &event.PublishedAt,
		)
		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	return events, rows.Err()
}

func (r *SQLOutboxRepository) MarkAsPublished(ctx context.Context, eventID string) error {
	query := `
		UPDATE transfer_outbox SET
			published = true, published_at = $1
		WHERE id = $2
	`

	_, err := r.db.ExecContext(ctx, query, time.Now().UTC(), eventID)
	return err
}

type MockLocationRepository struct{}

func NewMockLocationRepository() *MockLocationRepository {
	return &MockLocationRepository{}
}

func (r *MockLocationRepository) GetCapacity(ctx context.Context, location string) (current, max int, err error) {

	switch {
	case strings.Contains(location, "RACK-A"):
		return 8, 10, nil
	case strings.Contains(location, "RACK-B"):
		return 10, 10, nil
	case strings.Contains(location, "RACK-C"):
		return 5, 10, nil
	default:
		return 3, 10, nil
	}
}

func (r *MockLocationRepository) ValidateLocation(ctx context.Context, location string) error {

	if !strings.HasPrefix(location, "RACK-") {
		return fmt.Errorf("invalid location format: %s", location)
	}

	if strings.Contains(location, "MAINTENANCE") {
		return fmt.Errorf("location under maintenance: %s", location)
	}

	return nil
}

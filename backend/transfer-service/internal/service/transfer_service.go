package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"transfer-service/internal/config"
	"transfer-service/internal/domain"
	"transfer-service/internal/repository"

	"github.com/google/uuid"
)

type TransferService struct {
	transferRepo    repository.TransferRepository
	idempotencyRepo repository.IdempotencyRepository
	outboxRepo      repository.OutboxRepository
	locationRepo    repository.LocationRepository
	config          *config.Config
}

func NewTransferService(
	transferRepo repository.TransferRepository,
	idempotencyRepo repository.IdempotencyRepository,
	outboxRepo repository.OutboxRepository,
	locationRepo repository.LocationRepository,
	cfg *config.Config,
) *TransferService {
	return &TransferService{
		transferRepo:    transferRepo,
		idempotencyRepo: idempotencyRepo,
		outboxRepo:      outboxRepo,
		locationRepo:    locationRepo,
		config:          cfg,
	}
}

func (s *TransferService) CreateTransfer(ctx context.Context, req domain.CreateTransferRequest, requestedBy, idempotencyKey string) (*domain.Transfer, error) {
	if idempotencyKey != "" {
		if existingRecord, err := s.idempotencyRepo.GetByKey(ctx, idempotencyKey); err == nil {
			if existingRecord.RequestStatus == "COMPLETED" {
				transfer, err := s.transferRepo.GetByID(ctx, existingRecord.TransferID)
				if err != nil {
					return nil, fmt.Errorf("failed to get existing transfer: %w", err)
				}
				return transfer, nil
			}
			return nil, &domain.DuplicateError{
				ErrorCode:          "DUPLICATE_REQUEST",
				Message:            "Transfer already exists with this idempotency key",
				ExistingTransferID: existingRecord.TransferID,
			}
		}
	}

	if err := s.locationRepo.ValidateLocation(ctx, req.FromLocation); err != nil {
		return nil, &domain.ValidationError{
			ErrorCode: "VALIDATION_ERROR",
			Message:   fmt.Sprintf("Invalid from location: %s", err.Error()),
		}
	}

	if err := s.locationRepo.ValidateLocation(ctx, req.ToLocation); err != nil {
		return nil, &domain.ValidationError{
			ErrorCode: "VALIDATION_ERROR",
			Message:   fmt.Sprintf("Invalid to location: %s", err.Error()),
		}
	}

	fmt.Printf("Capacity validation enabled: %t\n", s.config.EnableCapacityValidation)
	if s.config.EnableCapacityValidation {
		current, max, err := s.locationRepo.GetCapacity(ctx, req.ToLocation)
		fmt.Printf("Location %s capacity: %d/%d\n", req.ToLocation, current, max)
		if err != nil {
			return nil, fmt.Errorf("failed to check location capacity: %w", err)
		}

		if current >= max {
			return nil, &domain.ValidationError{
				ErrorCode: "VALIDATION_ERROR",
				Message:   "Destination location is at full capacity",
				Details: map[string]interface{}{
					"location":          req.ToLocation,
					"current_occupancy": current,
					"max_capacity":      max,
				},
			}
		}
	}

	transfer := domain.NewTransfer(req, requestedBy)
	fmt.Printf("this is run")
	if err := s.transferRepo.Create(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to create transfer: %w", err)
	}

	if idempotencyKey != "" {
		responseBody, _ := json.Marshal(transfer)
		idempotencyRecord := &domain.IdempotencyRecord{
			Key:           idempotencyKey,
			TransferID:    transfer.ID,
			RequestStatus: "COMPLETED",
			ResponseBody:  string(responseBody),
			ExpiresAt:     time.Now().UTC().Add(24 * time.Hour),
			CreatedAt:     time.Now().UTC(),
		}

		if err := s.idempotencyRepo.Create(ctx, idempotencyRecord); err != nil {
			fmt.Printf("Failed to create idempotency record: %v\n", err)
		}
	}

	if err := s.publishTransferCreatedEvent(ctx, transfer, requestedBy); err != nil {
		fmt.Printf("Failed to publish transfer created event: %v\n", err)
	}

	return transfer, nil
}

func (s *TransferService) AcceptTransfer(ctx context.Context, transferID, approvedBy string) (*domain.Transfer, error) {
	transfer, err := s.transferRepo.GetByID(ctx, transferID)
	if err != nil {
		return nil, fmt.Errorf("transfer not found: %w", err)
	}

	if transfer.Status != domain.StatusRequested {
		return nil, &domain.ValidationError{
			ErrorCode: "VALIDATION_ERROR",
			Message:   fmt.Sprintf("Transfer cannot be accepted from status: %s", transfer.Status),
		}
	}

	transfer.Accept(approvedBy)

	if err := s.transferRepo.Update(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to update transfer: %w", err)
	}

	if err := s.publishTransferAcceptedEvent(ctx, transfer, approvedBy); err != nil {
		fmt.Printf("Failed to publish transfer accepted event: %v\n", err)
	}

	return transfer, nil
}

func (s *TransferService) CompleteTransfer(ctx context.Context, transferID, completedBy string, req domain.CompleteTransferRequest) (*domain.Transfer, error) {
	transfer, err := s.transferRepo.GetByID(ctx, transferID)
	if err != nil {
		return nil, fmt.Errorf("transfer not found: %w", err)
	}

	if transfer.Status != domain.StatusAccepted {
		return nil, &domain.ValidationError{
			ErrorCode: "VALIDATION_ERROR",
			Message:   fmt.Sprintf("Transfer cannot be completed from status: %s", transfer.Status),
		}
	}

	transfer.Complete(completedBy, req.CompletionTime)

	if err := s.transferRepo.Update(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to update transfer: %w", err)
	}

	if err := s.publishTransferCompletedEvent(ctx, transfer, completedBy); err != nil {
		fmt.Printf("Failed to publish transfer completed event: %v\n", err)
	}

	return transfer, nil
}

func (s *TransferService) GetTransfer(ctx context.Context, transferID string) (*domain.Transfer, error) {
	return s.transferRepo.GetByID(ctx, transferID)
}

// ListTransferIDs retrieves a list of transfer IDs with pagination
func (s *TransferService) ListTransferIDs(ctx context.Context, limit, offset int) ([]string, error) {
	// Set default limit if not provided or too large
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	return s.transferRepo.ListIDs(ctx, limit, offset)
}

func (s *TransferService) publishTransferCreatedEvent(ctx context.Context, transfer *domain.Transfer, requestedBy string) error {
	payload := map[string]interface{}{
		"transfer_id":   transfer.ID,
		"pallet_id":     transfer.PalletID,
		"from_location": transfer.FromLocation,
		"to_location":   transfer.ToLocation,
		"requested_by":  requestedBy,
	}

	metadata := map[string]interface{}{
		"correlation_id": transfer.ID,
		"type":           "transfer id",
		"user_id":        requestedBy,
	}

	return s.createOutboxEvent(ctx, "transfer.created", transfer.ID, payload, metadata)
}

func (s *TransferService) publishTransferAcceptedEvent(ctx context.Context, transfer *domain.Transfer, approvedBy string) error {
	payload := map[string]interface{}{
		"transfer_id":     transfer.ID,
		"approved_by":     approvedBy,
		"previous_status": "REQUESTED",
		"new_status":      "ACCEPTED",
	}

	metadata := map[string]interface{}{
		"correlation_id": transfer.ID,
		"type":           "transfer id",
		"user_id":        approvedBy,
	}

	return s.createOutboxEvent(ctx, "transfer.accepted", transfer.ID, payload, metadata)
}

func (s *TransferService) publishTransferCompletedEvent(ctx context.Context, transfer *domain.Transfer, completedBy string) error {
	var durationMinutes *int
	if transfer.ApprovedAt != nil && transfer.CompletedAt != nil {
		duration := int(transfer.CompletedAt.Sub(*transfer.ApprovedAt).Minutes())
		durationMinutes = &duration
	}

	payload := map[string]interface{}{
		"transfer_id":   transfer.ID,
		"pallet_id":     transfer.PalletID,
		"from_location": transfer.FromLocation,
		"to_location":   transfer.ToLocation,
		"completed_by":  completedBy,
	}

	if durationMinutes != nil {
		payload["duration_minutes"] = *durationMinutes
	}

	metadata := map[string]interface{}{
		"correlation_id": transfer.ID,
		"type":           "transfer id",
		"user_id":        completedBy,
	}

	return s.createOutboxEvent(ctx, "transfer.completed", transfer.ID, payload, metadata)
}

func (s *TransferService) createOutboxEvent(ctx context.Context, eventType, correlationID string, payload, metadata map[string]interface{}) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	event := &domain.OutboxEvent{
		ID:            fmt.Sprintf("evt_%d_%s", time.Now().Unix(), uuid.New().String()[:8]),
		EventType:     eventType,
		EventVersion:  "1.0",
		CorrelationID: correlationID,
		Payload:       string(payloadJSON),
		Metadata:      string(metadataJSON),
		Published:     false,
		CreatedAt:     time.Now().UTC(),
	}

	return s.outboxRepo.Create(ctx, event)
}

func (s *TransferService) FlushOutbox(ctx context.Context) (int, error) {
	events, err := s.outboxRepo.GetUnpublished(ctx, 100)
	if err != nil {
		return 0, fmt.Errorf("failed to get unpublished events: %w", err)
	}

	published := 0
	for _, event := range events {
		fmt.Printf("Publishing event: %s - %s\n", event.EventType, event.Payload)

		if err := s.outboxRepo.MarkAsPublished(ctx, event.ID); err != nil {
			fmt.Printf("Failed to mark event as published: %v\n", err)
			continue
		}
		published++
	}

	return published, nil
}

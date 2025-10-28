package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type TransferStatus string

const (
	StatusRequested TransferStatus = "REQUESTED"
	StatusAccepted  TransferStatus = "ACCEPTED"
	StatusCompleted TransferStatus = "COMPLETED"
	StatusRejected  TransferStatus = "REJECTED"
)

type Transfer struct {
	ID           string          `json:"transfer_id" db:"id"`
	PalletID     string          `json:"pallet_id" db:"pallet_id"`
	FromLocation string          `json:"from_location" db:"from_location"`
	ToLocation   string          `json:"to_location" db:"to_location"`
	Status       TransferStatus  `json:"status" db:"status"`
	RequestedBy  string          `json:"requested_by" db:"requested_by"`
	ApprovedBy   *string         `json:"approved_by,omitempty" db:"approved_by"`
	CompletedBy  *string         `json:"completed_by,omitempty" db:"completed_by"`
	RequestedAt  time.Time       `json:"requested_at" db:"requested_at"`
	ApprovedAt   *time.Time      `json:"approved_at,omitempty" db:"approved_at"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
	Timeline     []TimelineEntry `json:"timeline,omitempty"`
}

type TimelineEntry struct {
	Status    TransferStatus `json:"status"`
	Timestamp time.Time      `json:"timestamp"`
	Actor     string         `json:"actor"`
}

type IdempotencyRecord struct {
	Key           string    `json:"idempotency_key" db:"idempotency_key"`
	TransferID    string    `json:"transfer_id" db:"transfer_id"`
	RequestStatus string    `json:"request_status" db:"request_status"`
	ResponseBody  string    `json:"response_body" db:"response_body"`
	ExpiresAt     time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type OutboxEvent struct {
	ID            string     `json:"id" db:"id"`
	EventType     string     `json:"event_type" db:"event_type"`
	EventVersion  string     `json:"event_version" db:"event_version"`
	CorrelationID string     `json:"correlation_id" db:"correlation_id"`
	Payload       string     `json:"payload" db:"payload"`
	Metadata      string     `json:"metadata" db:"metadata"`
	Published     bool       `json:"published" db:"published"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	PublishedAt   *time.Time `json:"published_at,omitempty" db:"published_at"`
}

type CreateTransferRequest struct {
	PalletID     string `json:"pallet_id" validate:"required"`
	FromLocation string `json:"from_location" validate:"required"`
	ToLocation   string `json:"to_location" validate:"required"`
}

type CompleteTransferRequest struct {
	CompletionTime *time.Time `json:"completion_time,omitempty"`
}

type ValidationError struct {
	ErrorCode string                 `json:"error"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

func (e *ValidationError) Error() string {
	return e.Message
}

type DuplicateError struct {
	ErrorCode          string `json:"error"`
	Message            string `json:"message"`
	ExistingTransferID string `json:"existing_transfer_id"`
}

func (e *DuplicateError) Error() string {
	return e.Message
}

func NewTransfer(req CreateTransferRequest, requestedBy string) *Transfer {
	now := time.Now().UTC()
	return &Transfer{
		ID:           generateTransferID(),
		PalletID:     req.PalletID,
		FromLocation: req.FromLocation,
		ToLocation:   req.ToLocation,
		Status:       StatusRequested,
		RequestedBy:  requestedBy,
		RequestedAt:  now,
		Timeline: []TimelineEntry{
			{
				Status:    StatusRequested,
				Timestamp: now,
				Actor:     requestedBy,
			},
		},
	}
}

func (t *Transfer) Accept(approvedBy string) {
	now := time.Now().UTC()
	t.Status = StatusAccepted
	t.ApprovedBy = &approvedBy
	t.ApprovedAt = &now

	t.Timeline = append(t.Timeline, TimelineEntry{
		Status:    StatusAccepted,
		Timestamp: now,
		Actor:     approvedBy,
	})
}

func (t *Transfer) Complete(completedBy string, completionTime *time.Time) {
	var completeTime time.Time
	if completionTime != nil {
		completeTime = *completionTime
	} else {
		completeTime = time.Now().UTC()
	}

	t.Status = StatusCompleted
	t.CompletedBy = &completedBy
	t.CompletedAt = &completeTime

	t.Timeline = append(t.Timeline, TimelineEntry{
		Status:    StatusCompleted,
		Timestamp: completeTime,
		Actor:     completedBy,
	})
}

func generateTransferID() string {
	id := uuid.New()
	year := time.Now().Year()
	return fmt.Sprintf("TRF-%d-%s", year, id.String()[:6])
}

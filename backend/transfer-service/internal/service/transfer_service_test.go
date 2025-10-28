package service

import (
	"context"
	"testing"
	"transfer-service/internal/config"
	"transfer-service/internal/domain"
	"transfer-service/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockTransferRepository struct {
	mock.Mock
}

func (m *MockTransferRepository) Create(ctx context.Context, transfer *domain.Transfer) error {
	args := m.Called(ctx, transfer)
	return args.Error(0)
}

func (m *MockTransferRepository) GetByID(ctx context.Context, id string) (*domain.Transfer, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.Transfer), args.Error(1)
}

func (m *MockTransferRepository) Update(ctx context.Context, transfer *domain.Transfer) error {
	args := m.Called(ctx, transfer)
	return args.Error(0)
}

func (m *MockTransferRepository) List(ctx context.Context, limit, offset int) ([]*domain.Transfer, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*domain.Transfer), args.Error(1)
}

func (m *MockTransferRepository) ListIDs(ctx context.Context, limit, offset int) ([]string, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]string), args.Error(1)
}

type MockIdempotencyRepository struct {
	mock.Mock
}

func (m *MockIdempotencyRepository) Create(ctx context.Context, record *domain.IdempotencyRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

func (m *MockIdempotencyRepository) GetByKey(ctx context.Context, key string) (*domain.IdempotencyRecord, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.IdempotencyRecord), args.Error(1)
}

func (m *MockIdempotencyRepository) Update(ctx context.Context, record *domain.IdempotencyRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

func (m *MockIdempotencyRepository) DeleteExpired(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

type MockOutboxRepository struct {
	mock.Mock
}

func (m *MockOutboxRepository) Create(ctx context.Context, event *domain.OutboxEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockOutboxRepository) GetUnpublished(ctx context.Context, limit int) ([]*domain.OutboxEvent, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]*domain.OutboxEvent), args.Error(1)
}

func (m *MockOutboxRepository) MarkAsPublished(ctx context.Context, eventID string) error {
	args := m.Called(ctx, eventID)
	return args.Error(0)
}

func TestCreateTransfer_Success(t *testing.T) {
	transferRepo := new(MockTransferRepository)
	idempotencyRepo := new(MockIdempotencyRepository)
	outboxRepo := new(MockOutboxRepository)
	locationRepo := repository.NewMockLocationRepository()

	cfg := &config.Config{
		EnableCapacityValidation: true,
	}

	idempotencyRepo.On("GetByKey", mock.Anything, "test-key").Return(nil, assert.AnError)
	transferRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Transfer")).Return(nil)
	idempotencyRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.IdempotencyRecord")).Return(nil)
	outboxRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.OutboxEvent")).Return(nil)

	service := NewTransferService(transferRepo, idempotencyRepo, outboxRepo, locationRepo, cfg)

	req := domain.CreateTransferRequest{
		PalletID:     "PLT-12345",
		FromLocation: "RACK-A-01-01",
		ToLocation:   "RACK-C-01-01",
	}

	transfer, err := service.CreateTransfer(context.Background(), req, "user@example.com", "test-key")

	assert.NoError(t, err)
	assert.NotNil(t, transfer)
	assert.Equal(t, "PLT-12345", transfer.PalletID)
	assert.Equal(t, "RACK-A-01-01", transfer.FromLocation)
	assert.Equal(t, "RACK-C-01-01", transfer.ToLocation)
	assert.Equal(t, domain.StatusRequested, transfer.Status)
	assert.Equal(t, "user@example.com", transfer.RequestedBy)

	transferRepo.AssertExpectations(t)
	idempotencyRepo.AssertExpectations(t)
	outboxRepo.AssertExpectations(t)
}

func TestCreateTransfer_CapacityFull(t *testing.T) {
	transferRepo := new(MockTransferRepository)
	idempotencyRepo := new(MockIdempotencyRepository)
	outboxRepo := new(MockOutboxRepository)
	locationRepo := repository.NewMockLocationRepository()

	cfg := &config.Config{
		EnableCapacityValidation: true,
	}

	idempotencyRepo.On("GetByKey", mock.Anything, "test-key").Return(nil, assert.AnError)

	service := NewTransferService(transferRepo, idempotencyRepo, outboxRepo, locationRepo, cfg)

	req := domain.CreateTransferRequest{
		PalletID:     "PLT-12345",
		FromLocation: "RACK-A-01-01",
		ToLocation:   "RACK-B-01-01",
	}

	transfer, err := service.CreateTransfer(context.Background(), req, "user@example.com", "test-key")

	assert.Error(t, err)
	assert.Nil(t, transfer)

	var validationErr *domain.ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Equal(t, "VALIDATION_ERROR", validationErr.ErrorCode)
}

func TestCreateTransfer_CapacityValidationDisabled(t *testing.T) {
	transferRepo := new(MockTransferRepository)
	idempotencyRepo := new(MockIdempotencyRepository)
	outboxRepo := new(MockOutboxRepository)
	locationRepo := repository.NewMockLocationRepository()

	cfg := &config.Config{
		EnableCapacityValidation: false,
	}

	idempotencyRepo.On("GetByKey", mock.Anything, "test-key").Return(nil, assert.AnError)
	transferRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Transfer")).Return(nil)
	idempotencyRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.IdempotencyRecord")).Return(nil)
	outboxRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.OutboxEvent")).Return(nil)

	service := NewTransferService(transferRepo, idempotencyRepo, outboxRepo, locationRepo, cfg)

	req := domain.CreateTransferRequest{
		PalletID:     "PLT-12345",
		FromLocation: "RACK-A-01-01",
		ToLocation:   "RACK-B-01-01",
	}

	transfer, err := service.CreateTransfer(context.Background(), req, "user@example.com", "test-key")

	assert.NoError(t, err)
	assert.NotNil(t, transfer)
	assert.Equal(t, "PLT-12345", transfer.PalletID)
	assert.Equal(t, "RACK-B-01-01", transfer.ToLocation)

	transferRepo.AssertExpectations(t)
	idempotencyRepo.AssertExpectations(t)
	outboxRepo.AssertExpectations(t)
}

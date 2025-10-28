package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"transfer-service/internal/domain"
	"transfer-service/internal/service"

	"github.com/gin-gonic/gin"
)

type TransferHandler struct {
	transferService *service.TransferService
}

func NewTransferHandler(transferService *service.TransferService) *TransferHandler {
	return &TransferHandler{
		transferService: transferService,
	}
}

// CreateTransfer handles POST /transfers
// @Summary Create a new transfer
// @Description Create a new pallet transfer request with idempotency support
// @Tags transfers
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key for preventing duplicate requests"
// @Param Authorization header string true "Bearer token"
// @Param request body domain.CreateTransferRequest true "Transfer request"
// @Success 201 {object} domain.Transfer
// @Failure 409 {object} domain.DuplicateError
// @Failure 422 {object} domain.ValidationError
// @Router /transfers [post]
func (h *TransferHandler) CreateTransfer(c *gin.Context) {
	var req domain.CreateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	if req.PalletID == "" || req.FromLocation == "" || req.ToLocation == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "VALIDATION_ERROR",
			"message": "Missing required fields: pallet_id, from_location, to_location",
		})
		return
	}

	requestedBy := h.getUserFromContext(c)
	idempotencyKey := c.GetHeader("Idempotency-Key")

	log.Printf("Creating transfer request - User: %s, PalletID: %s, From: %s, To: %s, IdempotencyKey: %s",
		requestedBy, req.PalletID, req.FromLocation, req.ToLocation, idempotencyKey)

	transfer, err := h.transferService.CreateTransfer(c.Request.Context(), req, requestedBy, idempotencyKey)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, transfer)
}

// AcceptTransfer handles POST /transfers/{id}/accept
// @Summary Accept a transfer request
// @Description Accept a pending transfer request (supervisor role required)
// @Tags transfers
// @Accept json
// @Produce json
// @Param id path string true "Transfer ID"
// @Param Authorization header string true "Bearer token with supervisor role"
// @Success 200 {object} domain.Transfer
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden - supervisor role required"
// @Failure 404 {object} ErrorResponse
// @Failure 422 {object} domain.ValidationError
// @Router /transfers/{id}/accept [post]
func (h *TransferHandler) AcceptTransfer(c *gin.Context) {
	transferID := c.Param("id")
	if transferID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "INVALID_REQUEST",
			"message": "Transfer ID is required",
		})
		return
	}

	approvedBy := h.getUserFromContext(c)

	log.Printf("Accepting transfer - ID: %s, ApprovedBy: %s", transferID, approvedBy)

	transfer, err := h.transferService.AcceptTransfer(c.Request.Context(), transferID, approvedBy)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

// CompleteTransfer handles POST /transfers/{id}/complete
// @Summary Complete a transfer
// @Description Complete an accepted transfer
// @Tags transfers
// @Accept json
// @Produce json
// @Param id path string true "Transfer ID"
// @Param Authorization header string true "Bearer token"
// @Param request body domain.CompleteTransferRequest false "Completion details"
// @Success 200 {object} domain.Transfer
// @Failure 404 {object} ErrorResponse
// @Failure 422 {object} domain.ValidationError
// @Router /transfers/{id}/complete [post]
func (h *TransferHandler) CompleteTransfer(c *gin.Context) {
	transferID := c.Param("id")
	if transferID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "INVALID_REQUEST",
			"message": "Transfer ID is required",
		})
		return
	}

	var req domain.CompleteTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = domain.CompleteTransferRequest{}
	}

	completedBy := h.getUserFromContext(c)

	log.Printf("Completing transfer - ID: %s, CompletedBy: %s", transferID, completedBy)

	transfer, err := h.transferService.CompleteTransfer(c.Request.Context(), transferID, completedBy, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

// GetTransfer handles GET /transfers/{id}
// @Summary Get transfer details
// @Description Get detailed information about a specific transfer
// @Tags transfers
// @Produce json
// @Param id path string true "Transfer ID"
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} domain.Transfer
// @Failure 404 {object} ErrorResponse
// @Router /transfers/{id} [get]
func (h *TransferHandler) GetTransfer(c *gin.Context) {
	transferID := c.Param("id")
	if transferID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "INVALID_REQUEST",
			"message": "Transfer ID is required",
		})
		return
	}

	transfer, err := h.transferService.GetTransfer(c.Request.Context(), transferID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "NOT_FOUND",
				"message": "Transfer not found",
			})
			return
		}
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, transfer)
}

// ListTransferIDs handles GET /transfers
// @Summary List all transfer IDs
// @Description Get a paginated list of all transfer IDs, ordered by creation date (newest first)
// @Tags transfers
// @Produce json
// @Param limit query int false "Maximum number of results (default: 50, max: 100)"
// @Param offset query int false "Number of results to skip (default: 0)"
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} map[string]interface{} "List of transfer IDs with pagination info"
// @Failure 400 {object} ErrorResponse
// @Router /transfers [get]
func (h *TransferHandler) ListTransferIDs(c *gin.Context) {
	// Parse query parameters
	limit := 50 // default
	offset := 0 // default

	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil {
			limit = parsedLimit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil {
			offset = parsedOffset
		}
	}

	transferIDs, err := h.transferService.ListTransferIDs(c.Request.Context(), limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := map[string]interface{}{
		"transfer_ids": transferIDs,
		"pagination": map[string]interface{}{
			"limit":  limit,
			"offset": offset,
			"count":  len(transferIDs),
		},
	}

	c.JSON(http.StatusOK, response)
}

// FlushOutbox handles POST /dev/flush-outbox (development endpoint)
// @Summary Flush outbox events
// @Description Development endpoint to flush unpublished outbox events
// @Tags development
// @Produce json
// @Success 200 {object} SuccessResponse
// @Router /dev/flush-outbox [post]
func (h *TransferHandler) FlushOutbox(c *gin.Context) {
	count, err := h.transferService.FlushOutbox(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "FLUSH_ERROR",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Outbox flushed successfully",
		"events_published": count,
	})
}

// HealthCheck handles GET /health
// @Summary Health check
// @Description Check service health
// @Tags health
// @Produce json
// @Success 200 {object} SuccessResponse
// @Router /health [get]
func (h *TransferHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "transfer-service",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *TransferHandler) getUserFromContext(c *gin.Context) string {
	if user, exists := c.Get("user"); exists {
		return user.(string)
	}

	return "user@example.com"
}

func (h *TransferHandler) getRoleFromContext(c *gin.Context) string {
	if role, exists := c.Get("role"); exists {
		return role.(string)
	}

	return "operator"
}

func (h *TransferHandler) handleError(c *gin.Context, err error) {
	var validationErr *domain.ValidationError
	var duplicateErr *domain.DuplicateError

	switch {
	case errors.As(err, &validationErr):
		c.JSON(http.StatusUnprocessableEntity, validationErr)
	case errors.As(err, &duplicateErr):
		c.JSON(http.StatusConflict, duplicateErr)
	case strings.Contains(err.Error(), "not found"):
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "NOT_FOUND",
			"message": "Resource not found",
		})
	default:
		log.Printf("Internal server error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "INTERNAL_ERROR",
			"message": "An internal error occurred",
		})
	}
}

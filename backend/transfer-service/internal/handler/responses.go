package handler

type ErrorResponse struct {
	Error   string `json:"error" example:"VALIDATION_ERROR"`
	Message string `json:"message" example:"Invalid request data"`
}

type SuccessResponse struct {
	Message string      `json:"message" example:"Operation completed successfully"`
	Data    interface{} `json:"data,omitempty"`
}

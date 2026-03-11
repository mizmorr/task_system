package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/ogen-go/ogen/ogenerrors"
)

type ErrorHandler struct{}

func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{}
}

// HandleError implements ogen error handler interface
func (h *ErrorHandler) HandleError(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	// Handle ogen security errors
	var securityErr *ogenerrors.SecurityError
	if errors.As(err, &securityErr) {
		h.writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	// Try to unwrap domain error
	var domainErr *domainerrors.DomainError
	if errors.As(err, &domainErr) {
		h.handleDomainError(ctx, w, domainErr)
		return
	}

	// Default to 500 for unknown errors
	h.writeError(w, http.StatusInternalServerError, "internal server error")
}

func (h *ErrorHandler) handleDomainError(ctx context.Context, w http.ResponseWriter, err *domainerrors.DomainError) {
	code := err.Code()
	message := err.Error()

	switch code {
	case domainerrors.CodeInvalidArgument:
		h.writeError(w, http.StatusBadRequest, message)
	case domainerrors.CodeNotFound:
		h.writeError(w, http.StatusNotFound, message)
	case domainerrors.CodeAlreadyExists:
		h.writeError(w, http.StatusConflict, message)
	case domainerrors.CodeForbidden:
		h.writeError(w, http.StatusForbidden, message)
	case domainerrors.CodeUnauthorized, domainerrors.CodeUnauthenticated:
		h.writeError(w, http.StatusUnauthorized, message)
	case domainerrors.CodeConflict:
		h.writeError(w, http.StatusConflict, message)
	case domainerrors.CodeInternal:
		h.writeError(w, http.StatusInternalServerError, message)
	default:
		h.writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *ErrorHandler) writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	// Write error response in simple JSON format
	response := map[string]string{
		"error_message": message,
	}

	json.NewEncoder(w).Encode(response)
}

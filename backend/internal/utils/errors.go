package utils

import (
	"errors"
	"net/http"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrNotFound         = errors.New("not found")
	ErrBadRequest       = errors.New("bad request")
	ErrInternalServer   = errors.New("internal server error")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidBid       = errors.New("invalid bid amount")
	ErrAuctionClosed    = errors.New("auction is closed")
	ErrAuctionNotLive   = errors.New("auction is not live")
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

func NewAPIError(code int, message string, err error) *APIError {
	apiErr := &APIError{
		Code:    code,
		Message: message,
	}
	if err != nil {
		apiErr.Error = err.Error()
	}
	return apiErr
}

func ErrorResponse(code int, message string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
	}
}

func BadRequestResponse(message string) *APIError {
	return ErrorResponse(http.StatusBadRequest, message)
}

func UnauthorizedResponse(message string) *APIError {
	return ErrorResponse(http.StatusUnauthorized, message)
}

func NotFoundResponse(message string) *APIError {
	return ErrorResponse(http.StatusNotFound, message)
}

func InternalServerResponse(message string) *APIError {
	return ErrorResponse(http.StatusInternalServerError, message)
}


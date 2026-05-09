package main

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type InternalCode string

const (
	ErrCodeDuplicateUsername      InternalCode = "duplicate_username"
	ErrCodeDuplicatePhoneNumber   InternalCode = "duplicate_phone_number"
	ErrCodeResourceNotFound       InternalCode = "resource_not_found"
	ErrCodeRecordNotFound         InternalCode = "record_not_found"
	ErrCodeEditConflict           InternalCode = "edit_conflict"
	ErrCodeInvalidAuthToken       InternalCode = "invalid_auth_token"
	ErrCodeInvalidCredentials     InternalCode = "invalid_credentials"
	ErrCodeForbidden              InternalCode = "forbidden"
	ErrCodeRateLimitExceeded      InternalCode = "rate_limit_exceeded"
	ErrCodeInternalServer         InternalCode = "internal_server_error"
	ErrCodeBadRequest             InternalCode = "bad_request"
	ErrCodeFailedValidation       InternalCode = "failed_validation"
	ErrCodeMethodNotAllowed       InternalCode = "method_not_allowed"
	ErrCodeUnknown                InternalCode = "unknown_error"
	ErrCodeAuthenticationRequired InternalCode = "authentication_required"
	ErrCodeVerifiedUserRequired   InternalCode = "verified_user_required"
	ErrCodeHasNoPermission        InternalCode = "has_no_permission"
	ErrCodeInvalidOTPCode         InternalCode = "invalid_otp_code"
	ErrCodeDuplicateGameSlug      InternalCode = "duplicate_game_slug"
	ErrCodeDuplicateRole          InternalCode = "duplicate_role"
)

// AppError is a structured error type that carries an HTTP status, internal code, and message.
type AppError struct {
	HTTPStatus   int
	InternalCode InternalCode
	Message      string
	Details      any
}

func (e *AppError) Error() string {
	return e.Message
}

func newAppError(httpStatus int, code InternalCode, message string) *AppError {
	return &AppError{HTTPStatus: httpStatus, InternalCode: code, Message: message}
}

func newAppErrorWithDetails(httpStatus int, code InternalCode, message string, details any) *AppError {
	return &AppError{HTTPStatus: httpStatus, InternalCode: code, Message: message, Details: details}
}

func (app *application) HTTPErrorHandler(ctx *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(ctx.Response()); r != nil && r.Committed {
		return
	}

	var response struct {
		Code         string       `json:"code"`
		InternalCode InternalCode `json:"internal_code,omitempty"`
		Message      string       `json:"message"`
		Details      any          `json:"details,omitempty"`
	}

	// Handle our structured AppError first.
	if appErr, ok := err.(*AppError); ok {
		response.Code = http.StatusText(appErr.HTTPStatus)
		response.InternalCode = appErr.InternalCode
		response.Message = appErr.Message
		response.Details = appErr.Details
		if writeErr := ctx.JSON(appErr.HTTPStatus, envelope{"error": response}); writeErr != nil {
			app.logger.Error("error sending json response", "error", writeErr)
			ctx.Response().WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// Handle Echo's built-in errors (e.g. 404, 405 from router).
	if he, ok := err.(*echo.HTTPError); ok {
		response.Code = http.StatusText(he.Code)
		switch he.Code {
		case http.StatusNotFound:
			response.Message = "the requested resource could not be found"
			response.InternalCode = ErrCodeResourceNotFound
		case http.StatusMethodNotAllowed:
			response.Message = fmt.Sprintf("the %s method is not supported for this resource", ctx.Request().Method)
			response.InternalCode = ErrCodeMethodNotAllowed
		default:
			response.InternalCode = ErrCodeUnknown
			response.Message = he.Message
		}
		if writeErr := ctx.JSON(he.Code, envelope{"error": response}); writeErr != nil {
			app.logger.Error("error sending json response", "error", writeErr)
			ctx.Response().WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// Panic recovered — log stack trace as structured frames.
	if panicErr, ok := err.(*middleware.PanicStackError); ok {
		app.logError(0, "panic recovered",
			slog.Any("error", panicErr.Err),
			slog.String("panic_origin", panicOrigin(panicErr.Stack)),
			slog.Any("stack_trace", app.formatStack(panicErr.Stack)),
		)

		response.Code = http.StatusText(http.StatusInternalServerError)
		response.InternalCode = ErrCodeInternalServer
		response.Message = "the server encountered a problem and could not process your request"
		if writeErr := ctx.JSON(http.StatusInternalServerError, envelope{"error": response}); writeErr != nil {
			app.logger.Error("error sending json response", "error", writeErr)
			ctx.Response().WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// Uncaught error.
	app.logger.Error("unhandled error occurred", "error", err)
	response.Code = http.StatusText(http.StatusInternalServerError)
	response.InternalCode = ErrCodeUnknown
	response.Message = "the server encountered a problem and could not process your request"
	if writeErr := ctx.JSON(http.StatusInternalServerError, envelope{"error": response}); writeErr != nil {
		app.logger.Error("error sending json response", "error", writeErr)
		ctx.Response().WriteHeader(http.StatusInternalServerError)
	}
}

func (app *application) ErrInternalServer(err error, message string, req *http.Request) error {
	path := ""
	method := ""
	if req != nil {
		if req.URL != nil {
			path = req.URL.String()
		}
		method = req.Method
	}

	app.logError(2, message,
		slog.String("path", path),
		slog.String("method", method),
		slog.Any("error", err),
		slog.Any("stack_trace", app.captureStack()),
	)
	return newAppError(http.StatusInternalServerError, ErrCodeInternalServer,
		"the server encountered a problem and could not process your request")
}

func (app *application) ErrNotFoundResource(customMsg ...string) error {
	message := "the requested resource could not be found"
	if len(customMsg) > 0 && customMsg[0] != "" {
		message = customMsg[0]
	}
	return newAppError(http.StatusNotFound, ErrCodeResourceNotFound, message)
}

func (app *application) ErrNotFoundRecord() error {
	return newAppError(http.StatusNotFound, ErrCodeRecordNotFound, "the requested record could not be found")
}

func (app *application) ErrMethodNotAllowed(method string) error {
	return newAppError(http.StatusMethodNotAllowed, ErrCodeMethodNotAllowed,
		fmt.Sprintf("the %s method is not supported for this resource", method))
}

func (app *application) ErrBadRequest(message string) error {
	return newAppError(http.StatusBadRequest, ErrCodeBadRequest, message)
}

func (app *application) ErrFailedValidation(errmap any) error {
	return newAppErrorWithDetails(http.StatusUnprocessableEntity, ErrCodeFailedValidation,
		"unable to process request because some malformed input", errmap)
}

func (app *application) ErrDuplicateUsername() error {
	return newAppError(http.StatusUnprocessableEntity, ErrCodeDuplicateUsername, "username already in use")
}

func (app *application) ErrDuplicatePhoneNumber() error {
	return newAppError(http.StatusUnprocessableEntity, ErrCodeDuplicatePhoneNumber, "phone number already in use")
}

func (app *application) ErrEditConflict() error {
	return newAppError(http.StatusConflict, ErrCodeEditConflict,
		"unable to update the record due to an edit conflict, please try again")
}

func (app *application) ErrRateLimitExceeded() error {
	return newAppError(http.StatusTooManyRequests, ErrCodeRateLimitExceeded, "rate limit exceeded")
}

func (app *application) ErrInvalidAuthenticationToken() error {
	return newAppError(http.StatusUnauthorized, ErrCodeInvalidAuthToken,
		"invalid or missing authentication token")
}

func (app *application) ErrAuthenticationRequired() error {
	return newAppError(http.StatusUnauthorized, ErrCodeAuthenticationRequired,
		"authentication is required to access this resource")
}

func (app *application) ErrVerifiedUserRequired() error {
	return newAppError(http.StatusUnauthorized, ErrCodeVerifiedUserRequired,
		"you need to verify your account to access this resource")
}

func (app *application) ErrInvalidCredentials() error {
	return newAppError(http.StatusUnauthorized, ErrCodeInvalidCredentials,
		"invalid authentication credentials")
}

func (app *application) ErrUnauthorized(message ...string) error {
	msg := "you are not authorized to access this resource"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return newAppError(http.StatusUnauthorized, ErrCodeInvalidCredentials, msg)
}

func (app *application) ErrForbidden(message ...string) error {
	msg := "you do not have access this resource"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return newAppError(http.StatusForbidden, ErrCodeForbidden, msg)
}

func (app *application) ErrHasNoPermission() error {
	return newAppError(http.StatusForbidden, ErrCodeHasNoPermission, "you do not have the required permission to access this resource")
}

func (app *application) ErrInvalidOTPCode() error {
	return newAppError(http.StatusUnauthorized, ErrCodeInvalidOTPCode, "the provided OTP code is invalid or has expired")
}

func (app *application) ErrDuplicateGameSlug() error {
	return newAppError(http.StatusConflict, ErrCodeDuplicateGameSlug, "a game with this name already exists")
}

func (app *application) ErrDuplicateRole() error {
	return newAppError(http.StatusConflict, ErrCodeDuplicateRole, "a role with this name already exists")
}

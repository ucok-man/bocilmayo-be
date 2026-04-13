package main

import "time"

// swaggerErrorDetail is the error detail inside the error envelope.
type swaggerErrorDetail struct {
	Code         string `json:"code" example:"Unauthorized"`
	InternalCode string `json:"internal_code,omitempty" example:"invalid_auth_token"`
	Message      string `json:"message" example:"invalid or missing authentication token"`
	Details      any    `json:"details,omitempty"`
}

// swaggerErrorEnvelope is the standard error response body for all errors.
type swaggerErrorEnvelope struct {
	Error swaggerErrorDetail `json:"error"`
}

// swaggerSystemInfo holds environment and version information.
type swaggerSystemInfo struct {
	Environment string `json:"environment" example:"development"`
	Version     string `json:"version" example:"1.0.0"`
}

// swaggerHealthcheckResponse is the response body for GET /healthcheck.
type swaggerHealthcheckResponse struct {
	Status     string            `json:"status" example:"available"`
	SystemInfo swaggerSystemInfo `json:"system_info"`
}

// swaggerUserResponse is the response body for POST /signup.
type swaggerUserResponse struct {
	User swaggerUser `json:"user"`
}

// swaggerUser represents a user in API responses.
type swaggerUser struct {
	ID          int64     `json:"id" example:"1"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsActive    bool      `json:"is_active" example:"true"`
	Version     int       `json:"version" example:"1"`
	Username    string    `json:"username" example:"john_doe"`
	Image       string    `json:"image" example:""`
	PhoneNumber string    `json:"phone_number" example:"81234567890"`
	CountryCode string    `json:"country_code" example:"62"`
	Verified    bool      `json:"verified" example:"false"`
}

// swaggerAuthToken represents an authentication token in API responses.
type swaggerAuthToken struct {
	ID        int64     `json:"id" example:"1"`
	UserID    int64     `json:"user_id" example:"42"`
	Value     string    `json:"value" example:"a3f1b2c4..."`
	Scope     string    `json:"scope" example:"authentication"`
	Expiry    time.Time `json:"expiry"`
	CreatedAt time.Time `json:"created_at"`
}

// swaggerSignInResponse is the response body for sign-in endpoints.
type swaggerSignInResponse struct {
	UserID              int64            `json:"user_id" example:"42"`
	AuthenticationToken swaggerAuthToken `json:"authentication_token"`
}

// swaggerMessageResponse is a generic response body containing a message.
type swaggerMessageResponse struct {
	Message string `json:"message" example:"OTP verified successfully"`
}

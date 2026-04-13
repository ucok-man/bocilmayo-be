package fonnte

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

var (
	ErrInvalidOTPScope = fmt.Errorf("invalid OTP scope")
)

type FonnteClient struct {
	Tokens  []string
	BaseURL string
}

func New(tokens []string) *FonnteClient {
	return &FonnteClient{
		Tokens:  tokens,
		BaseURL: "https://api.fonnte.com",
	}
}

type ValidateResponse struct {
	Issues        []string `json:"issues"`
	Registered    []string `json:"registered"`
	NotRegistered []string `json:"not_registered"`
	Status        bool     `json:"status"`
	Reason        string   `json:"reason,omitempty"`
}

// ValidatePhoneNumber checks if a phone number is registered on WhatsApp.
// countryCode replaces the leading zero; defaults to "62" if empty.
// Returns true if the number is registered.
func (f *FonnteClient) ValidatePhoneNumber(target string, countryCode string) (bool, error) {
	if target == "" {
		return false, fmt.Errorf("target must not be empty")
	}
	if countryCode == "" {
		countryCode = "62"
	}

	token, err := f.PickFirstToken()
	if err != nil {
		return false, fmt.Errorf("failed to get API token: %w", err)
	}

	var result ValidateResponse
	attempt := 0
	err = utility.Retry(context.Background(), 3, 10*time.Second, func() error {
		attempt++

		formData := url.Values{}
		formData.Set("target", target)
		formData.Set("countryCode", countryCode)

		req, err := http.NewRequest(http.MethodPost, f.BaseURL+"/validate", strings.NewReader(formData.Encode()))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", token)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("failed to send request: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}

		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		return nil
	})

	if err != nil {
		return false, err
	}

	if !result.Status {
		return false, fmt.Errorf("fonnte error: %s", result.Reason)
	}

	return len(result.Registered) > 0, nil
}

func (f *FonnteClient) PickFirstToken() (string, error) {
	if len(f.Tokens) == 0 {
		return "", fmt.Errorf("no tokens available")
	}
	return f.Tokens[0], nil
}

type SendTextMessageResponse struct {
	Detail    string   `json:"detail"`
	ID        []int64  `json:"id"`
	Process   string   `json:"process"`
	RequestID int64    `json:"requestid"`
	Status    bool     `json:"status"`
	Target    []string `json:"target"`
	Reason    string   `json:"reason,omitempty"`
}

// SendTextMessage sends a text message to a single target via WhatsApp.
// target: phone number (e.g. "08123456789").
// message: text to send (max 60,000 characters).
// countryCode: replaces leading zero; defaults to "62" if empty.
func (f *FonnteClient) SendTextMessage(target, message, countryCode string) (*SendTextMessageResponse, error) {
	if target == "" {
		return nil, fmt.Errorf("target must not be empty")
	}
	if message == "" {
		return nil, fmt.Errorf("message must not be empty")
	}
	if countryCode == "" {
		countryCode = "62"
	}

	token, err := f.PickFirstToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get API token: %w", err)
	}

	var result SendTextMessageResponse
	attempt := 0
	err = utility.Retry(context.Background(), 3, 1*time.Second, func() error {
		attempt++

		formData := url.Values{}
		formData.Set("target", target)
		formData.Set("message", message)
		formData.Set("countryCode", countryCode)

		req, err := http.NewRequest(http.MethodPost, f.BaseURL+"/send", strings.NewReader(formData.Encode()))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", token)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("failed to send request: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}

		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if !result.Status {
		return nil, fmt.Errorf("fonnte error: %s", result.Reason)
	}

	return &result, nil
}

var validOTPScopes = []data.Scope{data.ScopeOTPActivation, data.ScopePasswordReset}

func (f *FonnteClient) SendOTPMessage(target, countryCode, otp string, scope data.Scope) (*SendTextMessageResponse, error) {
	if !slices.Contains(validOTPScopes, scope) {
		return nil, ErrInvalidOTPScope
	}

	var message string
	switch scope {
	case data.ScopeOTPActivation:
		message = fmt.Sprintf("[Bocilmayo] Kode aktivasi akun Anda adalah: *%s*\nKode ini akan kedaluwarsa dalam 15 menit. Jangan bagikan kode ini kepada siapa pun.", otp)
	case data.ScopePasswordReset:
		message = fmt.Sprintf("[Bocilmayo] Kode reset kata sandi Anda adalah: *%s*\nKode ini akan kedaluwarsa dalam 15 menit. Jika Anda tidak merasa meminta reset kata sandi, abaikan pesan ini.", otp)
	default:
		return nil, ErrInvalidOTPScope
	}

	return f.SendTextMessage(target, message, countryCode)
}

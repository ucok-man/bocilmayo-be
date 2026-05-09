package main

import (
	"time"

	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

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

// swagger400ErrorEnvelope is the error response for bad request (400).
type swagger400ErrorEnvelope struct {
	Error struct {
		Code         string `json:"code" example:"Bad Request"`
		InternalCode string `json:"internal_code,omitempty" example:"invalid_input"`
		Message      string `json:"message" example:"Invalid request body"`
		Details      any    `json:"details,omitempty"`
	} `json:"error"`
}

// swagger401ErrorEnvelope is the error response for unauthorized (401).
type swagger401ErrorEnvelope struct {
	Error struct {
		Code         string `json:"code" example:"Unauthorized"`
		InternalCode string `json:"internal_code,omitempty" example:"invalid_auth_token"`
		Message      string `json:"message" example:"Invalid or missing authentication token"`
		Details      any    `json:"details,omitempty"`
	} `json:"error"`
}

// swagger403ErrorEnvelope is the error response for forbidden (403).
type swagger403ErrorEnvelope struct {
	Error struct {
		Code         string `json:"code" example:"Forbidden"`
		InternalCode string `json:"internal_code,omitempty" example:"insufficient_permissions"`
		Message      string `json:"message" example:"You do not have permission to access this resource"`
		Details      any    `json:"details,omitempty"`
	} `json:"error"`
}

// swagger404ErrorEnvelope is the error response for not found (404).
type swagger404ErrorEnvelope struct {
	Error struct {
		Code         string `json:"code" example:"Not Found"`
		InternalCode string `json:"internal_code,omitempty" example:"resource_not_found"`
		Message      string `json:"message" example:"The requested resource could not be found"`
		Details      any    `json:"details,omitempty"`
	} `json:"error"`
}

// swagger422ErrorEnvelope is the error response for unprocessable entity (422).
type swagger422ErrorEnvelope struct {
	Error struct {
		Code         string `json:"code" example:"Unprocessable Entity"`
		InternalCode string `json:"internal_code,omitempty" example:"validation_error"`
		Message      string `json:"message" example:"Validation failed"`
		Details      any    `json:"details,omitempty"`
	} `json:"error"`
}

// swagger500ErrorEnvelope is the error response for internal server error (500).
type swagger500ErrorEnvelope struct {
	Error struct {
		Code         string `json:"code" example:"Internal Server Error"`
		InternalCode string `json:"internal_code,omitempty" example:"internal_error"`
		Message      string `json:"message" example:"An unexpected error occurred. Please try again later"`
		Details      any    `json:"details,omitempty"`
	} `json:"error"`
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
	User            swaggerUser `json:"user"`
	ActivationToken string      `json:"activation_token" example:"act_123abc"`
}

// swaggerUser represents a user in API responses.
type swaggerUser struct {
	ID          int64        `json:"id" example:"1"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	IsActive    bool         `json:"is_active" example:"true"`
	Version     int          `json:"version" example:"1"`
	Username    string       `json:"username" example:"john_doe"`
	Image       string       `json:"image" example:""`
	PhoneNumber string       `json:"phone_number" example:"81234567890"`
	CountryCode string       `json:"country_code" example:"62"`
	Verified    bool         `json:"verified" example:"false"`
	Balance     int64        `json:"balance" example:"0"`
	Roles       []*data.Role `json:"roles,omitempty"`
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
	Username            string           `json:"username" example:"admin_bocil"`
	AuthenticationToken swaggerAuthToken `json:"authentication_token"`
}

// swaggerMessageResponse is a generic response body containing a message.
type swaggerMessageResponse struct {
	Message string `json:"message" example:"OTP verified successfully"`
}

type swaggerUserListResponse struct {
	Users    []*swaggerUser `json:"users"`
	Metadata data.Metadata  `json:"metadata"`
}

type swaggerRoleResponse struct {
	Role *data.Role `json:"role"`
}

type swaggerRolesResponse struct {
	Roles    []*data.Role  `json:"roles"`
	Metadata data.Metadata `json:"metadata"`
}

type swaggerPermissionResponse struct {
	Permission *data.Permission `json:"permission"`
}

type swaggerPermissionsResponse struct {
	Permissions []*data.Permission `json:"permissions"`
	Metadata    data.Metadata      `json:"metadata"`
}

type swaggerGameCategoryResponse struct {
	GameCategory *data.GameCategory `json:"game_category"`
}

type swaggerGameCategoriesResponse struct {
	GameCategories []*data.GameCategory `json:"game_categories"`
	Metadata       data.Metadata        `json:"metadata"`
}

type swaggerGameGenreResponse struct {
	GameGenre *data.GameGenre `json:"game_genre"`
}

type swaggerGameGenresResponse struct {
	GameGenres []*data.GameGenre `json:"game_genres"`
	Metadata   data.Metadata     `json:"metadata"`
}

type swaggerGameResponse struct {
	Game *data.Game `json:"game"`
}

type swaggerGamesResponse struct {
	Games    []*data.Game  `json:"games"`
	Metadata data.Metadata `json:"metadata"`
}

type swaggerProductCategoryResponse struct {
	ProductCategory *data.ProductCategory `json:"product_category"`
}

type swaggerProductCategoriesResponse struct {
	ProductCategories []*data.ProductCategory `json:"product_categories"`
	Metadata          data.Metadata           `json:"metadata"`
}

type swaggerProductProviderResponse struct {
	ProductProvider *data.ProductProvider `json:"product_provider"`
}

type swaggerProductProvidersResponse struct {
	ProductProviders []*data.ProductProvider `json:"product_providers"`
	Metadata         data.Metadata           `json:"metadata"`
}

type swaggerProductResponse struct {
	Product *data.Product `json:"product"`
}

type swaggerProductsResponse struct {
	Products []*data.Product `json:"products"`
	Metadata data.Metadata   `json:"metadata"`
}

type swaggerPaymentMethodCategoryResponse struct {
	PaymentMethodCategory *data.PaymentMethodCategory `json:"payment_method_category"`
}

type swaggerPaymentMethodCategoriesResponse struct {
	PaymentMethodCategories []*data.PaymentMethodCategory `json:"payment_method_categories"`
	Metadata                data.Metadata                 `json:"metadata"`
}

type swaggerPaymentMethodResponse struct {
	PaymentMethod *data.PaymentMethod `json:"payment_method"`
}

type swaggerPaymentMethodsResponse struct {
	PaymentMethods []*data.PaymentMethod `json:"payment_methods"`
	Metadata       data.Metadata         `json:"metadata"`
}

type swaggerBannerResponse struct {
	Banner *data.Banner `json:"banner"`
}

type swaggerBannersResponse struct {
	Banners  []*data.Banner `json:"banners"`
	Metadata data.Metadata  `json:"metadata"`
}

type swaggerLegalDocumentResponse struct {
	Document *data.LegalDocument `json:"document"`
}

type swaggerOrderProvider struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Data any    `json:"data"`
}

type swaggerOrder struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Invoice string           `json:"invoice"`
	Status  data.OrderStatus `json:"status"`
	Note    string           `json:"note"`

	OrderAccount       *data.OrderAccount       `json:"order_account,omitempty"`
	OrderProduct       *data.OrderProduct       `json:"order_product,omitempty"`
	OrderGame          *data.OrderGame          `json:"order_game,omitempty"`
	OrderPaymentMethod *data.OrderPaymentMethod `json:"order_payment_method,omitempty"`
	OrderPayment       *data.OrderPayment       `json:"order_payment,omitempty"`
	OrderProvider      *swaggerOrderProvider    `json:"order_provider,omitempty"`
}

type swaggerOrderResponse struct {
	Order *swaggerOrder `json:"order"`
}

type swaggerOrdersResponse struct {
	Orders   []*swaggerOrder `json:"orders"`
	Metadata data.Metadata   `json:"metadata"`
}

type swaggerTopupResponse struct {
	Topup *data.Topup `json:"topup"`
}

type swaggerTopupsResponse struct {
	Topups   []*data.Topup `json:"topups"`
	Metadata data.Metadata `json:"metadata"`
}

type swaggerUploadImageResponse struct {
	URL string `json:"url" example:"https://cdn.example.com/images/abc.png"`
}

type swaggerDashboardStatisticFilters struct {
	From            *time.Time `json:"from,omitempty"`
	To              *time.Time `json:"to,omitempty"`
	IsActive        *bool      `json:"is_active,omitempty"`
	PaymentProvider string     `json:"payment_provider,omitempty"`
	OrderProvider   string     `json:"order_provider,omitempty"`
	OrderStatus     string     `json:"order_status,omitempty"`
	TopupStatus     string     `json:"topup_status,omitempty"`
}

type swaggerDashboardStatisticEntitySummary struct {
	Total    int `json:"total"`
	Active   int `json:"active"`
	Inactive int `json:"inactive"`
}

type swaggerDashboardStatisticOrderSummary struct {
	Total       int   `json:"total"`
	Active      int   `json:"active"`
	Inactive    int   `json:"inactive"`
	Pending     int   `json:"pending"`
	Processing  int   `json:"processing"`
	Success     int   `json:"success"`
	Failed      int   `json:"failed"`
	Cancelled   int   `json:"cancelled"`
	GrossAmount int64 `json:"gross_amount"`
	PaidAmount  int64 `json:"paid_amount"`
	Provider    struct {
		Manual int `json:"manual"`
		Duitku int `json:"duitku"`
		Other  int `json:"other"`
	} `json:"provider"`
}

type swaggerDashboardStatisticTopupSummary struct {
	Total       int   `json:"total"`
	Active      int   `json:"active"`
	Inactive    int   `json:"inactive"`
	Pending     int   `json:"pending"`
	Success     int   `json:"success"`
	Cancelled   int   `json:"cancelled"`
	GrossAmount int64 `json:"gross_amount"`
	PaidAmount  int64 `json:"paid_amount"`
	Provider    struct {
		Manual int `json:"manual"`
		Duitku int `json:"duitku"`
		Other  int `json:"other"`
	} `json:"provider"`
}

type swaggerDashboardStatisticSummary struct {
	Users                   swaggerDashboardStatisticEntitySummary `json:"users"`
	Roles                   swaggerDashboardStatisticEntitySummary `json:"roles"`
	Games                   swaggerDashboardStatisticEntitySummary `json:"games"`
	GameCategories          swaggerDashboardStatisticEntitySummary `json:"game_categories"`
	GameGenres              swaggerDashboardStatisticEntitySummary `json:"game_genres"`
	ProductCategories       swaggerDashboardStatisticEntitySummary `json:"product_categories"`
	ProductProviders        swaggerDashboardStatisticEntitySummary `json:"product_providers"`
	Products                swaggerDashboardStatisticEntitySummary `json:"products"`
	PaymentMethodCategories swaggerDashboardStatisticEntitySummary `json:"payment_method_categories"`
	PaymentMethods          swaggerDashboardStatisticEntitySummary `json:"payment_methods"`
	Orders                  swaggerDashboardStatisticOrderSummary  `json:"orders"`
	Topups                  swaggerDashboardStatisticTopupSummary  `json:"topups"`
}

type swaggerDashboardStatisticsResponse struct {
	Filters swaggerDashboardStatisticFilters `json:"filters"`
	Summary swaggerDashboardStatisticSummary `json:"summary"`
}

type swaggerDigiflazzCallbackResponse struct {
	Message string           `json:"message"`
	Invoice string           `json:"invoice"`
	RefID   string           `json:"ref_id"`
	Status  data.OrderStatus `json:"status"`
}

type swaggerDuitkuCallbackResponse struct {
	Message         string           `json:"message"`
	MerchantOrderID string           `json:"merchant_order_id"`
	Status          data.OrderStatus `json:"status"`
}

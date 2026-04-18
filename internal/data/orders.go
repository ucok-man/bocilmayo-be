package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusSuccess    OrderStatus = "success"
	OrderStatusFailed     OrderStatus = "failed"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type OrderAccount struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
	CountryCode string `json:"country_code"`
	ReferenceID int64  `json:"reference_id"`
}

type OrderProduct struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Price       int    `json:"price"`
	Quantity    int    `json:"quantity"`
	ReferenceID int64  `json:"reference_id"`
}

type OrderGame struct {
	ID           int64          `json:"id"`
	Name         string         `json:"name"`
	Slug         string         `json:"slug"`
	Provider     string         `json:"provider"`
	TargetFields []*TargetField `json:"target_fields"`
	ReferenceID  int64          `json:"reference_id"`
}

type OrderPaymentMethod struct {
	ID          int64                 `json:"id"`
	Name        string                `json:"name"`
	Provider    PaymentMethodProvider `json:"provider"`
	FeeFlat     int                   `json:"fee_flat"`
	FeePercent  float64               `json:"fee_percent"`
	ReferenceID int64                 `json:"reference_id"`
}

type PaymentDetail struct {
	Provider      string `json:"provider"`
	MerchantCode  string `json:"merchant_code"`
	Reference     string `json:"reference"`
	PaymentURL    string `json:"payment_url"`
	VANumber      string `json:"va_number"`
	QRString      string `json:"qr_string"`
	AppURL        string `json:"app_url"`
	Amount        int64  `json:"amount"`
	StatusCode    string `json:"status_code"`
	StatusMessage string `json:"status_message"`
}

type PaymentData struct {
	Data              *PaymentDetail `json:"data"`
	MerchantOrderID   string         `json:"merchant_order_id"`
	PaymentMethodCode string         `json:"payment_method_code"`
	PaymentMethodID   int64          `json:"payment_method_id"`
	Channel           string         `json:"channel"`
}

type OrderPayment struct {
	ID                   int64        `json:"id"`
	BaseAmount           int          `json:"base_amount"`
	FeeAmount            int          `json:"fee_amount"`
	DeprecatedUniqAmount int          `json:"deprecated_uniq_amount"`
	DiscountAmount       int          `json:"discount_amount"`
	TotalAmount          int          `json:"total_amount"`
	PaidAt               *time.Time   `json:"paid_at,omitempty"`
	PaymentData          *PaymentData `json:"payment_data"`
}

type Order struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Invoice string      `json:"invoice"`
	Status  OrderStatus `json:"status"`
	Note    string      `json:"note"`

	OrderAccountID       int64 `json:"order_account_id"`
	OrderProductID       int64 `json:"order_product_id"`
	OrderGameID          int64 `json:"order_game_id"`
	OrderPaymentMethodID int64 `json:"order_payment_method_id"`
	OrderPaymentID       int64 `json:"order_payment_id"`

	OrderAccount       *OrderAccount       `json:"order_account,omitempty"`
	OrderProduct       *OrderProduct       `json:"order_product,omitempty"`
	OrderGame          *OrderGame          `json:"order_game,omitempty"`
	OrderPaymentMethod *OrderPaymentMethod `json:"order_payment_method,omitempty"`
	OrderPayment       *OrderPayment       `json:"order_payment,omitempty"`
}

type OrderModel struct {
	db     *sql.DB
	models *Models
}

func (m OrderModel) InsertOne(order *Order) error {
	if order == nil {
		return fmt.Errorf("order is nil")
	}

	if order.OrderAccount == nil {
		return fmt.Errorf("order account is required")
	}

	if order.OrderProduct == nil {
		return fmt.Errorf("order product is required")
	}

	if order.OrderGame == nil {
		return fmt.Errorf("order game is required")
	}

	if order.OrderPaymentMethod == nil {
		return fmt.Errorf("order payment method is required")
	}

	if len(order.OrderGame.TargetFields) == 0 {
		return fmt.Errorf("order game target fields is required")
	}

	targetFieldsJSON, err := json.Marshal(order.OrderGame.TargetFields)
	if err != nil {
		return err
	}

	if order.Status == "" {
		order.Status = OrderStatusPending
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	rollback := func() {
		_ = tx.Rollback()
	}

	var orderAccountReferenceID any
	if order.OrderAccount.ReferenceID != 0 {
		orderAccountReferenceID = order.OrderAccount.ReferenceID
	}

	if err := tx.QueryRowContext(ctx, `insert into order_accounts (username, phone_number, country_code, reference_id) values ($1, $2, $3, $4) returning id`,
		order.OrderAccount.Username,
		order.OrderAccount.PhoneNumber,
		order.OrderAccount.CountryCode,
		orderAccountReferenceID,
	).Scan(&order.OrderAccount.ID); err != nil {
		rollback()
		return err
	}
	order.OrderAccountID = order.OrderAccount.ID

	if err := tx.QueryRowContext(ctx, `insert into order_products (name, sku, price, quantity, reference_id) values ($1, $2, $3, $4, $5) returning id`,
		order.OrderProduct.Name,
		order.OrderProduct.SKU,
		order.OrderProduct.Price,
		order.OrderProduct.Quantity,
		order.OrderProduct.ReferenceID,
	).Scan(&order.OrderProduct.ID); err != nil {
		rollback()
		return err
	}
	order.OrderProductID = order.OrderProduct.ID

	if err := tx.QueryRowContext(ctx, `insert into order_games (name, slug, provider, target_fields, reference_id) values ($1, $2, $3, $4, $5) returning id`,
		order.OrderGame.Name,
		order.OrderGame.Slug,
		order.OrderGame.Provider,
		targetFieldsJSON,
		order.OrderGame.ReferenceID,
	).Scan(&order.OrderGame.ID); err != nil {
		rollback()
		return err
	}
	order.OrderGameID = order.OrderGame.ID

	if err := tx.QueryRowContext(ctx, `insert into order_payment_methods (name, provider, fee_flat, fee_percent, reference_id) values ($1, $2, $3, $4, $5) returning id`,
		order.OrderPaymentMethod.Name,
		order.OrderPaymentMethod.Provider,
		order.OrderPaymentMethod.FeeFlat,
		order.OrderPaymentMethod.FeePercent,
		order.OrderPaymentMethod.ReferenceID,
	).Scan(&order.OrderPaymentMethod.ID); err != nil {
		rollback()
		return err
	}
	order.OrderPaymentMethodID = order.OrderPaymentMethod.ID

	if order.OrderPayment != nil {
		if order.OrderPayment.PaymentData == nil {
			rollback()
			return fmt.Errorf("order payment payment data is required")
		}

		paymentDataJSON, err := json.Marshal(order.OrderPayment.PaymentData)
		if err != nil {
			rollback()
			return err
		}

		if err := tx.QueryRowContext(ctx, `insert into order_payment (base_amount, fee_amount, deprecated_uniq_amount, discount_amount, total_amount, paid_at, payment_data) values ($1, $2, $3, $4, $5, $6, $7) returning id`,
			order.OrderPayment.BaseAmount,
			order.OrderPayment.FeeAmount,
			order.OrderPayment.DeprecatedUniqAmount,
			order.OrderPayment.DiscountAmount,
			order.OrderPayment.TotalAmount,
			order.OrderPayment.PaidAt,
			paymentDataJSON,
		).Scan(&order.OrderPayment.ID); err != nil {
			rollback()
			return err
		}

		order.OrderPaymentID = order.OrderPayment.ID
	}

	var orderPaymentID any
	if order.OrderPaymentID != 0 {
		orderPaymentID = order.OrderPaymentID
	}

	if err := tx.QueryRowContext(ctx, `insert into orders (invoice, status, note, order_account_id, order_product_id, order_game_id, order_payment_method_id, order_payment_id) values ($1, $2, $3, $4, $5, $6, $7, $8) returning id, created_at, updated_at, is_active, version`,
		order.Invoice,
		order.Status,
		order.Note,
		order.OrderAccountID,
		order.OrderProductID,
		order.OrderGameID,
		order.OrderPaymentMethodID,
		orderPaymentID,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt, &order.IsActive, &order.Version); err != nil {
		rollback()
		return err
	}

	return tx.Commit()
}

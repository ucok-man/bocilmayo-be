package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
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
	ID                int64               `json:"id"`
	Name              string              `json:"name"`
	Slug              string              `json:"slug"`
	Provider          string              `json:"provider"`
	TargetFields      []*TargetField      `json:"target_fields"`
	CrossTargetFields []*CrossTargetField `json:"cross_target_fields,omitempty"`
	ReferenceID       int64               `json:"reference_id"`
}

type OrderPaymentMethod struct {
	ID          int64                 `json:"id"`
	Name        string                `json:"name"`
	Provider    PaymentMethodProvider `json:"provider"`
	Code        string                `json:"code"`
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

type OrderProvider struct {
	ID   int64           `json:"id"`
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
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
	Logs    []string    `json:"-"`

	OrderAccountID       int64 `json:"order_account_id"`
	OrderProductID       int64 `json:"order_product_id"`
	OrderGameID          int64 `json:"order_game_id"`
	OrderPaymentMethodID int64 `json:"order_payment_method_id"`
	OrderPaymentID       int64 `json:"order_payment_id"`
	OrderProviderID      int64 `json:"order_provider_id"`

	OrderAccount       *OrderAccount       `json:"order_account,omitempty"`
	OrderProduct       *OrderProduct       `json:"order_product,omitempty"`
	OrderGame          *OrderGame          `json:"order_game,omitempty"`
	OrderPaymentMethod *OrderPaymentMethod `json:"order_payment_method,omitempty"`
	OrderPayment       *OrderPayment       `json:"order_payment,omitempty"`
	OrderProvider      *OrderProvider      `json:"order_provider,omitempty"`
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

	if order.OrderPayment == nil {
		return fmt.Errorf("order payment is required")
	}

	if order.OrderProvider == nil {
		return fmt.Errorf("order provider is required")
	}

	if order.Logs == nil {
		order.Logs = []string{}
	}

	if len(order.OrderGame.TargetFields) == 0 {
		return fmt.Errorf("order game target fields is required")
	}

	targetFieldsJSON, err := json.Marshal(order.OrderGame.TargetFields)
	if err != nil {
		return err
	}

	crossTargetFields := order.OrderGame.CrossTargetFields
	if crossTargetFields == nil {
		crossTargetFields = []*CrossTargetField{}
	}

	crossTargetFieldsJSON, err := json.Marshal(crossTargetFields)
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

	if err := tx.QueryRowContext(ctx, `insert into order_providers (name) values ($1) returning id`,
		order.OrderProvider.Name,
	).Scan(&order.OrderProvider.ID); err != nil {
		rollback()
		return err
	}

	if err := tx.QueryRowContext(ctx, `insert into order_games (name, slug, provider, target_fields, cross_target_fields, reference_id) values ($1, $2, $3, $4, $5, $6) returning id`,
		order.OrderGame.Name,
		order.OrderGame.Slug,
		order.OrderGame.Provider,
		targetFieldsJSON,
		crossTargetFieldsJSON,
		order.OrderGame.ReferenceID,
	).Scan(&order.OrderGame.ID); err != nil {
		rollback()
		return err
	}
	order.OrderGameID = order.OrderGame.ID

	if err := tx.QueryRowContext(ctx, `insert into order_payment_methods (name, code, provider, fee_flat, fee_percent, reference_id) values ($1, $2, $3, $4, $5, $6) returning id`,
		order.OrderPaymentMethod.Name,
		order.OrderPaymentMethod.Code,
		order.OrderPaymentMethod.Provider,
		order.OrderPaymentMethod.FeeFlat,
		order.OrderPaymentMethod.FeePercent,
		order.OrderPaymentMethod.ReferenceID,
	).Scan(&order.OrderPaymentMethod.ID); err != nil {
		rollback()
		return err
	}
	order.OrderPaymentMethodID = order.OrderPaymentMethod.ID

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

	var orderPaymentID any = order.OrderPaymentID
	var orderProviderID any = order.OrderProvider.ID

	if err := tx.QueryRowContext(ctx, `insert into orders (invoice, status, note, logs, order_account_id, order_product_id, order_game_id, order_payment_method_id, order_payment_id, order_provider_id) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) returning id, created_at, updated_at, is_active, version`,
		order.Invoice,
		order.Status,
		order.Note,
		pq.Array(order.Logs),
		order.OrderAccountID,
		order.OrderProductID,
		order.OrderGameID,
		order.OrderPaymentMethodID,
		orderPaymentID,
		orderProviderID,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt, &order.IsActive, &order.Version); err != nil {
		rollback()
		return err
	}

	return tx.Commit()
}

func (m OrderModel) GetOneByInvoice(invoice string) (*Order, error) {
	if strings.TrimSpace(invoice) == "" {
		return nil, fmt.Errorf("invoice is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `select id from orders where invoice = $1`

	var orderID int64
	if err := m.db.QueryRowContext(ctx, query, invoice).Scan(&orderID); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return m.GetOneByID(orderID)
}

var GetMany_AllowedOrderSortFields = map[string]string{
	"created_at": "o.created_at",
	"updated_at": "o.updated_at",
	"invoice":    "o.invoice",
	"status":     "o.status",
}

func (m OrderModel) GetMany(params QueryOptions) ([]*Order, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedOrderSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"o.invoice", "o.note"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "user_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("oa.reference_id = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("o.is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "status" && filter.Operator == "=" {
			if value, ok := filter.Value.(OrderStatus); ok {
				where.AddClause(fmt.Sprintf("o.status = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "order_provider" && filter.Operator == "=" {
			if value, ok := filter.Value.(string); ok {
				where.AddClause(fmt.Sprintf("lower(op.name) = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "payment_provider" && filter.Operator == "=" {
			if value, ok := filter.Value.(string); ok {
				where.AddClause(fmt.Sprintf("lower(opm.provider) = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf(`
		select count(*)
		from orders o
		join order_accounts oa on oa.id = o.order_account_id
		join order_payment_methods opm on opm.id = o.order_payment_method_id
		join order_providers op on op.id = o.order_provider_id
		where %s`, whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select
			o.id, o.created_at, o.updated_at, o.is_active, o.version,
			o.invoice, o.status, o.note, o.logs, o.order_account_id, o.order_product_id, o.order_game_id, o.order_payment_method_id, o.order_payment_id, o.order_provider_id,
			oa.id, oa.username, oa.phone_number, oa.country_code, oa.reference_id,
			opr.id, opr.name, opr.sku, opr.price, opr.quantity, opr.reference_id,
			og.id, og.name, og.slug, og.provider, og.target_fields, og.cross_target_fields, og.reference_id,
			opm.id, opm.name, opm.provider, opm.code, opm.fee_flat, opm.fee_percent, opm.reference_id,
			op.id, op.name, op.data,
			pay.id, pay.base_amount, pay.fee_amount, pay.deprecated_uniq_amount, pay.discount_amount, pay.total_amount, pay.paid_at, pay.payment_data
		from orders o
		join order_accounts oa on oa.id = o.order_account_id
		join order_products opr on opr.id = o.order_product_id
		join order_games og on og.id = o.order_game_id
		join order_payment_methods opm on opm.id = o.order_payment_method_id
		join order_providers op on op.id = o.order_provider_id
		join order_payment pay on pay.id = o.order_payment_id
		where %s
		order by %s %s`, whereClause, sortField, sortDirection)
	dataQuery := baseQuery
	dataArgs := args
	if !params.BypassPagination {
		dataQuery = fmt.Sprintf(`
			%s
			limit $%d offset $%d`, baseQuery, argPos, argPos+1)
		dataArgs = append(dataArgs, pageSize, (page-1)*pageSize)
	}

	rows, err := m.db.QueryContext(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	orders := make([]*Order, 0)
	for rows.Next() {
		var order Order
		var account OrderAccount
		var accountReferenceID sql.NullInt64
		var product OrderProduct
		var game OrderGame
		var gameTargetFieldsJSON []byte
		var gameCrossTargetFieldsJSON []byte
		var paymentMethod OrderPaymentMethod
		var provider OrderProvider
		var providerDataJSON []byte
		var payment OrderPayment
		var paymentDataJSON []byte

		if err := rows.Scan(
			&order.ID,
			&order.CreatedAt,
			&order.UpdatedAt,
			&order.IsActive,
			&order.Version,
			&order.Invoice,
			&order.Status,
			&order.Note,
			pq.Array(&order.Logs),
			&order.OrderAccountID,
			&order.OrderProductID,
			&order.OrderGameID,
			&order.OrderPaymentMethodID,
			&order.OrderPaymentID,
			&order.OrderProviderID,
			&account.ID,
			&account.Username,
			&account.PhoneNumber,
			&account.CountryCode,
			&accountReferenceID,
			&product.ID,
			&product.Name,
			&product.SKU,
			&product.Price,
			&product.Quantity,
			&product.ReferenceID,
			&game.ID,
			&game.Name,
			&game.Slug,
			&game.Provider,
			&gameTargetFieldsJSON,
			&gameCrossTargetFieldsJSON,
			&game.ReferenceID,
			&paymentMethod.ID,
			&paymentMethod.Name,
			&paymentMethod.Provider,
			&paymentMethod.Code,
			&paymentMethod.FeeFlat,
			&paymentMethod.FeePercent,
			&paymentMethod.ReferenceID,
			&provider.ID,
			&provider.Name,
			&providerDataJSON,
			&payment.ID,
			&payment.BaseAmount,
			&payment.FeeAmount,
			&payment.DeprecatedUniqAmount,
			&payment.DiscountAmount,
			&payment.TotalAmount,
			&payment.PaidAt,
			&paymentDataJSON,
		); err != nil {
			return nil, Metadata{}, err
		}

		if accountReferenceID.Valid {
			account.ReferenceID = accountReferenceID.Int64
		}

		if len(gameTargetFieldsJSON) > 0 {
			var targetFields []*TargetField
			if err := json.Unmarshal(gameTargetFieldsJSON, &targetFields); err != nil {
				return nil, Metadata{}, err
			}
			game.TargetFields = targetFields
		}

		if len(gameCrossTargetFieldsJSON) > 0 {
			var crossTargetFields []*CrossTargetField
			if err := json.Unmarshal(gameCrossTargetFieldsJSON, &crossTargetFields); err != nil {
				return nil, Metadata{}, err
			}
			game.CrossTargetFields = crossTargetFields
		}

		if len(providerDataJSON) > 0 {
			provider.Data = providerDataJSON
		}

		if len(paymentDataJSON) > 0 {
			var paymentData PaymentData
			if err := json.Unmarshal(paymentDataJSON, &paymentData); err != nil {
				return nil, Metadata{}, err
			}
			payment.PaymentData = &paymentData
		}

		order.OrderAccount = &account
		order.OrderProduct = &product
		order.OrderGame = &game
		order.OrderPaymentMethod = &paymentMethod
		order.OrderProvider = &provider
		order.OrderPayment = &payment

		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return orders, metadata, nil
}

func (m OrderModel) UpdateOne(order *Order) error {
	if order == nil {
		return fmt.Errorf("order is nil")
	}

	if order.ID < 1 {
		return fmt.Errorf("order id is required")
	}

	if strings.TrimSpace(order.Invoice) == "" {
		return fmt.Errorf("invoice is required")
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

	if order.OrderProvider == nil {
		return fmt.Errorf("order provider is required")
	}

	if order.OrderPayment == nil {
		return fmt.Errorf("order payment is required")
	}

	if len(order.OrderGame.TargetFields) == 0 {
		return fmt.Errorf("order game target fields is required")
	}

	targetFieldsJSON, err := json.Marshal(order.OrderGame.TargetFields)
	if err != nil {
		return err
	}

	crossTargetFields := order.OrderGame.CrossTargetFields
	if crossTargetFields == nil {
		crossTargetFields = []*CrossTargetField{}
	}

	crossTargetFieldsJSON, err := json.Marshal(crossTargetFields)
	if err != nil {
		return err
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

	var accountReferenceID any
	if order.OrderAccount.ReferenceID != 0 {
		accountReferenceID = order.OrderAccount.ReferenceID
	}

	res, err := tx.ExecContext(ctx, `update order_accounts
set username = $1, phone_number = $2, country_code = $3, reference_id = $4
where id = $5`,
		order.OrderAccount.Username,
		order.OrderAccount.PhoneNumber,
		order.OrderAccount.CountryCode,
		accountReferenceID,
		order.OrderAccountID,
	)
	if err != nil {
		rollback()
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		rollback()
		return err
	}
	if rowsAffected == 0 {
		rollback()
		return ErrRecordNotFound
	}

	// for provider, cannot be updated to prevent data inconsistency with top up processing in callback handlers.
	res, err = tx.ExecContext(ctx, `update order_products
set name = $1, sku = $2, price = $3, quantity = $4, reference_id = $5
where id = $6`,
		order.OrderProduct.Name,
		order.OrderProduct.SKU,
		order.OrderProduct.Price,
		order.OrderProduct.Quantity,
		order.OrderProduct.ReferenceID,
		order.OrderProductID,
	)
	if err != nil {
		rollback()
		return err
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		rollback()
		return err
	}
	if rowsAffected == 0 {
		rollback()
		return ErrRecordNotFound
	}

	res, err = tx.ExecContext(ctx, `update order_games
set name = $1, slug = $2, provider = $3, target_fields = $4, cross_target_fields = $5, reference_id = $6
where id = $7`,
		order.OrderGame.Name,
		order.OrderGame.Slug,
		order.OrderGame.Provider,
		targetFieldsJSON,
		crossTargetFieldsJSON,
		order.OrderGame.ReferenceID,
		order.OrderGameID,
	)
	if err != nil {
		rollback()
		return err
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		rollback()
		return err
	}
	if rowsAffected == 0 {
		rollback()
		return ErrRecordNotFound
	}

	res, err = tx.ExecContext(ctx, `update order_payment_methods
set name = $1, code = $2, provider = $3, fee_flat = $4, fee_percent = $5, reference_id = $6
where id = $7`,
		order.OrderPaymentMethod.Name,
		order.OrderPaymentMethod.Code,
		order.OrderPaymentMethod.Provider,
		order.OrderPaymentMethod.FeeFlat,
		order.OrderPaymentMethod.FeePercent,
		order.OrderPaymentMethod.ReferenceID,
		order.OrderPaymentMethodID,
	)
	if err != nil {
		rollback()
		return err
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		rollback()
		return err
	}
	if rowsAffected == 0 {
		rollback()
		return ErrRecordNotFound
	}

	if order.OrderPayment.PaymentData == nil {
		rollback()
		return fmt.Errorf("order payment payment data is required")
	}

	paymentDataJSON, err := json.Marshal(order.OrderPayment.PaymentData)
	if err != nil {
		rollback()
		return err
	}

	if order.OrderPayment.ID == 0 {
		order.OrderPayment.ID = order.OrderPaymentID
	}

	res, err = tx.ExecContext(ctx, `update order_payment
set base_amount = $1, fee_amount = $2, deprecated_uniq_amount = $3, discount_amount = $4, total_amount = $5, paid_at = $6, payment_data = $7
where id = $8`,
		order.OrderPayment.BaseAmount,
		order.OrderPayment.FeeAmount,
		order.OrderPayment.DeprecatedUniqAmount,
		order.OrderPayment.DiscountAmount,
		order.OrderPayment.TotalAmount,
		order.OrderPayment.PaidAt,
		paymentDataJSON,
		order.OrderPayment.ID,
	)
	if err != nil {
		rollback()
		return err
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		rollback()
		return err
	}
	if rowsAffected == 0 {
		rollback()
		return ErrRecordNotFound
	}

	order.OrderPaymentID = order.OrderPayment.ID

	var providerData any
	if len(order.OrderProvider.Data) > 0 {
		providerData = []byte(order.OrderProvider.Data)
	}

	res, err = tx.ExecContext(ctx, `update order_providers set name = $1, data = $2 where id = $3`,
		order.OrderProvider.Name,
		providerData,
		order.OrderProviderID,
	)
	if err != nil {
		rollback()
		return err
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		rollback()
		return err
	}
	if rowsAffected == 0 {
		rollback()
		return ErrRecordNotFound
	}

	query := `update orders
	set invoice = $1, status = $2, note = $3, order_account_id = $4, order_product_id = $5, order_game_id = $6, order_payment_method_id = $7, order_payment_id = $8, order_provider_id = $9, updated_at = now(), version = version + 1
	where id = $10 and version = $11
	returning updated_at, version`

	if err := tx.QueryRowContext(ctx, query,
		order.Invoice,
		order.Status,
		order.Note,
		order.OrderAccountID,
		order.OrderProductID,
		order.OrderGameID,
		order.OrderPaymentMethodID,
		order.OrderPaymentID,
		order.OrderProviderID,
		order.ID,
		order.Version,
	).Scan(&order.UpdatedAt, &order.Version); err != nil {
		rollback()
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		rollback()
		return err
	}

	return nil
}

func (m OrderModel) DeleteOneSoft(id int64) error {
	if id < 1 {
		return fmt.Errorf("id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `update orders set is_active = false, updated_at = now(), version = version + 1 where id = $1 and is_active = true`
	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m OrderModel) RestoreOneSoft(id int64) error {
	if id < 1 {
		return fmt.Errorf("id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `update orders set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`
	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m OrderModel) GetOneByID(id int64) (*Order, error) {
	if id < 1 {
		return nil, fmt.Errorf("id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `select id, created_at, updated_at, is_active, version, invoice, status, note, logs, order_account_id, order_product_id, order_game_id, order_payment_method_id, order_payment_id, order_provider_id from orders where id = $1`

	var order Order
	if err := m.db.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.IsActive,
		&order.Version,
		&order.Invoice,
		&order.Status,
		&order.Note,
		pq.Array(&order.Logs),
		&order.OrderAccountID,
		&order.OrderProductID,
		&order.OrderGameID,
		&order.OrderPaymentMethodID,
		&order.OrderPaymentID,
		&order.OrderProviderID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	accountQuery := `select id, username, phone_number, country_code, reference_id from order_accounts where id = $1`
	var account OrderAccount
	var accountReferenceID sql.NullInt64
	if err := m.db.QueryRowContext(ctx, accountQuery, order.OrderAccountID).Scan(
		&account.ID,
		&account.Username,
		&account.PhoneNumber,
		&account.CountryCode,
		&accountReferenceID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	if accountReferenceID.Valid {
		account.ReferenceID = accountReferenceID.Int64
	}
	order.OrderAccount = &account

	productQuery := `select id, name, sku, price, quantity, reference_id from order_products where id = $1`
	var product OrderProduct
	if err := m.db.QueryRowContext(ctx, productQuery, order.OrderProductID).Scan(
		&product.ID,
		&product.Name,
		&product.SKU,
		&product.Price,
		&product.Quantity,
		&product.ReferenceID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	order.OrderProduct = &product

	gameQuery := `select id, name, slug, provider, target_fields, cross_target_fields, reference_id from order_games where id = $1`
	var game OrderGame
	var gameTargetFieldsJSON []byte
	var gameCrossTargetFieldsJSON []byte
	if err := m.db.QueryRowContext(ctx, gameQuery, order.OrderGameID).Scan(
		&game.ID,
		&game.Name,
		&game.Slug,
		&game.Provider,
		&gameTargetFieldsJSON,
		&gameCrossTargetFieldsJSON,
		&game.ReferenceID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	if len(gameTargetFieldsJSON) > 0 {
		var targetFields []*TargetField
		if err := json.Unmarshal(gameTargetFieldsJSON, &targetFields); err != nil {
			return nil, err
		}
		game.TargetFields = targetFields
	}

	if len(gameCrossTargetFieldsJSON) > 0 {
		var crossTargetFields []*CrossTargetField
		if err := json.Unmarshal(gameCrossTargetFieldsJSON, &crossTargetFields); err != nil {
			return nil, err
		}
		game.CrossTargetFields = crossTargetFields
	}
	order.OrderGame = &game

	paymentMethodQuery := `select id, name, provider, code, fee_flat, fee_percent, reference_id from order_payment_methods where id = $1`
	var paymentMethod OrderPaymentMethod
	if err := m.db.QueryRowContext(ctx, paymentMethodQuery, order.OrderPaymentMethodID).Scan(
		&paymentMethod.ID,
		&paymentMethod.Name,
		&paymentMethod.Provider,
		&paymentMethod.Code,
		&paymentMethod.FeeFlat,
		&paymentMethod.FeePercent,
		&paymentMethod.ReferenceID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	order.OrderPaymentMethod = &paymentMethod

	providerQuery := `select id, name, data from order_providers where id = $1`
	var provider OrderProvider
	var providerDataJSON []byte
	if err := m.db.QueryRowContext(ctx, providerQuery, order.OrderProviderID).Scan(
		&provider.ID,
		&provider.Name,
		&providerDataJSON,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	if len(providerDataJSON) > 0 {
		provider.Data = providerDataJSON
	}
	order.OrderProvider = &provider

	paymentQuery := `select id, base_amount, fee_amount, deprecated_uniq_amount, discount_amount, total_amount, paid_at, payment_data from order_payment where id = $1`

	var payment OrderPayment
	var paymentDataJSON []byte
	if err := m.db.QueryRowContext(ctx, paymentQuery, order.OrderPaymentID).Scan(
		&payment.ID,
		&payment.BaseAmount,
		&payment.FeeAmount,
		&payment.DeprecatedUniqAmount,
		&payment.DiscountAmount,
		&payment.TotalAmount,
		&payment.PaidAt,
		&paymentDataJSON,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	if len(paymentDataJSON) > 0 {
		var paymentData PaymentData
		if err := json.Unmarshal(paymentDataJSON, &paymentData); err != nil {
			return nil, err
		}
		payment.PaymentData = &paymentData
	}
	order.OrderPayment = &payment

	return &order, nil
}

func (m OrderModel) GetOneOwnByID(id int64, userID int64) (*Order, error) {
	if id < 1 {
		return nil, fmt.Errorf("id is required")
	}
	if userID < 1 {
		return nil, fmt.Errorf("user id is required")
	}

	order, err := m.GetOneByID(id)
	if err != nil {
		return nil, err
	}

	if order.OrderAccount == nil || order.OrderAccount.ReferenceID != userID {
		return nil, ErrRecordNotFound
	}

	return order, nil
}

func (m OrderModel) AppendLog(orderID int64, log string) error {
	if orderID < 1 {
		return fmt.Errorf("order id is required")
	}

	if strings.TrimSpace(log) == "" {
		return fmt.Errorf("log is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `update orders set logs = array_append(logs, $1), updated_at = now() where id = $2`

	_, err := m.db.ExecContext(ctx, query, log, orderID)
	return err
}

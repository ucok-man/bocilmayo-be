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

type TopupStatus string

const (
	TopupStatusPending   TopupStatus = "pending"
	TopupStatusSuccess   TopupStatus = "success"
	TopupStatusCancelled TopupStatus = "cancelled"
)

type TopupAccount struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
	CountryCode string `json:"country_code"`
	ReferenceID int64  `json:"reference_id"`
}

type TopupPaymentMethod struct {
	ID          int64                 `json:"id"`
	Name        string                `json:"name"`
	Provider    PaymentMethodProvider `json:"provider"`
	Code        string                `json:"code"`
	FeeFlat     int                   `json:"fee_flat"`
	FeePercent  float64               `json:"fee_percent"`
	ReferenceID int64                 `json:"reference_id"`
}

type TopupPayment struct {
	ID                   int64        `json:"id"`
	BaseAmount           int          `json:"base_amount"`
	FeeAmount            int          `json:"fee_amount"`
	DeprecatedUniqAmount int          `json:"deprecated_uniq_amount"`
	TotalAmount          int          `json:"total_amount"`
	PaidAt               *time.Time   `json:"paid_at,omitempty"`
	PaymentData          *PaymentData `json:"payment_data"`
}

type Topup struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Invoice string      `json:"invoice"`
	Status  TopupStatus `json:"status"`
	Logs    []string    `json:"-"`
	Note    string      `json:"note,omitempty"`

	TopupAccountID       int64 `json:"topup_account_id"`
	TopupPaymentMethodID int64 `json:"topup_payment_method_id"`
	TopupPaymentID       int64 `json:"topup_payment_id"`

	TopupAccount       *TopupAccount       `json:"topup_account,omitempty"`
	TopupPaymentMethod *TopupPaymentMethod `json:"topup_payment_method,omitempty"`
	TopupPayment       *TopupPayment       `json:"topup_payment,omitempty"`
}

type TopupModel struct {
	db     *sql.DB
	models *Models
}

func (m TopupModel) InsertOne(topup *Topup) error {
	if topup == nil {
		return fmt.Errorf("topup is nil")
	}
	if topup.TopupAccount == nil {
		return fmt.Errorf("topup account is required")
	}
	if topup.TopupPaymentMethod == nil {
		return fmt.Errorf("topup payment method is required")
	}
	if topup.TopupPayment == nil {
		return fmt.Errorf("topup payment is required")
	}
	if topup.TopupPayment.PaymentData == nil {
		return fmt.Errorf("topup payment data is required")
	}
	if strings.TrimSpace(topup.Invoice) == "" {
		return fmt.Errorf("invoice is required")
	}
	if topup.Logs == nil {
		topup.Logs = []string{}
	}
	if topup.Status == "" {
		topup.Status = TopupStatusPending
	}

	paymentDataJSON, err := json.Marshal(topup.TopupPayment.PaymentData)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	rollback := func() { _ = tx.Rollback() }

	var accountReferenceID any
	if topup.TopupAccount.ReferenceID != 0 {
		accountReferenceID = topup.TopupAccount.ReferenceID
	}

	if err := tx.QueryRowContext(ctx, `insert into topup_accounts (username, phone_number, country_code, reference_id) values ($1, $2, $3, $4) returning id`,
		topup.TopupAccount.Username,
		topup.TopupAccount.PhoneNumber,
		topup.TopupAccount.CountryCode,
		accountReferenceID,
	).Scan(&topup.TopupAccount.ID); err != nil {
		rollback()
		return err
	}
	topup.TopupAccountID = topup.TopupAccount.ID

	if err := tx.QueryRowContext(ctx, `insert into topup_payment_methods (name, code, provider, fee_flat, fee_percent, reference_id) values ($1, $2, $3, $4, $5, $6) returning id`,
		topup.TopupPaymentMethod.Name,
		topup.TopupPaymentMethod.Code,
		topup.TopupPaymentMethod.Provider,
		topup.TopupPaymentMethod.FeeFlat,
		topup.TopupPaymentMethod.FeePercent,
		topup.TopupPaymentMethod.ReferenceID,
	).Scan(&topup.TopupPaymentMethod.ID); err != nil {
		rollback()
		return err
	}
	topup.TopupPaymentMethodID = topup.TopupPaymentMethod.ID

	if err := tx.QueryRowContext(ctx, `insert into topup_payment (base_amount, fee_amount, deprecated_uniq_amount, total_amount, paid_at, payment_data) values ($1, $2, $3, $4, $5, $6) returning id`,
		topup.TopupPayment.BaseAmount,
		topup.TopupPayment.FeeAmount,
		topup.TopupPayment.DeprecatedUniqAmount,
		topup.TopupPayment.TotalAmount,
		topup.TopupPayment.PaidAt,
		paymentDataJSON,
	).Scan(&topup.TopupPayment.ID); err != nil {
		rollback()
		return err
	}
	topup.TopupPaymentID = topup.TopupPayment.ID

	if err := tx.QueryRowContext(ctx, `insert into topup (invoice, status, logs, note, topup_account_id, topup_payment_method_id, topup_payment_id) values ($1, $2, $3, $4, $5, $6, $7) returning id, created_at, updated_at, is_active, version`,
		topup.Invoice,
		topup.Status,
		pq.Array(topup.Logs),
		topup.Note,
		topup.TopupAccountID,
		topup.TopupPaymentMethodID,
		topup.TopupPaymentID,
	).Scan(&topup.ID, &topup.CreatedAt, &topup.UpdatedAt, &topup.IsActive, &topup.Version); err != nil {
		rollback()
		return err
	}

	return tx.Commit()
}

func (m TopupModel) GetOneByInvoice(invoice string) (*Topup, error) {
	if strings.TrimSpace(invoice) == "" {
		return nil, fmt.Errorf("invoice is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `select id from topup where invoice = $1`

	var topupID int64
	if err := m.db.QueryRowContext(ctx, query, invoice).Scan(&topupID); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return m.GetOneByID(topupID)
}

var GetMany_AllowedTopupSortFields = map[string]string{
	"created_at": "t.created_at",
	"updated_at": "t.updated_at",
	"invoice":    "t.invoice",
	"status":     "t.status",
}

func (m TopupModel) GetMany(params QueryOptions) ([]*Topup, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedTopupSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"t.invoice"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "user_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("ta.reference_id = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("t.is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "status" && filter.Operator == "=" {
			if value, ok := filter.Value.(TopupStatus); ok {
				where.AddClause(fmt.Sprintf("t.status = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "provider" && filter.Operator == "=" {
			if value, ok := filter.Value.(string); ok {
				where.AddClause(fmt.Sprintf("tpm.provider = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf(`
		select count(*)
		from topup t
		join topup_accounts ta on ta.id = t.topup_account_id
		join topup_payment_methods tpm on tpm.id = t.topup_payment_method_id
		where %s`, whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select t.id
		from topup t
		join topup_accounts ta on ta.id = t.topup_account_id
		join topup_payment_methods tpm on tpm.id = t.topup_payment_method_id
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

	topups := make([]*Topup, 0)
	for rows.Next() {
		var topupID int64
		if err := rows.Scan(&topupID); err != nil {
			return nil, Metadata{}, err
		}

		topup, err := m.GetOneByID(topupID)
		if err != nil {
			return nil, Metadata{}, err
		}

		topups = append(topups, topup)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return topups, metadata, nil
}

func (m TopupModel) UpdateOne(topup *Topup) error {
	if topup == nil {
		return fmt.Errorf("topup is nil")
	}
	if topup.ID < 1 {
		return fmt.Errorf("topup id is required")
	}
	if strings.TrimSpace(topup.Invoice) == "" {
		return fmt.Errorf("invoice is required")
	}
	if topup.TopupAccount == nil {
		return fmt.Errorf("topup account is required")
	}
	if topup.TopupPaymentMethod == nil {
		return fmt.Errorf("topup payment method is required")
	}
	if topup.TopupPayment == nil {
		return fmt.Errorf("topup payment is required")
	}
	if topup.TopupPayment.PaymentData == nil {
		return fmt.Errorf("topup payment data is required")
	}

	paymentDataJSON, err := json.Marshal(topup.TopupPayment.PaymentData)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	rollback := func() { _ = tx.Rollback() }

	var accountReferenceID any
	if topup.TopupAccount.ReferenceID != 0 {
		accountReferenceID = topup.TopupAccount.ReferenceID
	}

	res, err := tx.ExecContext(ctx, `update topup_accounts set username = $1, phone_number = $2, country_code = $3, reference_id = $4 where id = $5`,
		topup.TopupAccount.Username,
		topup.TopupAccount.PhoneNumber,
		topup.TopupAccount.CountryCode,
		accountReferenceID,
		topup.TopupAccountID,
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

	res, err = tx.ExecContext(ctx, `update topup_payment_methods set name = $1, code = $2, provider = $3, fee_flat = $4, fee_percent = $5, reference_id = $6 where id = $7`,
		topup.TopupPaymentMethod.Name,
		topup.TopupPaymentMethod.Code,
		topup.TopupPaymentMethod.Provider,
		topup.TopupPaymentMethod.FeeFlat,
		topup.TopupPaymentMethod.FeePercent,
		topup.TopupPaymentMethod.ReferenceID,
		topup.TopupPaymentMethodID,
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

	res, err = tx.ExecContext(ctx, `update topup_payment set base_amount = $1, fee_amount = $2, deprecated_uniq_amount = $3, total_amount = $4, paid_at = $5, payment_data = $6 where id = $7`,
		topup.TopupPayment.BaseAmount,
		topup.TopupPayment.FeeAmount,
		topup.TopupPayment.DeprecatedUniqAmount,
		topup.TopupPayment.TotalAmount,
		topup.TopupPayment.PaidAt,
		paymentDataJSON,
		topup.TopupPaymentID,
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

	query := `update topup
	set invoice = $1, status = $2, note = $3, topup_account_id = $4, topup_payment_method_id = $5, topup_payment_id = $6, updated_at = now(), version = version + 1
	where id = $7 and version = $8
	returning updated_at, version`

	if err := tx.QueryRowContext(ctx, query,
		topup.Invoice,
		topup.Status,
		topup.Note,
		topup.TopupAccountID,
		topup.TopupPaymentMethodID,
		topup.TopupPaymentID,
		topup.ID,
		topup.Version,
	).Scan(&topup.UpdatedAt, &topup.Version); err != nil {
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

func (m TopupModel) DeleteOneSoft(id int64) error {
	if id < 1 {
		return fmt.Errorf("id is required")
	}

	query := `update topup set is_active = false, updated_at = now(), version = version + 1 where id = $1 and is_active = true`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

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

func (m TopupModel) GetOneByID(id int64) (*Topup, error) {
	if id < 1 {
		return nil, fmt.Errorf("id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `select id, created_at, updated_at, is_active, version, invoice, status::text, logs, note, topup_account_id, topup_payment_method_id, topup_payment_id from topup where id = $1`

	var topup Topup
	if err := m.db.QueryRowContext(ctx, query, id).Scan(
		&topup.ID,
		&topup.CreatedAt,
		&topup.UpdatedAt,
		&topup.IsActive,
		&topup.Version,
		&topup.Invoice,
		&topup.Status,
		pq.Array(&topup.Logs),
		&topup.Note,
		&topup.TopupAccountID,
		&topup.TopupPaymentMethodID,
		&topup.TopupPaymentID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	accountQuery := `select id, username, phone_number, country_code, reference_id from topup_accounts where id = $1`
	var account TopupAccount
	var accountReferenceID sql.NullInt64
	if err := m.db.QueryRowContext(ctx, accountQuery, topup.TopupAccountID).Scan(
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
	topup.TopupAccount = &account

	paymentMethodQuery := `select id, name, provider, code, fee_flat, fee_percent, reference_id from topup_payment_methods where id = $1`
	var paymentMethod TopupPaymentMethod
	if err := m.db.QueryRowContext(ctx, paymentMethodQuery, topup.TopupPaymentMethodID).Scan(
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
	topup.TopupPaymentMethod = &paymentMethod

	paymentQuery := `select id, base_amount, fee_amount, deprecated_uniq_amount, total_amount, paid_at, payment_data from topup_payment where id = $1`
	var payment TopupPayment
	var paymentDataJSON []byte
	if err := m.db.QueryRowContext(ctx, paymentQuery, topup.TopupPaymentID).Scan(
		&payment.ID,
		&payment.BaseAmount,
		&payment.FeeAmount,
		&payment.DeprecatedUniqAmount,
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
	topup.TopupPayment = &payment

	return &topup, nil
}

func (m TopupModel) GetOneOwnByID(id int64, userID int64) (*Topup, error) {
	if id < 1 {
		return nil, fmt.Errorf("id is required")
	}
	if userID < 1 {
		return nil, fmt.Errorf("user id is required")
	}

	topup, err := m.GetOneByID(id)
	if err != nil {
		return nil, err
	}

	if topup.TopupAccount == nil || topup.TopupAccount.ReferenceID != userID {
		return nil, ErrRecordNotFound
	}

	return topup, nil
}

func (m TopupModel) AppendLog(topupID int64, log string) error {
	if topupID < 1 {
		return fmt.Errorf("topup id is required")
	}
	if strings.TrimSpace(log) == "" {
		return fmt.Errorf("log is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `update topup set logs = array_append(logs, $1), updated_at = now() where id = $2`
	_, err := m.db.ExecContext(ctx, query, log, topupID)
	return err
}

func (m TopupModel) RestoreOneSoft(id int64) error {
	if id < 1 {
		return fmt.Errorf("id is required")
	}

	query := `update topup set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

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

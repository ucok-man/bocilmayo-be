package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type PaymentMethodProvider string

const (
	PaymentMethodProviderManual PaymentMethodProvider = "manual"
	PaymentMethodProviderDuitku PaymentMethodProvider = "duitku"
	PaymentMethodProviderOther  PaymentMethodProvider = "other"
)

type PaymentMethod struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name     string                `json:"name"`
	Image    string                `json:"image"`
	Provider PaymentMethodProvider `json:"provider"`
	Code     string                `json:"code"`

	FeeFlat    int     `json:"fee_flat"`
	FeePercent float64 `json:"fee_percent"`

	PaymentMethodCategoryID int64                  `json:"payment_method_category_id"`
	PaymentMethodCategory   *PaymentMethodCategory `json:"payment_method_category,omitempty"`
}

type PaymentMethodModel struct {
	db     *sql.DB
	models *Models
}

func (m PaymentMethodModel) InsertOne(paymentMethod *PaymentMethod) error {
	query := `insert into payment_methods (name, image, provider, code, fee_flat, fee_percent, payment_method_category_id) values ($1, $2, $3, $4, $5, $6, $7) returning id, created_at, updated_at, version`

	args := []any{paymentMethod.Name, paymentMethod.Image, paymentMethod.Provider, paymentMethod.Code, paymentMethod.FeeFlat, paymentMethod.FeePercent, paymentMethod.PaymentMethodCategoryID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&paymentMethod.ID, &paymentMethod.CreatedAt, &paymentMethod.UpdatedAt, &paymentMethod.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m PaymentMethodModel) GetOneByID(id int64) (*PaymentMethod, error) {
	query := `select id, created_at, updated_at, version, is_active, name, image, provider, code, fee_flat, fee_percent, payment_method_category_id 
	from payment_methods 
	where id = $1`

	var paymentMethod PaymentMethod

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&paymentMethod.ID,
		&paymentMethod.CreatedAt,
		&paymentMethod.UpdatedAt,
		&paymentMethod.Version,
		&paymentMethod.IsActive,
		&paymentMethod.Name,
		&paymentMethod.Image,
		&paymentMethod.Provider,
		&paymentMethod.Code,
		&paymentMethod.FeeFlat,
		&paymentMethod.FeePercent,
		&paymentMethod.PaymentMethodCategoryID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &paymentMethod, nil
}

func (m PaymentMethodModel) GetManyByCode(code string) ([]*PaymentMethod, error) {
	query := `select id, created_at, updated_at, version, is_active, name, image, provider, code, fee_flat, fee_percent, payment_method_category_id from payment_methods where code = $1`

	var paymentMethods []*PaymentMethod

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var paymentMethod PaymentMethod
		err := rows.Scan(
			&paymentMethod.ID,
			&paymentMethod.CreatedAt,
			&paymentMethod.UpdatedAt,
			&paymentMethod.Version,
			&paymentMethod.IsActive,
			&paymentMethod.Name,
			&paymentMethod.Image,
			&paymentMethod.Provider,
			&paymentMethod.Code,
			&paymentMethod.FeeFlat,
			&paymentMethod.FeePercent,
			&paymentMethod.PaymentMethodCategoryID,
		)
		if err != nil {
			return nil, err
		}
		paymentMethods = append(paymentMethods, &paymentMethod)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return paymentMethods, nil
}

var GetMany_AllowedPaymentMethodSortFields = map[string]string{
	"created_at":                 "pm.created_at",
	"updated_at":                 "pm.updated_at",
	"name":                       "pm.name",
	"provider":                   "pm.provider",
	"code":                       "pm.code",
	"fee_flat":                   "pm.fee_flat",
	"fee_percent":                "pm.fee_percent",
	"payment_method_category_id": "pm.payment_method_category_id",
}

func (m PaymentMethodModel) GetMany(params QueryOptions) ([]*PaymentMethod, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedPaymentMethodSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"pm.name", "pm.code", "pm.provider"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("pm.is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "payment_method_category_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("pm.payment_method_category_id = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "provider" && filter.Operator == "=" {
			if value, ok := filter.Value.(PaymentMethodProvider); ok {
				where.AddClause(fmt.Sprintf("pm.provider = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf(`
		select count(*)
		from payment_methods pm
		join payment_method_categories pmc on pmc.id = pm.payment_method_category_id
		where %s`, whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select pm.id, pm.created_at, pm.updated_at, pm.is_active, pm.version,
		pm.name, pm.image, pm.provider, pm.code, pm.fee_flat, pm.fee_percent, pm.payment_method_category_id,
		pmc.id, pmc.created_at, pmc.updated_at, pmc.is_active, pmc.version, pmc.name, pmc.description, pmc.sort_order
		from payment_methods pm
		join payment_method_categories pmc on pmc.id = pm.payment_method_category_id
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

	paymentMethods := make([]*PaymentMethod, 0)
	for rows.Next() {
		var paymentMethod PaymentMethod
		var category PaymentMethodCategory

		err := rows.Scan(
			&paymentMethod.ID,
			&paymentMethod.CreatedAt,
			&paymentMethod.UpdatedAt,
			&paymentMethod.IsActive,
			&paymentMethod.Version,
			&paymentMethod.Name,
			&paymentMethod.Image,
			&paymentMethod.Provider,
			&paymentMethod.Code,
			&paymentMethod.FeeFlat,
			&paymentMethod.FeePercent,
			&paymentMethod.PaymentMethodCategoryID,
			&category.ID,
			&category.CreatedAt,
			&category.UpdatedAt,
			&category.IsActive,
			&category.Version,
			&category.Name,
			&category.Description,
			&category.SortOrder,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		paymentMethod.PaymentMethodCategory = &category
		paymentMethods = append(paymentMethods, &paymentMethod)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return paymentMethods, metadata, nil
}

func (m PaymentMethodModel) UpdateOne(paymentMethod *PaymentMethod) error {
	query := `update payment_methods set name = $1, image = $2, provider = $3, code = $4, fee_flat = $5, fee_percent = $6, payment_method_category_id = $7, is_active = $8, updated_at = now(), version = version + 1 where id = $9 and version = $10 returning updated_at, version`

	args := []any{paymentMethod.Name, paymentMethod.Image, paymentMethod.Provider, paymentMethod.Code, paymentMethod.FeeFlat, paymentMethod.FeePercent, paymentMethod.PaymentMethodCategoryID, paymentMethod.IsActive, paymentMethod.ID, paymentMethod.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&paymentMethod.UpdatedAt, &paymentMethod.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m PaymentMethodModel) DeleteOneSoft(id int64) error {
	query := `update payment_methods
	set is_active = false, updated_at = now(), version = version + 1
	where id = $1 and is_active = true`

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

func (m PaymentMethodModel) RestoreOneSoft(id int64) error {
	query := `update payment_methods
	set is_active = true, updated_at = now(), version = version + 1
	where id = $1 and is_active = false`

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

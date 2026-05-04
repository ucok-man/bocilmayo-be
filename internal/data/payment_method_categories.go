package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type PaymentMethodCategory struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`

	PaymentMethods []*PaymentMethod `json:"payment_methods,omitzero"`
}

type PaymentMethodCategoryModel struct {
	db     *sql.DB
	models *Models
}

func (m PaymentMethodCategoryModel) InsertOne(category *PaymentMethodCategory) error {
	query := `insert into payment_method_categories (name, description, sort_order) values ($1, $2, $3) returning id, created_at, updated_at, version`

	args := []any{category.Name, category.Description, category.SortOrder}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt, &category.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m PaymentMethodCategoryModel) GetOneByID(id int64) (*PaymentMethodCategory, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description, sort_order from payment_method_categories where id = $1`

	var category PaymentMethodCategory

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&category.ID,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.Version,
		&category.IsActive,
		&category.Name,
		&category.Description,
		&category.SortOrder,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &category, nil
}

func (m PaymentMethodCategoryModel) GetOneForPaymentMethod(paymentMethodID int64) (*PaymentMethodCategory, error) {
	query := `select pmc.id, pmc.created_at, pmc.updated_at, pmc.version, pmc.is_active, pmc.name, pmc.description, pmc.sort_order from payment_method_categories pmc inner join payment_methods pm on pm.payment_method_category_id = pmc.id where pm.id = $1`

	var category PaymentMethodCategory

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, paymentMethodID).Scan(
		&category.ID,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.Version,
		&category.IsActive,
		&category.Name,
		&category.Description,
		&category.SortOrder,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &category, nil
}

var GetMany_AllowedPaymentMethodCategorySortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
	"sort_order": "sort_order",
}

func (m PaymentMethodCategoryModel) GetMany(params QueryOptions) ([]*PaymentMethodCategory, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedPaymentMethodCategorySortFields, "sort_order", "ASC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"name", "description"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("is_active = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf("select count(*) from payment_method_categories where %s", whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select id, created_at, updated_at, is_active, version, name, description, sort_order
		from payment_method_categories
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

	categories := make([]*PaymentMethodCategory, 0)
	for rows.Next() {
		var category PaymentMethodCategory
		err := rows.Scan(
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

		categories = append(categories, &category)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return categories, metadata, nil
}

func (m PaymentMethodCategoryModel) UpdateOne(category *PaymentMethodCategory) error {
	query := `update payment_method_categories set name = $1, description = $2, sort_order = $3, is_active = $4, updated_at = now(), version = version + 1 where id = $5 and version = $6 returning updated_at, version`

	args := []any{category.Name, category.Description, category.SortOrder, category.IsActive, category.ID, category.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&category.UpdatedAt, &category.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m PaymentMethodCategoryModel) DeleteOneSoft(id int64) error {
	query := `update payment_method_categories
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

func (m PaymentMethodCategoryModel) RestoreOneSoft(id int64) error {
	query := `update payment_method_categories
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

package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type ProductProvider struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name        string `json:"name"`
	Description string `json:"description"`

	Products []*Product `json:"products,omitzero"`
}

type ProductProviderModel struct {
	db     *sql.DB
	models *Models
}

func (m ProductProviderModel) InsertOne(provider *ProductProvider) error {
	query := `insert into product_providers (name, description) values ($1, $2) returning id, created_at, updated_at, version`

	args := []any{provider.Name, provider.Description}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&provider.ID, &provider.CreatedAt, &provider.UpdatedAt, &provider.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m ProductProviderModel) GetOneByID(id int64) (*ProductProvider, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description from product_providers where id = $1`

	var provider ProductProvider

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&provider.ID,
		&provider.CreatedAt,
		&provider.UpdatedAt,
		&provider.Version,
		&provider.IsActive,
		&provider.Name,
		&provider.Description,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &provider, nil
}

func (m ProductProviderModel) GetOneForProduct(productID int64) (*ProductProvider, error) {
	query := `
	select pp.id, pp.created_at, pp.updated_at, pp.version, pp.is_active, pp.name, pp.description
	from product_providers pp
	join products p on p.provider_id = pp.id
	where p.id = $1 and pp.is_active = true`

	var provider ProductProvider

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, productID).Scan(
		&provider.ID,
		&provider.CreatedAt,
		&provider.UpdatedAt,
		&provider.Version,
		&provider.IsActive,
		&provider.Name,
		&provider.Description,
	)
	if err != nil {
		return nil, err
	}

	return &provider, nil
}

var GetMany_AllowedProductProviderSortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
}

func (m ProductProviderModel) GetMany(params QueryOptions) ([]*ProductProvider, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedProductProviderSortFields, "created_at", "DESC")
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

	countQuery := fmt.Sprintf("select count(*) from product_providers where %s", whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select id, created_at, updated_at, is_active, version, name, description
		from product_providers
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

	providers := make([]*ProductProvider, 0)
	for rows.Next() {
		var provider ProductProvider
		err := rows.Scan(
			&provider.ID,
			&provider.CreatedAt,
			&provider.UpdatedAt,
			&provider.IsActive,
			&provider.Version,
			&provider.Name,
			&provider.Description,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		providers = append(providers, &provider)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return providers, metadata, nil
}

func (m ProductProviderModel) UpdateOne(provider *ProductProvider) error {
	query := `update product_providers set name = $1, description = $2, is_active = $3, updated_at = now(), version = version + 1 where id = $4 and version = $5 returning updated_at, version`

	args := []any{provider.Name, provider.Description, provider.IsActive, provider.ID, provider.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&provider.UpdatedAt, &provider.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m ProductProviderModel) DeleteOneSoft(id int64) error {
	query := `update product_providers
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

func (m ProductProviderModel) RestoreOneSoft(id int64) error {
	query := `update product_providers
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

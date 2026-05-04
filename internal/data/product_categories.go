package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type ProductCategory struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name        string `json:"name"`
	Description string `json:"description"`

	Products []*Product `json:"products,omitzero"`
}

type ProductCategoryModel struct {
	db     *sql.DB
	models *Models
}

func (m ProductCategoryModel) InsertOne(category *ProductCategory) error {
	query := `insert into product_categories (name, description) values ($1, $2) returning id, created_at, updated_at, version`

	args := []any{category.Name, category.Description}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt, &category.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m ProductCategoryModel) GetOneByID(id int64) (*ProductCategory, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description from product_categories where id = $1`

	var category ProductCategory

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
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &category, nil
}

func (m ProductCategoryModel) GetOneForProduct(productId int64) (*ProductCategory, error) {
	query := `
	select pc.id, pc.created_at, pc.updated_at, pc.version, pc.is_active, pc.name, pc.description
	from product_categories pc
	join products p on p.product_category_id = pc.id
	where p.id = $1 and pc.is_active = true`

	var category ProductCategory

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, productId).Scan(
		&category.ID,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.Version,
		&category.IsActive,
		&category.Name,
		&category.Description,
	)
	if err != nil {
		return nil, err
	}

	return &category, nil
}

var GetMany_AllowedProductCategorySortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
}

func (m ProductCategoryModel) GetMany(params QueryOptions) ([]*ProductCategory, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedProductCategorySortFields, "created_at", "DESC")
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

	countQuery := fmt.Sprintf("select count(*) from product_categories where %s", whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select id, created_at, updated_at, is_active, version, name, description
		from product_categories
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

	categories := make([]*ProductCategory, 0)
	for rows.Next() {
		var category ProductCategory
		err := rows.Scan(
			&category.ID,
			&category.CreatedAt,
			&category.UpdatedAt,
			&category.IsActive,
			&category.Version,
			&category.Name,
			&category.Description,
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

func (m ProductCategoryModel) UpdateOne(category *ProductCategory) error {
	query := `update product_categories set name = $1, description = $2, is_active = $3, updated_at = now(), version = version + 1 where id = $4 and version = $5 returning updated_at, version`

	args := []any{category.Name, category.Description, category.IsActive, category.ID, category.Version}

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

func (m ProductCategoryModel) DeleteOneSoft(id int64) error {
	query := `update product_categories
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

func (m ProductCategoryModel) RestoreOneSoft(id int64) error {
	query := `update product_categories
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

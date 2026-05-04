package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Product struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name           string           `json:"name"`
	SKU            string           `json:"sku"`
	Icon           string           `json:"icon"`
	PriceNonMember int              `json:"price_non_member"`
	PriceMember    int              `json:"price_member"`
	ProviderID     int64            `json:"provider_id"`
	Provider       *ProductProvider `json:"provider,omitempty"`

	GameID            int64            `json:"game_id"`
	Game              *Game            `json:"game,omitempty"`
	ProductCategoryID int64            `json:"product_category_id"`
	ProductCategory   *ProductCategory `json:"product_category,omitempty"`
}

type ProductModel struct {
	db     *sql.DB
	models *Models
}

func (m ProductModel) InsertOne(product *Product) error {
	query := `insert into products (name, sku, icon, price_non_member, price_member, provider_id, game_id, product_category_id) values ($1, $2, $3, $4, $5, $6, $7, $8) returning id, created_at, updated_at, version`

	args := []any{product.Name, product.SKU, product.Icon, product.PriceNonMember, product.PriceMember, product.ProviderID, product.GameID, product.ProductCategoryID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt, &product.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m ProductModel) GetOneByID(id int64) (*Product, error) {
	query := `select id, created_at, updated_at, version, is_active, name, sku, icon, price_non_member, price_member, provider_id, game_id, product_category_id from products where id = $1`

	var product Product

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&product.ID,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.Version,
		&product.IsActive,
		&product.Name,
		&product.SKU,
		&product.Icon,
		&product.PriceNonMember,
		&product.PriceMember,
		&product.ProviderID,
		&product.GameID,
		&product.ProductCategoryID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &product, nil
}

func (m ProductModel) GetOneBySKU(sku string) (*Product, error) {
	query := `select id, created_at, updated_at, version, is_active, name, sku, icon, price_non_member, price_member, provider_id, game_id, product_category_id from products where sku = $1`

	var product Product

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, sku).Scan(
		&product.ID,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.Version,
		&product.IsActive,
		&product.Name,
		&product.SKU,
		&product.Icon,
		&product.PriceNonMember,
		&product.PriceMember,
		&product.ProviderID,
		&product.GameID,
		&product.ProductCategoryID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &product, nil
}

func (m ProductModel) GetManyForGame(gameId int64) ([]*Product, error) {
	query := `select id, created_at, updated_at, version, is_active, name, sku, icon, price_non_member, price_member, provider_id, game_id, product_category_id from products where game_id = $1 and is_active = true`

	var products []*Product

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, gameId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var product Product
		err := rows.Scan(
			&product.ID,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.Version,
			&product.IsActive,
			&product.Name,
			&product.SKU,
			&product.Icon,
			&product.PriceNonMember,
			&product.PriceMember,
			&product.ProviderID,
			&product.GameID,
			&product.ProductCategoryID,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (m ProductModel) GetManyForProductCategory(categoryId int64) ([]*Product, error) {
	query := `select id, created_at, updated_at, version, is_active, name, sku, icon, price_non_member, price_member, provider_id, game_id, product_category_id from products where product_category_id = $1 and is_active = true`

	var products []*Product

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, categoryId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var product Product
		err := rows.Scan(
			&product.ID,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.Version,
			&product.IsActive,
			&product.Name,
			&product.SKU,
			&product.Icon,
			&product.PriceNonMember,
			&product.PriceMember,
			&product.ProviderID,
			&product.GameID,
			&product.ProductCategoryID,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

var GetMany_AllowedProductSortFields = map[string]string{
	"created_at":          "p.created_at",
	"updated_at":          "p.updated_at",
	"name":                "p.name",
	"sku":                 "p.sku",
	"provider_id":         "p.provider_id",
	"price_non_member":    "p.price_non_member",
	"price_member":        "p.price_member",
	"game_id":             "p.game_id",
	"product_category_id": "p.product_category_id",
}

func (m ProductModel) GetMany(params QueryOptions) ([]*Product, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedProductSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"p.name", "p.sku"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("p.is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "game_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("p.game_id = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "product_category_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("p.product_category_id = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "provider_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("p.provider_id = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf("select count(*) from products p where %s", whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select p.id, p.created_at, p.updated_at, p.version, p.is_active, p.name, p.sku, p.icon, p.price_non_member, p.price_member, p.provider_id, p.game_id, p.product_category_id
		from products p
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

	products := make([]*Product, 0)
	for rows.Next() {
		var product Product
		err := rows.Scan(
			&product.ID,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.Version,
			&product.IsActive,
			&product.Name,
			&product.SKU,
			&product.Icon,
			&product.PriceNonMember,
			&product.PriceMember,
			&product.ProviderID,
			&product.GameID,
			&product.ProductCategoryID,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		products = append(products, &product)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return products, metadata, nil
}

func (m ProductModel) UpdateOne(product *Product) error {
	query := `update products set name = $1, sku = $2, icon = $3, price_non_member = $4, price_member = $5, provider_id = $6, game_id = $7, product_category_id = $8, is_active = $9, updated_at = now(), version = version + 1 where id = $10 and version = $11 returning updated_at, version`

	args := []any{product.Name, product.SKU, product.Icon, product.PriceNonMember, product.PriceMember, product.ProviderID, product.GameID, product.ProductCategoryID, product.IsActive, product.ID, product.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&product.UpdatedAt, &product.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m ProductModel) DeleteOneSoft(id int64) error {
	query := `update products set is_active = false, updated_at = now(), version = version + 1 where id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, query, id)
	return err
}

func (m ProductModel) RestoreOneSoft(id int64) error {
	query := `update products set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`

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

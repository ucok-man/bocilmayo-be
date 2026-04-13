package data

import (
	"context"
	"database/sql"
	"time"
)

type Product struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name           string `json:"name"`
	SKU            string `json:"sku"`
	Icon           string `json:"icon"`
	PriceNonMember int    `json:"price_non_member"`
	PriceMember    int    `json:"price_member"`
	Provider       string `json:"provider"`

	GameID            int64            `json:"game_id"`
	Game              *Game            `json:"game,omitempty"`
	ProductCategoryID int64            `json:"product_category_id"`
	ProductCategory   *ProductCategory `json:"product_category,omitempty"`
}

type ProductModel struct {
	db     *sql.DB
	models *Models
}

func (m ProductModel) GetOneByID(id int64) (*Product, error) {
	query := `select id, created_at, updated_at, version, is_active, name, sku, icon, price_non_member, price_member, provider, game_id, product_category_id from products where id = $1`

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
		&product.Provider,
		&product.GameID,
		&product.ProductCategoryID,
	)
	if err != nil {
		return nil, err
	}

	return &product, nil
}

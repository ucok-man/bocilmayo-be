package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type GameCategory struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`

	Games []*Game `json:"games,omitzero"`
}

type GameCategoryModel struct {
	db     *sql.DB
	models *Models
}

var GetMany_AllowedGameCategorySortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
	"sort_order": "sort_order",
}

func (m GameCategoryModel) InsertOne(category *GameCategory) error {
	query := `insert into game_categories (name, description, sort_order) values ($1, $2, $3) returning id, created_at, updated_at, version`

	args := []any{category.Name, category.Description, category.SortOrder}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt, &category.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m GameCategoryModel) GetOneByID(id int64) (*GameCategory, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description, sort_order from game_categories where id = $1`

	var category GameCategory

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

func (m GameCategoryModel) GetMany(params QueryOptions) ([]*GameCategory, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedGameCategorySortFields, "created_at", "DESC")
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

	baseQuery := fmt.Sprintf(`
	select id, created_at, updated_at, is_active, version, name, description, sort_order
	from game_categories
	where %s
	order by %s %s`, whereClause, sortField, sortDirection)
	query := baseQuery

	var categories []*GameCategory

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dataArgs := args
	if !params.BypassPagination {
		query = fmt.Sprintf(`
		%s
		limit $%d offset $%d`, baseQuery, argPos, argPos+1)
		dataArgs = append(dataArgs, pageSize, (page-1)*pageSize)
	}
	rows, err := m.db.QueryContext(ctx, query, dataArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var category GameCategory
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
			return nil, err
		}
		categories = append(categories, &category)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

func (m GameCategoryModel) GetManyForGame(gameId int64) ([]*GameCategory, error) {
	query := `
	select gc.id, gc.created_at, gc.updated_at, gc.is_active, gc.version, gc.name, gc.description, gc.sort_order
	from game_categories gc
	join game_category_mappings gcm on gcm.category_id = gc.id
	where gcm.game_id = $1 and gc.is_active = true`

	var categories []*GameCategory

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, gameId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var category GameCategory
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
			return nil, err
		}
		categories = append(categories, &category)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

func (m GameCategoryModel) AssignManyForGame(gameID int64, categoryIds []int64) error {
	query := `insert into game_category_mappings (game_id, category_id) values ($1, $2)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	for _, categoryID := range categoryIds {
		_, err := tx.ExecContext(ctx, query, gameID, categoryID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m GameCategoryModel) ReplaceManyForGame(gameID int64, categoryIds []int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `delete from game_category_mappings where game_id = $1`, gameID); err != nil {
		tx.Rollback()
		return err
	}

	if len(categoryIds) == 0 {
		return tx.Commit()
	}

	query := `insert into game_category_mappings (game_id, category_id) values ($1, $2)`
	for _, categoryID := range categoryIds {
		if _, err := tx.ExecContext(ctx, query, gameID, categoryID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m GameCategoryModel) UpdateOne(category *GameCategory) error {
	query := `update game_categories set name = $1, description = $2, sort_order = $3, is_active = $4, updated_at = now(), version = version + 1 where id = $5 and version = $6 returning updated_at, version`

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

func (m GameCategoryModel) DeleteOneSoft(id int64) error {
	query := `update game_categories set is_active = false, updated_at = now(), version = version + 1 where id = $1 and is_active = true`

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

func (m GameCategoryModel) RestoreOneSoft(id int64) error {
	query := `update game_categories set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`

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

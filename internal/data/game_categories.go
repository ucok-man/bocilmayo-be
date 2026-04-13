package data

import (
	"context"
	"database/sql"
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

	Games []*Game `json:"games,omitzero"`
}

type GameCategoryModel struct {
	db     *sql.DB
	models *Models
}

func (m GameCategoryModel) InsertOne(category *GameCategory) error {
	query := `insert into game_categories (name, description) values ($1, $2) returning id, created_at, updated_at, version`

	args := []any{category.Name, category.Description}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt, &category.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m GameCategoryModel) GetManyForGame(gameId int64) ([]*GameCategory, error) {
	query := `
	select gc.id, gc.created_at, gc.updated_at, gc.is_active, gc.version, gc.name, gc.description
	from game_categories gc
	join game_category_mappings gcm on gcm.category_id = gc.id
	where gcm.game_id = $1`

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

func (m GameCategoryModel) AssignManyForGame(gameID int64, categories []*GameCategory) error {
	query := `insert into game_category_mappings (game_id, category_id) values ($1, $2)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	for _, category := range categories {
		if category == nil {
			continue
		}
		_, err := tx.ExecContext(ctx, query, gameID, category.ID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m GameCategoryModel) ReplaceManyForGame(gameID int64, categories []*GameCategory) error {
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

	if len(categories) == 0 {
		return tx.Commit()
	}

	query := `insert into game_category_mappings (game_id, category_id) values ($1, $2)`
	for _, category := range categories {
		if category == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, gameID, category.ID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

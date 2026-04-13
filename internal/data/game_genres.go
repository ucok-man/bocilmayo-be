package data

import (
	"context"
	"database/sql"
	"time"
)

type GameGenre struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Name        string `json:"name"`
	Description string `json:"description"`

	Games []*Game `json:"games,omitzero"`
}

type GameGenreModel struct {
	db     *sql.DB
	models *Models
}

func (m GameGenreModel) InsertOne(genre *GameGenre) error {
	query := `insert into game_genres (name, description) values ($1, $2) returning id, created_at, updated_at, version`

	args := []any{genre.Name, genre.Description}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&genre.ID, &genre.CreatedAt, &genre.UpdatedAt, &genre.Version)
	if err != nil {
		return err
	}

	return nil
}

func (m GameGenreModel) GetManyForGame(gameId int64) ([]*GameGenre, error) {
	query := `
	select gg.id, gg.created_at, gg.updated_at, gg.is_active, gg.version, gg.name, gg.description
	from game_genres gg
	join game_genre_mappings ggm on ggm.genre_id = gg.id
	where ggm.game_id = $1`

	var genres []*GameGenre

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, gameId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var genre GameGenre
		err := rows.Scan(
			&genre.ID,
			&genre.CreatedAt,
			&genre.UpdatedAt,
			&genre.IsActive,
			&genre.Version,
			&genre.Name,
			&genre.Description,
		)
		if err != nil {
			return nil, err
		}
		genres = append(genres, &genre)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return genres, nil
}

func (m GameGenreModel) AssignManyForGame(gameID int64, genres []*GameGenre) error {
	query := `insert into game_genre_mappings (game_id, genre_id) values ($1, $2)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	for _, genre := range genres {
		if genre == nil {
			continue
		}
		_, err := tx.ExecContext(ctx, query, gameID, genre.ID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m GameGenreModel) ReplaceManyForGame(gameID int64, genres []*GameGenre) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `delete from game_genre_mappings where game_id = $1`, gameID); err != nil {
		tx.Rollback()
		return err
	}

	if len(genres) == 0 {
		return tx.Commit()
	}

	query := `insert into game_genre_mappings (game_id, genre_id) values ($1, $2)`
	for _, genre := range genres {
		if genre == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, gameID, genre.ID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

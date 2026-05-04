package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

var GetMany_AllowedGameGenreSortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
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
	where ggm.game_id = $1 and gg.is_active = true`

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

func (m GameGenreModel) GetMany(params QueryOptions) ([]*GameGenre, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedGameGenreSortFields, "created_at", "DESC")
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
	select id, created_at, updated_at, is_active, version, name, description
	from game_genres
	where %s
	order by %s %s`, whereClause, sortField, sortDirection)
	query := baseQuery

	var genres []*GameGenre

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

func (m GameGenreModel) GetOneByID(id int64) (*GameGenre, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description from game_genres where id = $1`

	var genre GameGenre

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&genre.ID,
		&genre.CreatedAt,
		&genre.UpdatedAt,
		&genre.Version,
		&genre.IsActive,
		&genre.Name,
		&genre.Description,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &genre, nil
}

func (m GameGenreModel) AssignManyForGame(gameID int64, genreIds []int64) error {
	query := `insert into game_genre_mappings (game_id, genre_id) values ($1, $2)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	for _, genreID := range genreIds {
		_, err := tx.ExecContext(ctx, query, gameID, genreID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m GameGenreModel) ReplaceManyForGame(gameID int64, genreIds []int64) error {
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

	if len(genreIds) == 0 {
		return tx.Commit()
	}

	query := `insert into game_genre_mappings (game_id, genre_id) values ($1, $2)`
	for _, genreID := range genreIds {
		if _, err := tx.ExecContext(ctx, query, gameID, genreID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m GameGenreModel) UpdateOne(genre *GameGenre) error {
	query := `update game_genres set name = $1, description = $2, is_active = $3, updated_at = now(), version = version + 1 where id = $4 and version = $5 returning updated_at, version`

	args := []any{genre.Name, genre.Description, genre.IsActive, genre.ID, genre.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&genre.UpdatedAt, &genre.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m GameGenreModel) DeleteOneSoft(id int64) error {
	query := `update game_genres set is_active = false, updated_at = now(), version = version + 1 where id = $1 and is_active = true`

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

func (m GameGenreModel) RestoreOneSoft(id int64) error {
	query := `update game_genres set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`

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

package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Banner struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`

	Title    string `json:"title"`
	ImageURL string `json:"image_url"`
}

type BannerModel struct {
	db     *sql.DB
	models *Models
}

func (m BannerModel) InsertOne(banner *Banner) error {
	query := `insert into banners (title, image_url) values ($1, $2) returning id, created_at, updated_at, is_active`

	args := []any{banner.Title, banner.ImageURL}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(
		&banner.ID,
		&banner.CreatedAt,
		&banner.UpdatedAt,
		&banner.IsActive,
	)
	if err != nil {
		return err
	}

	return nil
}

func (m BannerModel) GetOneByID(id int64) (*Banner, error) {
	query := `select id, created_at, updated_at, is_active, title, image_url from banners where id = $1`

	var banner Banner

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&banner.ID,
		&banner.CreatedAt,
		&banner.UpdatedAt,
		&banner.IsActive,
		&banner.Title,
		&banner.ImageURL,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &banner, nil
}

var GetMany_AllowedBannerSortFields = map[string]string{
	"created_at": "b.created_at",
	"updated_at": "b.updated_at",
	"title":      "b.title",
}

func (m BannerModel) GetMany(params QueryOptions) ([]*Banner, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedBannerSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"b.title"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("b.is_active = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf(`select count(*) from banners b where %s`, whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select b.id, b.created_at, b.updated_at, b.is_active, b.title, b.image_url
		from banners b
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

	banners := make([]*Banner, 0)
	for rows.Next() {
		var banner Banner

		err := rows.Scan(
			&banner.ID,
			&banner.CreatedAt,
			&banner.UpdatedAt,
			&banner.IsActive,
			&banner.Title,
			&banner.ImageURL,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		banners = append(banners, &banner)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return banners, metadata, nil
}

func (m BannerModel) UpdateOne(banner *Banner) error {
	query := `update banners set title = $1, image_url = $2, is_active = $3, updated_at = now() where id = $4 returning updated_at, is_active`

	args := []any{banner.Title, banner.ImageURL, banner.IsActive, banner.ID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&banner.UpdatedAt, &banner.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrRecordNotFound
		}
		return err
	}

	return nil
}

func (m BannerModel) DeleteOneSoft(id int64) error {
	query := `update banners set is_active = false, updated_at = now() where id = $1 and is_active = true`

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

func (m BannerModel) RestoreOneSoft(id int64) error {
	query := `update banners set is_active = true, updated_at = now() where id = $1 and is_active = false`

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

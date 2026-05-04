package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type FAQ struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
	IsActive  bool      `json:"is_active"`

	Question  string `json:"question"`
	Answer    string `json:"answer"`
	SortOrder string `json:"sort_order"`

	CategoryID *int64       `json:"category_id"`
	Category   *FAQCategory `json:"category,omitempty"`
}

type FAQCategory struct {
	ID          int64     `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Version     int       `json:"version"`
	IsActive    bool      `json:"is_active"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SortOrder   string    `json:"sort_order"`
}

var GetMany_AllowedFAQSortFields = map[string]string{
	"created_at": "f.created_at",
	"updated_at": "f.updated_at",
	"question":   "f.question",
	"sort_order": "case when f.sort_order ~ '^[0-9]+$' then f.sort_order::bigint else 0 end",
}

var GetMany_AllowedFAQCategorySortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
	"sort_order": "case when sort_order ~ '^[0-9]+$' then sort_order::bigint else 0 end",
}

type FAQModel struct {
	db     *sql.DB
	models *Models
}

func (m FAQModel) InsertOne(faq *FAQ) error {
	query := `insert into faqs (question, answer, sort_order, category_id, is_active) values ($1, $2, $3, $4, $5) returning id, created_at, updated_at, version, is_active`

	args := []any{faq.Question, faq.Answer, faq.SortOrder, faq.CategoryID, faq.IsActive}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(
		&faq.ID,
		&faq.CreatedAt,
		&faq.UpdatedAt,
		&faq.Version,
		&faq.IsActive,
	)
	if err != nil {
		return err
	}

	return nil
}

func (m FAQModel) GetOneByID(id int64) (*FAQ, error) {
	query := `
	select f.id, f.created_at, f.updated_at, f.is_active, f.version,
	f.question, f.answer, f.sort_order, f.category_id,
	c.id, c.created_at, c.updated_at, c.is_active, c.version, c.name, c.description, c.sort_order
	from faqs f
	left join faq_categories c on c.id = f.category_id
	where f.id = $1`

	var faq FAQ
	var category FAQCategory
	var categoryID sql.NullInt64
	var categoryExists sql.NullInt64
	var categoryCreatedAt sql.NullTime
	var categoryUpdatedAt sql.NullTime
	var categoryIsActive sql.NullBool
	var categoryVersion sql.NullInt64
	var categoryName sql.NullString
	var categoryDescription sql.NullString
	var categorySortOrder sql.NullString
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&faq.ID, &faq.CreatedAt, &faq.UpdatedAt, &faq.IsActive, &faq.Version,
		&faq.Question, &faq.Answer, &faq.SortOrder, &categoryID,
		&categoryExists, &categoryCreatedAt, &categoryUpdatedAt, &categoryIsActive, &categoryVersion, &categoryName, &categoryDescription, &categorySortOrder,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	if categoryID.Valid {
		faq.CategoryID = &categoryID.Int64
	}
	if categoryExists.Valid {
		category.ID = categoryExists.Int64
		if categoryCreatedAt.Valid {
			category.CreatedAt = categoryCreatedAt.Time
		}
		if categoryUpdatedAt.Valid {
			category.UpdatedAt = categoryUpdatedAt.Time
		}
		if categoryIsActive.Valid {
			category.IsActive = categoryIsActive.Bool
		}
		if categoryVersion.Valid {
			category.Version = int(categoryVersion.Int64)
		}
		category.Name = nullableString(categoryName)
		category.Description = nullableString(categoryDescription)
		category.SortOrder = nullableString(categorySortOrder)
		faq.Category = &category
	}

	return &faq, nil
}

func (m FAQModel) GetMany(params QueryOptions) ([]*FAQ, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedFAQSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"f.question", "f.answer"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "category_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(fmt.Sprintf("f.category_id = $%d", where.NextArgPos()), value)
			}
		}
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("f.is_active = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	countQuery := fmt.Sprintf(`
		select count(*)
		from faqs f
		where %s`, whereClause)

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select f.id, f.created_at, f.updated_at, f.is_active, f.version,
		f.question, f.answer, f.sort_order, f.category_id,
		c.id, c.created_at, c.updated_at, c.is_active, c.version, c.name, c.description, c.sort_order
		from faqs f
		left join faq_categories c on c.id = f.category_id
		where %s
		order by %s %s, f.id ASC`, whereClause, sortField, sortDirection)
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

	var faqs []*FAQ

	for rows.Next() {
		var faq FAQ
		var category FAQCategory
		var categoryID sql.NullInt64
		var categoryExists sql.NullInt64
		var categoryCreatedAt sql.NullTime
		var categoryUpdatedAt sql.NullTime
		var categoryIsActive sql.NullBool
		var categoryVersion sql.NullInt64
		var categoryName sql.NullString
		var categoryDescription sql.NullString
		var categorySortOrder sql.NullString
		err := rows.Scan(
			&faq.ID, &faq.CreatedAt, &faq.UpdatedAt, &faq.IsActive, &faq.Version,
			&faq.Question, &faq.Answer, &faq.SortOrder, &categoryID,
			&categoryExists, &categoryCreatedAt, &categoryUpdatedAt, &categoryIsActive, &categoryVersion, &categoryName, &categoryDescription, &categorySortOrder,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		if categoryID.Valid {
			faq.CategoryID = &categoryID.Int64
		}
		if categoryExists.Valid {
			category.ID = categoryExists.Int64
			if categoryCreatedAt.Valid {
				category.CreatedAt = categoryCreatedAt.Time
			}
			if categoryUpdatedAt.Valid {
				category.UpdatedAt = categoryUpdatedAt.Time
			}
			if categoryIsActive.Valid {
				category.IsActive = categoryIsActive.Bool
			}
			if categoryVersion.Valid {
				category.Version = int(categoryVersion.Int64)
			}
			category.Name = nullableString(categoryName)
			category.Description = nullableString(categoryDescription)
			category.SortOrder = nullableString(categorySortOrder)
			faq.Category = &category
		}

		faqs = append(faqs, &faq)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return faqs, metadata, nil
}

func (m FAQModel) UpdateOne(faq *FAQ) error {
	query := `
	update faqs
	set question = $1, answer = $2, sort_order = $3, category_id = $4, version = version + 1, updated_at = now()
	where id = $5 and version = $6
	returning version, updated_at`

	args := []any{faq.Question, faq.Answer, faq.SortOrder, faq.CategoryID, faq.ID, faq.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&faq.Version, &faq.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m FAQModel) DeleteOneSoft(id int64) error {
	query := `update faqs set is_active = false, updated_at = now(), version = version + 1 where id = $1 and is_active = true`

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

func (m FAQModel) RestoreOneSoft(id int64) error {
	query := `update faqs set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`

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

type FAQCategoryModel struct {
	db     *sql.DB
	models *Models
}

func (m FAQCategoryModel) InsertOne(category *FAQCategory) error {
	query := `insert into faq_categories (name, description, sort_order, is_active) values ($1, $2, $3, $4) returning id, created_at, updated_at, version, is_active`

	args := []any{category.Name, category.Description, category.SortOrder, category.IsActive}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(
		&category.ID,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.Version,
		&category.IsActive,
	)
	if err != nil {
		return err
	}

	return nil
}

func (m FAQCategoryModel) GetOneByID(id int64) (*FAQCategory, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description, sort_order from faq_categories where id = $1`

	var category FAQCategory
	var description sql.NullString

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&category.ID,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.Version,
		&category.IsActive,
		&category.Name,
		&description,
		&category.SortOrder,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	category.Description = nullableString(description)

	return &category, nil
}

func (m FAQCategoryModel) GetMany(params QueryOptions) ([]*FAQCategory, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedFAQCategorySortFields, "sort_order", "ASC")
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

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	countQuery := fmt.Sprintf(`
		select count(*)
		from faq_categories
		where %s`, whereClause)

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select id, created_at, updated_at, is_active, version, name, description, sort_order
		from faq_categories
		where %s
		order by %s %s, id ASC`, whereClause, sortField, sortDirection)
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

	categories := make([]*FAQCategory, 0)
	for rows.Next() {
		var category FAQCategory
		var description sql.NullString

		err := rows.Scan(
			&category.ID,
			&category.CreatedAt,
			&category.UpdatedAt,
			&category.IsActive,
			&category.Version,
			&category.Name,
			&description,
			&category.SortOrder,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		category.Description = nullableString(description)
		categories = append(categories, &category)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return categories, metadata, nil
}

func (m FAQCategoryModel) UpdateOne(category *FAQCategory) error {
	query := `
	update faq_categories
	set name = $1, description = $2, sort_order = $3, is_active = $4, updated_at = now(), version = version + 1
	where id = $5 and version = $6
	returning updated_at, version`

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

func (m FAQCategoryModel) DeleteOneSoft(id int64) error {
	query := `update faq_categories set is_active = false, updated_at = now(), version = version + 1 where id = $1 and is_active = true`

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

func (m FAQCategoryModel) RestoreOneSoft(id int64) error {
	query := `update faq_categories set is_active = true, updated_at = now(), version = version + 1 where id = $1 and is_active = false`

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

func nullableString(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

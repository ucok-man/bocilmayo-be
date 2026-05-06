package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx"
)

type TargetFieldType string

const (
	TargetFieldTypeInput  TargetFieldType = "input"
	TargetFieldTypeSelect TargetFieldType = "select"
)

type TargetFieldValidationKey string
type TargetFieldValidationFn func(value string, label string) (bool, error)

const (
	TargetFieldValidationNumberOnly   TargetFieldValidationKey = "number_only"
	TargetFieldValidationTextOnly     TargetFieldValidationKey = "text_only"
	TargetFieldValidationAlphanumeric TargetFieldValidationKey = "alphanumeric"
)

var TargetFieldValidations = map[TargetFieldValidationKey]TargetFieldValidationFn{
	TargetFieldValidationNumberOnly: func(value string, label string) (bool, error) {
		for _, r := range value {
			if r < '0' || r > '9' {
				return false, fmt.Errorf("%s harus berupa angka", label)
			}
		}
		return true, nil
	},
	TargetFieldValidationTextOnly: func(value string, label string) (bool, error) {
		for _, r := range value {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != ' ' {
				return false, fmt.Errorf("%s memiliki format teks yang tidak valid", label)
			}
		}
		return true, nil
	},
	TargetFieldValidationAlphanumeric: func(value string, label string) (bool, error) {
		for _, r := range value {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != ' ' {
				return false, fmt.Errorf("%s memiliki format alfanumerik yang tidak valid", label)
			}
		}
		return true, nil
	},
}

type TargetField struct {
	ID            string                     `json:"id"` // This is unique uuid v4, genrated from our systems.
	Type          TargetFieldType            `json:"type"`
	Label         string                     `json:"label"`
	Instruction   string                     `json:"instruction"`
	Sparator      string                     `json:"separator,omitempty"`
	Validations   []TargetFieldValidationKey `json:"validations"`
	SelectOptions []struct {
		Value string `json:"value"`
		Label string `json:"label"`
	} `json:"select_options,omitempty"` // diisi hanya jika type adalah select

	UserValue string `json:"user_value,omitempty"`
}

type CrossTargetFieldValidationKey string
type CrossTargetFieldValidationFn func(params ...string) (bool, error)

const (
	CrossTargetFieldValidationMobileLegendsAccount CrossTargetFieldValidationKey = "mobile_legends_account"
)

var CrossTargetFieldValidations = map[CrossTargetFieldValidationKey]CrossTargetFieldValidationFn{
	CrossTargetFieldValidationMobileLegendsAccount: func(params ...string) (bool, error) {
		if len(params) != 2 {
			return false, fmt.Errorf("invalid number of parameters for mobile_legends_account validation")
		}
		idAcc := params[0]
		idRegion := params[1]

		if strings.TrimSpace(idAcc) == "" || strings.TrimSpace(idRegion) == "" {
			return false, fmt.Errorf("id_acc and id_region must be provided for mobile_legends_account validation")
		}

		url := fmt.Sprintf("https://mlbb-api.isan.eu.org/find?id=%s&zone=%s", idAcc, idRegion)
		client := &http.Client{Timeout: 5 * time.Second}
		request, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return false, fmt.Errorf("gagal membuat request validasi mobile legends")
		}

		response, err := client.Do(request)
		if err != nil {
			return false, fmt.Errorf("gagal menghubungi layanan validasi mobile legends")
		}
		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {
			return false, fmt.Errorf("gagal memvalidasi akun mobile legends")
		}

		body, err := io.ReadAll(response.Body)
		if err != nil {
			return false, fmt.Errorf("gagal membaca response validasi mobile legends")
		}

		var apiResponse struct {
			Success        bool   `json:"success"`
			Message        string `json:"message"`
			ID             int64  `json:"id"`
			Zone           int64  `json:"zone"`
			Name           string `json:"name"`
			CountryCode    string `json:"countryCode"`
			CountryName    string `json:"countryName"`
			ProcessingTime int    `json:"processingTime"`
		}
		if err := json.Unmarshal(body, &apiResponse); err != nil {
			return false, fmt.Errorf("gagal memproses response validasi mobile legends")
		}

		if !apiResponse.Success {
			message := strings.TrimSpace(apiResponse.Message)
			if strings.EqualFold(message, "Not found") {
				return false, fmt.Errorf("akun mobile legends tidak ditemukan")
			}
			return false, fmt.Errorf("%s", message)
		}

		return true, nil
	},
}

type CrossTargetField struct {
	ID             string                        `json:"id"` // This is unique uuid v4, generated from our systems.
	Description    string                        `json:"description"`
	Validation     CrossTargetFieldValidationKey `json:"validation"`
	TargetFieldIds []string                      `json:"target_field_id"`
	Values         []string                      `json:"value"` // Filled after mapping user values, used as params for validations.
}

type Game struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
	IsActive  bool      `json:"is_active"`

	Name              string              `json:"name"`
	Slug              string              `json:"slug"`
	Provider          string              `json:"provider"`
	Description       string              `json:"description"`
	ImageLogo         string              `json:"image_logo"`
	ImageBackground   string              `json:"image_background"`
	ViewsCount        int64               `json:"views_count"`
	OrdersCount       int64               `json:"orders_count"`
	TargetFields      []*TargetField      `json:"target_fields"`
	CrossTargetFields []*CrossTargetField `json:"cross_target_fields,omitempty"`

	GameCategories []*GameCategory `json:"game_categories,omitzero"`
	GameGenres     []*GameGenre    `json:"game_genres,omitzero"`
	Products       []*Product      `json:"products,omitzero"`
}

type GameModels struct {
	db     *sql.DB
	models *Models
}

func (m GameModels) InsertOne(game *Game) error {
	targetFields, err := json.Marshal(game.TargetFields)
	if err != nil {
		return err
	}

	crossTargetFields := game.CrossTargetFields
	if crossTargetFields == nil {
		crossTargetFields = []*CrossTargetField{}
	}

	crossTargetFieldsJSON, err := json.Marshal(crossTargetFields)
	if err != nil {
		return err
	}

	query := `
		insert into games (name, slug, provider, description, image_logo, image_background, target_fields, cross_target_fields)
		values ($1, $2, $3, $4, $5, $6, $7, $8)
		returning id, created_at, updated_at, is_active, version`

	args := []any{game.Name, game.Slug, game.Provider, game.Description, game.ImageLogo, game.ImageBackground, targetFields, crossTargetFieldsJSON}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = m.db.QueryRowContext(ctx, query, args...).Scan(
		&game.ID, &game.CreatedAt, &game.UpdatedAt, &game.IsActive, &game.Version,
	)
	if err != nil {
		if pgErr, ok := err.(pgx.PgError); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "games_slug_key":
				return ErrDuplicateGameSlug
			default:
				return err
			}
		}
	}

	return nil
}

func (m GameModels) GetOneByID(id int64) (*Game, error) {
	query := `
		select id, created_at, updated_at, is_active, version,
		name, slug, provider, description, image_logo, image_background, views_count, orders_count, target_fields, cross_target_fields
		from games
		where id = $1`

	var game Game
	var targetFieldsRaw []byte
	var crossTargetFieldsRaw []byte

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&game.ID,
		&game.CreatedAt,
		&game.UpdatedAt,
		&game.IsActive,
		&game.Version,
		&game.Name,
		&game.Slug,
		&game.Provider,
		&game.Description,
		&game.ImageLogo,
		&game.ImageBackground,
		&game.ViewsCount,
		&game.OrdersCount,
		&targetFieldsRaw,
		&crossTargetFieldsRaw,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(targetFieldsRaw, &game.TargetFields); err != nil {
		return nil, err
	}

	if len(crossTargetFieldsRaw) > 0 {
		var crossTargetFields []*CrossTargetField
		if err := json.Unmarshal(crossTargetFieldsRaw, &crossTargetFields); err != nil {
			return nil, err
		}
		game.CrossTargetFields = crossTargetFields
	}

	return &game, nil
}

var GetMany_AllowedSortFields = map[string]string{
	"created_at":   "created_at",
	"updated_at":   "updated_at",
	"name":         "name",
	"provider":     "provider",
	"views_count":  "views_count",
	"orders_count": "orders_count",
}

func (m GameModels) GetMany(params QueryOptions) ([]*Game, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"name", "provider", "slug", "description"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "game_category_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(
					fmt.Sprintf("exists (select 1 from game_category_mappings gcm where gcm.game_id = games.id and gcm.category_id = $%d)", where.NextArgPos()),
					value,
				)
			}
		}

		if filter.Field == "game_genre_id" && filter.Operator == "=" {
			if value, ok := filter.Value.(int64); ok {
				where.AddClause(
					fmt.Sprintf("exists (select 1 from game_genre_mappings ggm where ggm.game_id = games.id and ggm.genre_id = $%d)", where.NextArgPos()),
					value,
				)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf("select count(*) from games where %s", whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select id, created_at, updated_at, is_active, version,
		name, slug, provider, description, image_logo, image_background, views_count, orders_count, target_fields, cross_target_fields
		from games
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

	games := make([]*Game, 0)
	for rows.Next() {
		var game Game
		var targetFieldsRaw []byte
		var crossTargetFieldsRaw []byte

		err := rows.Scan(
			&game.ID,
			&game.CreatedAt,
			&game.UpdatedAt,
			&game.IsActive,
			&game.Version,
			&game.Name,
			&game.Slug,
			&game.Provider,
			&game.Description,
			&game.ImageLogo,
			&game.ImageBackground,
			&game.ViewsCount,
			&game.OrdersCount,
			&targetFieldsRaw,
			&crossTargetFieldsRaw,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		if err := json.Unmarshal(targetFieldsRaw, &game.TargetFields); err != nil {
			return nil, Metadata{}, err
		}

		if len(crossTargetFieldsRaw) > 0 {
			var crossTargetFields []*CrossTargetField
			if err := json.Unmarshal(crossTargetFieldsRaw, &crossTargetFields); err != nil {
				return nil, Metadata{}, err
			}
			game.CrossTargetFields = crossTargetFields
		}

		games = append(games, &game)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return games, metadata, nil
}

func (m GameModels) GetManyForGameCategory(gameCategoryID int64) ([]*Game, error) {
	query := `
	select g.id, g.created_at, g.updated_at, g.is_active, g.version, g.name, g.slug, g.provider, g.description, g.image_logo, g.image_background, g.views_count, g.orders_count, g.target_fields, g.cross_target_fields
 	from games g
 	join game_category_mappings gcm on gcm.game_id = g.id
	where gcm.category_id = $1 and g.is_active = true`

	var games []*Game

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, gameCategoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var game Game
		var targetFieldsRaw []byte
		var crossTargetFieldsRaw []byte

		err := rows.Scan(
			&game.ID,
			&game.CreatedAt,
			&game.UpdatedAt,
			&game.IsActive,
			&game.Version,
			&game.Name,
			&game.Slug,
			&game.Provider,
			&game.Description,
			&game.ImageLogo,
			&game.ImageBackground,
			&game.ViewsCount,
			&game.OrdersCount,
			&targetFieldsRaw,
			&crossTargetFieldsRaw,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(targetFieldsRaw, &game.TargetFields); err != nil {
			return nil, err
		}

		if len(crossTargetFieldsRaw) > 0 {
			var crossTargetFields []*CrossTargetField
			if err := json.Unmarshal(crossTargetFieldsRaw, &crossTargetFields); err != nil {
				return nil, err
			}
			game.CrossTargetFields = crossTargetFields
		}

		games = append(games, &game)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return games, nil
}

func (m GameModels) GetManyForGameGenre(gameGenreID int64) ([]*Game, error) {
	query := `
	select g.id, g.created_at, g.updated_at, g.is_active, g.version, g.name, g.slug, g.provider, g.description, g.image_logo, g.image_background, g.views_count, g.orders_count, g.target_fields, g.cross_target_fields
 	from games g
 	join game_genre_mappings ggm on ggm.game_id = g.id
	where ggm.genre_id = $1 and g.is_active = true`

	var games []*Game

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, gameGenreID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var game Game
		var targetFieldsRaw []byte
		var crossTargetFieldsRaw []byte

		err := rows.Scan(
			&game.ID,
			&game.CreatedAt,
			&game.UpdatedAt,
			&game.IsActive,
			&game.Version,
			&game.Name,
			&game.Slug,
			&game.Provider,
			&game.Description,
			&game.ImageLogo,
			&game.ImageBackground,
			&game.ViewsCount,
			&game.OrdersCount,
			&targetFieldsRaw,
			&crossTargetFieldsRaw,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(targetFieldsRaw, &game.TargetFields); err != nil {
			return nil, err
		}

		if len(crossTargetFieldsRaw) > 0 {
			var crossTargetFields []*CrossTargetField
			if err := json.Unmarshal(crossTargetFieldsRaw, &crossTargetFields); err != nil {
				return nil, err
			}
			game.CrossTargetFields = crossTargetFields
		}

		games = append(games, &game)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return games, nil
}

func (m GameModels) GetOneForProduct(productID int64) (*Game, error) {
	query := `
	select g.id, g.created_at, g.updated_at, g.is_active, g.version, g.name, g.slug, g.provider, g.description, g.image_logo, g.image_background, g.views_count, g.orders_count, g.target_fields, g.cross_target_fields
 	from games g
 	join products p on p.game_id = g.id
	where p.id = $1 and g.is_active = true`

	var game Game
	var targetFieldsRaw []byte
	var crossTargetFieldsRaw []byte

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, productID).Scan(
		&game.ID,
		&game.CreatedAt,
		&game.UpdatedAt,
		&game.IsActive,
		&game.Version,
		&game.Name,
		&game.Slug,
		&game.Provider,
		&game.Description,
		&game.ImageLogo,
		&game.ImageBackground,
		&game.ViewsCount,
		&game.OrdersCount,
		&targetFieldsRaw,
		&crossTargetFieldsRaw,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(targetFieldsRaw, &game.TargetFields); err != nil {
		return nil, err
	}

	if len(crossTargetFieldsRaw) > 0 {
		var crossTargetFields []*CrossTargetField
		if err := json.Unmarshal(crossTargetFieldsRaw, &crossTargetFields); err != nil {
			return nil, err
		}
		game.CrossTargetFields = crossTargetFields
	}

	return &game, nil
}

func (m GameModels) UpdateOne(game *Game) error {
	targetFields, err := json.Marshal(game.TargetFields)
	if err != nil {
		return err
	}

	crossTargetFields := game.CrossTargetFields
	if crossTargetFields == nil {
		crossTargetFields = []*CrossTargetField{}
	}

	crossTargetFieldsJSON, err := json.Marshal(crossTargetFields)
	if err != nil {
		return err
	}

	query := `update games
	set name = $1,
		slug = $2,
		provider = $3,
		description = $4,
		image_logo = $5,
		image_background = $6,
		target_fields = $7,
		cross_target_fields = $8,
		updated_at = now(),
		version = version + 1
	where id = $9 and version = $10
	returning updated_at, version`

	args := []any{game.Name, game.Slug, game.Provider, game.Description, game.ImageLogo, game.ImageBackground, targetFields, crossTargetFieldsJSON, game.ID, game.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = m.db.QueryRowContext(ctx, query, args...).Scan(&game.UpdatedAt, &game.Version)
	if err != nil {
		if pgErr, ok := err.(pgx.PgError); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "games_slug_key":
				return ErrDuplicateGameSlug
			}
		}
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m GameModels) DeleteOneSoft(id int64) error {
	query := `update games 
	set 
		is_active = false, 
		updated_at = now(), 
		version = version + 1 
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

func (m GameModels) RestoreOneSoft(id int64) error {
	query := `update games
	set
		is_active = true,
		updated_at = now(),
		version = version + 1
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

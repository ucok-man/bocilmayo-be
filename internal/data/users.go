package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

var AnonymousUser = &User{}

type User struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
	Version   int       `json:"version"`

	Username    string   `json:"username"`
	Image       string   `json:"image"`
	Password    password `json:"-"`
	PhoneNumber string   `json:"phone_number"`
	CountryCode string   `json:"country_code"`
	Verified    bool     `json:"verified"`
	Balance     int64    `json:"balance"`

	Roles []*Role `json:"roles,omitzero"`
}

func (u *User) IsAnonymous() bool {
	return u == AnonymousUser
}

func (u *User) IsVerified() bool {
	return u.Verified
}

func (u *User) SetPassword(plaintext string) error {
	return u.Password.Set(plaintext)
}

type UserModel struct {
	db     *sql.DB
	models *Models
}

func (m UserModel) InsertOne(user *User) error {
	query := `insert into users (username, password, image, phone_number, country_code, verified) values ($1, $2, $3, $4, $5, $6) returning id, created_at, updated_at, version`

	args := []any{user.Username, user.Password.hash, user.Image, user.PhoneNumber, user.CountryCode, user.Verified}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.Version)
	if err != nil {
		if pgErr, ok := err.(pgx.PgError); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "users_username_key":
				return ErrDuplicateUsername
			case "users_phone_number_key":
				return ErrDuplicatePhoneNumber
			}
		}
		return err
	}

	return nil
}

func (m UserModel) GetOneByID(id int64) (*User, error) {
	query := `
	select id, created_at, updated_at, is_active, version,
	username, password, image, phone_number, country_code, verified, balance
	from users
	where id = $1`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified, &user.Balance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetOneByUsername(username string) (*User, error) {
	query := `
	select id, created_at, updated_at, is_active, version,
	username, password, image, phone_number, country_code, verified, balance
	from users
	where username = $1`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified, &user.Balance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetOneByPhoneNumber(phoneNumber, countryCode string) (*User, error) {
	query := `
	select id, created_at, updated_at, is_active, version,
	username, password, image, phone_number, country_code, verified, balance
	from users
	where phone_number = $1 and country_code = $2`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, phoneNumber, countryCode).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified, &user.Balance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetOneForToken(scope Scope, tokenValue string) (*User, error) {
	tokenHash := utility.HashToken(tokenValue)

	query := `
	select u.id, u.created_at, u.updated_at, u.is_active, u.version,
	u.username, u.password, u.image, u.phone_number, u.country_code, u.verified, u.balance
	from users u
	join tokens t on t.user_id = u.id
	where t.value = $1 and t.scope = $2 and t.expiry > now()`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, tokenHash, scope).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified, &user.Balance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &user, nil
}

var GetMany_AllowedUserSortFields = map[string]string{
	"created_at":   "created_at",
	"updated_at":   "updated_at",
	"username":     "username",
	"phone_number": "phone_number",
	"country_code": "country_code",
}

func (m UserModel) GetMany(params QueryOptions) ([]*User, Metadata, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedUserSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"username", "phone_number", "country_code"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "verified" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("verified = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "role" && filter.Operator == "=" {
			if value, ok := filter.Value.(string); ok {
				where.AddClause(
					fmt.Sprintf("exists (select 1 from user_role_mappings urm join roles r on r.id = urm.role_id where urm.user_id = users.id and r.name = $%d)", where.NextArgPos()),
					value,
				)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	countQuery := fmt.Sprintf("select count(*) from users where %s", whereClause)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var totalRecords int
	if err := m.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalRecords); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := fmt.Sprintf(`
		select id, created_at, updated_at, is_active, version,
		username, password, image, phone_number, country_code, verified, balance
		from users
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

	users := make([]*User, 0)
	for rows.Next() {
		var user User
		err := rows.Scan(
			&user.ID,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.IsActive,
			&user.Version,
			&user.Username,
			&user.Password.hash,
			&user.Image,
			&user.PhoneNumber,
			&user.CountryCode,
			&user.Verified,
			&user.Balance,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadataForQuery(totalRecords, page, pageSize, params.BypassPagination)
	return users, metadata, nil
}

func (m UserModel) AddBalance(id int64, amount int64) error {
	if id < 1 {
		return fmt.Errorf("user id is required")
	}
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	query := `update users
set balance = balance + $1, updated_at = now(), version = version + 1
where id = $2 and is_active = true`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.db.ExecContext(ctx, query, amount, id)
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

func (m UserModel) DeductBalance(id int64, amount int64) error {
	if id < 1 {
		return fmt.Errorf("user id is required")
	}
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	query := `update users
set balance = balance - $1, updated_at = now(), version = version + 1
where id = $2 and is_active = true and balance >= $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.db.ExecContext(ctx, query, amount, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrInsufficientBalance
	}

	return nil
}

func (m UserModel) GetManyForRole(roleID int64) ([]*User, error) {
	query := `
	select u.id, u.created_at, u.updated_at, u.is_active, u.version,
	u.username, u.password, u.image, u.phone_number, u.country_code, u.verified, u.balance
	from users u
	join user_role_mappings urm on urm.user_id = u.id
	where urm.role_id = $1 and u.is_active = true`

	var users []*User

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		err := rows.Scan(
			&user.ID,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.IsActive,
			&user.Version,
			&user.Username,
			&user.Password.hash,
			&user.Image,
			&user.PhoneNumber,
			&user.CountryCode,
			&user.Verified,
			&user.Balance,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (m UserModel) UpdateOne(user *User) error {
	query := `update users
set username = $1, password = $2, image = $3, phone_number = $4, country_code = $5, verified = $6, balance = $7, updated_at = now(), version = version + 1
where id = $8 and version = $9
returning updated_at, version`

	args := []any{user.Username, user.Password.hash, user.Image, user.PhoneNumber, user.CountryCode, user.Verified, user.Balance, user.ID, user.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&user.UpdatedAt, &user.Version)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			return ErrEditConflict
		case strings.Contains(err.Error(), "users_username_key"):
			return ErrDuplicateUsername
		case strings.Contains(err.Error(), "users_phone_number_key"):
			return ErrDuplicatePhoneNumber
		default:
			return err
		}
	}

	return nil
}

func (m UserModel) DeleteOneSoft(id int64) error {
	query := `update users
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

func (m UserModel) RestoreOneSoft(id int64) error {
	query := `update users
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

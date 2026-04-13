package data

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx"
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
	Roles       []Role   `json:"roles,omitempty"`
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

func (m UserModel) GetOneByUsername(username string) (*User, error) {
	query := `
	select id, created_at, updated_at, is_active, version,
	username, password, image, phone_number, country_code, verified
	from users
	where username = $1`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	user.Roles, err = m.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetOneByPhoneNumber(phoneNumber, countryCode string) (*User, error) {
	query := `
	select id, created_at, updated_at, is_active, version,
	username, password, image, phone_number, country_code, verified
	from users
	where phone_number = $1 and country_code = $2`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, phoneNumber, countryCode).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	user.Roles, err = m.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m UserModel) GetOneForToken(scope Scope, tokenValue string) (*User, error) {
	query := `
	select u.id, u.created_at, u.updated_at, u.is_active, u.version,
	u.username, u.password, u.image, u.phone_number, u.country_code, u.verified
	from users u
	join tokens t on t.user_id = u.id
	where t.value = $1 and t.scope = $2 and t.expiry > now()`

	var user User
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, tokenValue, scope).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsActive, &user.Version,
		&user.Username, &user.Password.hash, &user.Image, &user.PhoneNumber, &user.CountryCode, &user.Verified,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	user.Roles, err = m.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m UserModel) UpdateOne(user *User) error {
	query := `update users
set username = $1, password = $2, image = $3, phone_number = $4, country_code = $5, verified = $6, updated_at = now(), version = version + 1
where id = $7 and version = $8
returning updated_at, version`

	args := []any{user.Username, user.Password.hash, user.Image, user.PhoneNumber, user.CountryCode, user.Verified, user.ID, user.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&user.UpdatedAt, &user.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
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

package data

import (
	"context"
	"database/sql"
	"time"

	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

type Scope string

const (
	ScopeOTPActivation  Scope = "otp_activation"
	ScopeAuthentication Scope = "authentication"
	ScopePasswordReset  Scope = "otp_password_reset"
)

type Token struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Expiry     time.Time `json:"expiry"`
	Scope      Scope     `json:"scope"`
	ValueHash  string    `json:"-"`
	ValuePlain string    `json:"value,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type TokenModel struct {
	db     *sql.DB
	models *Models
}

func (m TokenModel) NewOTPToken(userID int64, ttl time.Duration, scope Scope) (*Token, error) {
	otp, err := utility.GenerateOTP(6)
	if err != nil {
		return nil, err
	}

	token := &Token{
		UserID:     userID,
		ValuePlain: otp,
		ValueHash:  utility.HashToken(otp),
		Expiry:     time.Now().Add(ttl),
		Scope:      scope,
	}

	err = m.InsertOne(token)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (m TokenModel) NewRandomToken(userID int64, ttl time.Duration, scope Scope) (*Token, error) {
	tokenValue, err := utility.GenerateRandomToken()
	if err != nil {
		return nil, err
	}

	token := &Token{
		UserID:     userID,
		ValuePlain: tokenValue,
		ValueHash:  utility.HashToken(tokenValue),
		Expiry:     time.Now().Add(ttl),
		Scope:      scope,
	}

	err = m.InsertOne(token)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (m TokenModel) InsertOne(token *Token) error {
	query := `insert into tokens (user_id, value, expiry, scope) values ($1, $2, $3, $4) returning id, created_at`

	args := []any{token.UserID, token.ValueHash, token.Expiry, token.Scope}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&token.ID, &token.CreatedAt)
	if err != nil {
		return err
	}

	return nil
}

func (m TokenModel) GetOneForUser(scope Scope, userID int64, tokenPlain string) (*Token, error) {
	tokenHash := utility.HashToken(tokenPlain)

	query := `select id, user_id, value, expiry, scope, created_at from tokens 
	where user_id = $1 and scope = $2 and value = $3 and expiry > now()`

	var token Token

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, userID, scope, tokenHash).Scan(
		&token.ID, &token.UserID, &token.ValueHash, &token.Expiry, &token.Scope, &token.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	token.ValuePlain = tokenPlain
	return &token, nil
}

func (m TokenModel) GetOneByValue(scope Scope, tokenPlain string) (*Token, error) {
	tokenHash := utility.HashToken(tokenPlain)

	query := `select id, user_id, value, expiry, scope, created_at from tokens 
	where scope = $1 and value = $2 and expiry > now()`

	var token Token

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, scope, tokenHash).Scan(
		&token.ID, &token.UserID, &token.ValueHash, &token.Expiry, &token.Scope, &token.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	token.ValuePlain = tokenPlain
	return &token, nil
}

func (m TokenModel) DeleteManyForUser(scope Scope, userID int64) error {
	query := `delete from tokens where user_id = $1 and scope = $2`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, query, userID, scope)
	return err
}

func (m TokenModel) GetManyForUser(scope Scope, userID int64) ([]*Token, error) {
	query := `select id, user_id, value, expiry, scope, created_at from tokens where user_id = $1 and scope = $2 and expiry > now()`

	var tokens []*Token

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, userID, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var token Token
		err := rows.Scan(
			&token.ID, &token.UserID, &token.ValueHash, &token.Expiry, &token.Scope, &token.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, &token)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tokens, nil
}

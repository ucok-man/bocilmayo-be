package data

import (
	"context"
	"database/sql"
	"time"
)

type RoleType string

const (
	RoleSuperAdmin RoleType = "superadmin"
	RoleUser       RoleType = "user"
)

type Role struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
	IsActive  bool      `json:"is_active"`

	Name        RoleType `json:"name"`
	Description string   `json:"description"`

	Users       []*User       `json:"users,omitzero"`
	Permissions []*Permission `json:"permissions,omitzero"`
}

type RoleModel struct {
	db     *sql.DB
	models *Models
}

func (m RoleModel) GetManyForUser(userId int64) ([]*Role, error) {
	query := `
	select r.id, r.created_at, r.updated_at, r.version, r.is_active, r.name, r.description
	from roles r
	join user_role_mappings urm on urm.role_id = r.id
	where urm.user_id = $1`

	var roles []*Role

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var role Role
		err := rows.Scan(
			&role.ID,
			&role.CreatedAt,
			&role.UpdatedAt,
			&role.Version,
			&role.IsActive,
			&role.Name,
			&role.Description,
		)
		if err != nil {
			return nil, err
		}
		roles = append(roles, &role)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return roles, nil
}

func (m RoleModel) AssignOneForUser(userID int64, roleName RoleType) error {
	// Verify role exists first to give a clear error instead of a constraint violation.
	var roleID int64
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, `select id from roles where name = $1`, roleName).Scan(&roleID)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrRecordNotFound
		}
		return err
	}

	_, err = m.db.ExecContext(ctx, `insert into user_role_mappings (user_id, role_id) values ($1, $2)`, userID, roleID)
	return err
}

func (m RoleModel) ReplaceManyForUser(userID int64, roleNames []RoleType) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `delete from user_role_mappings where user_id = $1`, userID); err != nil {
		tx.Rollback()
		return err
	}

	for _, roleName := range roleNames {
		var roleID int64
		err = tx.QueryRowContext(ctx, `select id from roles where name = $1`, roleName).Scan(&roleID)
		if err != nil {
			tx.Rollback()
			if err == sql.ErrNoRows {
				return ErrRecordNotFound
			}
			return err
		}

		if _, err := tx.ExecContext(ctx, `insert into user_role_mappings (user_id, role_id) values ($1, $2)`, userID, roleID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

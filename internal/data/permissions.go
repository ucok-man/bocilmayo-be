package data

import (
	"context"
	"database/sql"
	"time"

	"github.com/lib/pq"
)

type PermissionType string

const (
	// Front (user) permissions
	PermFrontSignIn          PermissionType = "front:sign_in"
	PermFrontSignOut         PermissionType = "front:sign_out"
	PermFrontActivateAccount PermissionType = "front:activate_account"
	PermFrontRequestOTP      PermissionType = "front:request_otp"
	PermFrontPasswordReset   PermissionType = "front:password_reset"
	PermFrontUpdateUser      PermissionType = "front:update_user"

	// Dashboard (admin) permissions
	PermDashboardSignIn  PermissionType = "dashboard:sign_in"
	PermDashboardSignOut PermissionType = "dashboard:sign_out"
)

type Permission struct {
	ID          int64          `json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Version     int            `json:"version"`
	Code        PermissionType `json:"code"`
	Description string         `json:"description"`

	Roles []*Role `json:"roles,omitzero"`
}

type PermissionModel struct {
	db     *sql.DB
	models *Models
}

func (m PermissionModel) HasPermission(target PermissionType, role []*Role) (bool, error) {
	query := `
	select count(*) > 0
	from permissions p
	join role_permission_mappings rpm on rpm.permission_id = p.id
	where rpm.role_id = any($1) and p.code = $2`

	var hasPermission bool

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	roleIds := make([]int64, len(role))
	for i, r := range role {
		roleIds[i] = r.ID
	}

	err := m.db.QueryRowContext(ctx, query, pq.Array(roleIds), target).Scan(&hasPermission)
	if err != nil {
		return false, err
	}

	return hasPermission, nil
}

func (m PermissionModel) GetManyForRole(roleId int64) ([]*Permission, error) {
	query := `
	select p.id, p.created_at, p.updated_at, p.version, p.code, p.description
	from permissions p
	join role_permission_mappings rpm on rpm.permission_id = p.id
	where rpm.role_id = $1`

	var permissions []*Permission

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, roleId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var permission Permission
		err := rows.Scan(
			&permission.ID,
			&permission.CreatedAt,
			&permission.UpdatedAt,
			&permission.Version,
			&permission.Code,
			&permission.Description,
		)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, &permission)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil
}

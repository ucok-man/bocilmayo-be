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

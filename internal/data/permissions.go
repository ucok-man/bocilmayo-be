package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

var GetMany_AllowedPermissionSortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"code":       "code",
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

func (m PermissionModel) HasAnyPermission(target []PermissionType, role []*Role) (bool, error) {
	query := `
	select count(*) > 0
	from permissions p
	join role_permission_mappings rpm on rpm.permission_id = p.id
	where rpm.role_id = any($1) and p.code = any($2)`

	var hasPermission bool

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	roleIds := make([]int64, len(role))
	for i, r := range role {
		roleIds[i] = r.ID
	}

	err := m.db.QueryRowContext(ctx, query, pq.Array(roleIds), pq.Array(target)).Scan(&hasPermission)
	if err != nil {
		return false, err
	}

	return hasPermission, nil
}

func (m PermissionModel) GetOneByID(id int64) (*Permission, error) {
	query := `select id, created_at, updated_at, version, code, description from permissions where id = $1`

	var permission Permission

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&permission.ID,
		&permission.CreatedAt,
		&permission.UpdatedAt,
		&permission.Version,
		&permission.Code,
		&permission.Description,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &permission, nil
}

func (m PermissionModel) GetMany(params QueryOptions) ([]*Permission, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedPermissionSortFields, "created_at", "DESC")
	sortField := resolvedSort.Field
	sortDirection := resolvedSort.Direction

	where := NewSQLWhereBuilder()

	searchTerm := strings.TrimSpace(params.Search)
	if searchTerm != "" {
		where.AddClause(
			BuildFTSMatchClause("simple", []string{"code", "description"}, where.NextArgPos()),
			searchTerm,
		)
	}

	for _, filter := range params.Filters {
		if filter.Field == "is_active" && filter.Operator == "=" {
			if value, ok := filter.Value.(bool); ok {
				where.AddClause(fmt.Sprintf("is_active = $%d", where.NextArgPos()), value)
			}
		}

		if filter.Field == "code" && filter.Operator == "=" {
			if value, ok := filter.Value.(string); ok {
				where.AddClause(fmt.Sprintf("code = $%d", where.NextArgPos()), value)
			}
		}
	}

	whereClause := where.Clause()
	args := where.Args()
	argPos := where.NextArgPos()

	baseQuery := fmt.Sprintf(`
	select id, created_at, updated_at, version, code, description
	from permissions
	where %s
	order by %s %s`, whereClause, sortField, sortDirection)
	query := baseQuery

	var permissions []*Permission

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

func (m PermissionModel) AssignManyForRole(roleID int64, permissionIds []int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if len(permissionIds) == 0 {
		return tx.Commit()
	}

	query := `insert into role_permission_mappings (role_id, permission_id) values ($1, $2)`
	for _, permissionID := range permissionIds {
		if _, err := tx.ExecContext(ctx, query, roleID, permissionID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (m PermissionModel) ReplaceManyForRole(roleID int64, permissionIds []int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `delete from role_permission_mappings where role_id = $1`, roleID); err != nil {
		tx.Rollback()
		return err
	}

	if len(permissionIds) == 0 {
		return tx.Commit()
	}

	query := `insert into role_permission_mappings (role_id, permission_id) values ($1, $2)`
	for _, permissionID := range permissionIds {
		if _, err := tx.ExecContext(ctx, query, roleID, permissionID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

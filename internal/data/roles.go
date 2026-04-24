package data

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx"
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

var GetMany_AllowedRoleSortFields = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
}

func (m RoleModel) GetManyForUser(userId int64) ([]*Role, error) {
	query := `
	select r.id, r.created_at, r.updated_at, r.version, r.is_active, r.name, r.description
	from roles r
	join user_role_mappings urm on urm.role_id = r.id
	where urm.user_id = $1 and r.is_active = true`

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

func (m RoleModel) GetManyForPermission(permissionId int64) ([]*Role, error) {
	query := `
	select r.id, r.created_at, r.updated_at, r.version, r.is_active, r.name, r.description
	from roles r
	join role_permission_mappings rpm on rpm.role_id = r.id
	where rpm.permission_id = $1 and r.is_active = true`

	var roles []*Role

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, permissionId)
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

func (m RoleModel) GetMany(params QueryOptions) ([]*Role, error) {
	pagination := NormalizePagination(params.Pagination, 1, 10, 100)
	page := pagination.Page
	pageSize := pagination.PageSize

	resolvedSort := ResolveSort(params.Sort, GetMany_AllowedRoleSortFields, "created_at", "DESC")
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

	baseQuery := fmt.Sprintf(`
	select id, created_at, updated_at, version, is_active, name, description
	from roles
	where %s
	order by %s %s`, whereClause, sortField, sortDirection)
	query := baseQuery

	var roles []*Role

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

func (m RoleModel) GetOneByID(id int64) (*Role, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description from roles where id = $1`

	var role Role

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&role.ID,
		&role.CreatedAt,
		&role.UpdatedAt,
		&role.Version,
		&role.IsActive,
		&role.Name,
		&role.Description,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &role, nil
}

func (m RoleModel) GetOneByName(name RoleType) (*Role, error) {
	query := `select id, created_at, updated_at, version, is_active, name, description from roles where name = $1`

	var role Role

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, name).Scan(
		&role.ID,
		&role.CreatedAt,
		&role.UpdatedAt,
		&role.Version,
		&role.IsActive,
		&role.Name,
		&role.Description,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &role, nil
}

func (m RoleModel) InsertOne(role *Role) error {
	query := `insert into roles (name, description) values ($1, $2) returning id, created_at, updated_at, version`

	args := []any{role.Name, role.Description}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt, &role.Version)
	if err != nil {
		if pgErr, ok := err.(pgx.PgError); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "roles_name_key":
				return ErrDuplicateRole
			default:
				return err
			}
		}
		return err
	}

	return nil
}

var ExcludeRoleUpdate = []RoleType{RoleSuperAdmin, RoleUser}

func (m RoleModel) UpdateOne(role *Role) error {
	if slices.Contains(ExcludeRoleUpdate, role.Name) {
		return ErrNotPermittedToUpdate
	}

	query := `update roles set name = $1, description = $2, is_active = $3, updated_at = now(), version = version + 1 where id = $4 and version = $5 returning updated_at, version`

	args := []any{role.Name, role.Description, role.IsActive, role.ID, role.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&role.UpdatedAt, &role.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrEditConflict
		}
		return err
	}

	return nil
}

func (m RoleModel) DeleteOneSoft(id int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var roleName RoleType
	err := m.db.QueryRowContext(ctx, `select name from roles where id = $1`, id).Scan(&roleName)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrRecordNotFound
		}
		return err
	}

	if slices.Contains(ExcludeRoleUpdate, roleName) {
		return ErrNotPermittedToUpdate
	}

	query := `update roles
	set is_active = false, updated_at = now(), version = version + 1
	where id = $1 and is_active = true`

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

func (m RoleModel) RestoreOneSoft(id int64) error {
	query := `update roles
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

func (m RoleModel) AssignOneForUser(userID int64, roleId int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, `insert into user_role_mappings (user_id, role_id) values ($1, $2)`, userID, roleId)

	return err
}

func (m RoleModel) ReplaceManyForUser(userID int64, roleIds []int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `delete from user_role_mappings where user_id = $1`, userID)
	if err != nil {
		tx.Rollback()
		return err
	}

	if len(roleIds) == 0 {
		return tx.Commit()
	}

	query := `insert into user_role_mappings (user_id, role_id) values ($1, $2)`
	for _, roleID := range roleIds {
		if _, err := tx.ExecContext(ctx, query, userID, roleID); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

package data

import (
	"fmt"
	"strings"
)

type Pagination struct {
	Page     int
	PageSize int
}

type Sort struct {
	Field     string
	Direction string
}

type Filter struct {
	Field    string
	Operator string
	Value    any
}

type QueryOptions struct {
	Search           string
	Pagination       Pagination
	Sort             Sort
	Filters          []Filter
	BypassPagination bool
}

func NormalizePagination(input Pagination, defaultPage, defaultPageSize, maxPageSize int) Pagination {
	page := input.Page
	if page < 1 {
		page = defaultPage
	}

	pageSize := input.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if maxPageSize > 0 && pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	return Pagination{Page: page, PageSize: pageSize}
}

func ResolveSort(input Sort, allowed map[string]string, defaultField, defaultDirection string) Sort {
	field := defaultField
	if resolvedDefault, ok := allowed[defaultField]; ok {
		field = resolvedDefault
	}
	if resolved, ok := allowed[input.Field]; ok {
		field = resolved
	}

	direction := strings.ToUpper(strings.TrimSpace(defaultDirection))
	if strings.EqualFold(input.Direction, "asc") {
		direction = "ASC"
	}
	if strings.EqualFold(input.Direction, "desc") {
		direction = "DESC"
	}

	return Sort{Field: field, Direction: direction}
}

type SQLWhereBuilder struct {
	parts []string
	args  []any
}

func NewSQLWhereBuilder() *SQLWhereBuilder {
	return &SQLWhereBuilder{parts: []string{"1=1"}, args: make([]any, 0)}
}

func (b *SQLWhereBuilder) NextArgPos() int {
	return len(b.args) + 1
}

func (b *SQLWhereBuilder) AddClause(clause string, values ...any) {
	b.parts = append(b.parts, clause)
	b.args = append(b.args, values...)
}

func (b *SQLWhereBuilder) Clause() string {
	return strings.Join(b.parts, " and ")
}

func (b *SQLWhereBuilder) Args() []any {
	return b.args
}

func BuildFTSMatchClause(dictionary string, columns []string, argPos int) string {
	coalesced := make([]string, 0, len(columns))
	for _, col := range columns {
		coalesced = append(coalesced, fmt.Sprintf("coalesce(%s, '')", col))
	}

	vectorExpr := strings.Join(coalesced, " || ' ' || ")
	return fmt.Sprintf("to_tsvector('%s', %s) @@ plainto_tsquery('%s', $%d)", dictionary, vectorExpr, dictionary, argPos)
}

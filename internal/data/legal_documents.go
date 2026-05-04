package data

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

const (
	LegalDocumentSlugTerms   = "terms-and-conditions"
	LegalDocumentSlugPrivacy = "privacy-policy"
)

var LegalDocumentTitlesBySlug = map[string]string{
	LegalDocumentSlugTerms:   "Syarat & Ketentuan",
	LegalDocumentSlugPrivacy: "Kebijakan Privasi",
}

func ResolveLegalDocumentTitle(slug string) (string, bool) {
	normalized := strings.TrimSpace(slug)
	if normalized == "" {
		return "", false
	}

	title, ok := LegalDocumentTitlesBySlug[normalized]
	return title, ok
}

type LegalDocument struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
}

type LegalDocumentModel struct {
	db     *sql.DB
	models *Models
}

func (m LegalDocumentModel) GetOneBySlug(slug string) (*LegalDocument, error) {
	query := `select id, created_at, updated_at, slug, title, content from legal_documents where slug = $1`

	var document LegalDocument

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, slug).Scan(
		&document.ID,
		&document.CreatedAt,
		&document.UpdatedAt,
		&document.Slug,
		&document.Title,
		&document.Content,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &document, nil
}

func (m LegalDocumentModel) UpsertOne(document *LegalDocument) error {
	query := `
        insert into legal_documents (slug, title, content)
        values ($1, $2, $3)
        on conflict (slug)
        do update set title = excluded.title, content = excluded.content, updated_at = now()
        returning id, created_at, updated_at`

	args := []any{document.Slug, document.Title, document.Content}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(
		&document.ID,
		&document.CreatedAt,
		&document.UpdatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

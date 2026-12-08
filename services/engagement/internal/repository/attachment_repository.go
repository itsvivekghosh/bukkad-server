package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AttachmentRepository struct {
	db *pgxpool.Pool
}

func NewAttachmentRepository(db *pgxpool.Pool) *AttachmentRepository {
	return &AttachmentRepository{db: db}
}

func (r *AttachmentRepository) Create(ctx context.Context, a *Attachment) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO attachments (id, entity_type, entity_id, url, file_name, file_size, mime_type, uploaded_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		a.ID, a.EntityType, a.EntityID, a.URL, a.FileName, a.FileSize, a.MimeType, a.UploadedBy, a.CreatedAt)
	return err
}

func (r *AttachmentRepository) GetByEntity(ctx context.Context, entityType, entityID string) ([]*Attachment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, entity_type, entity_id, url, file_name, file_size, mime_type, uploaded_by, created_at
		FROM attachments WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC`, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var attachments []*Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.URL, &a.FileName, &a.FileSize, &a.MimeType, &a.UploadedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		attachments = append(attachments, &a)
	}
	return attachments, nil
}

func (r *AttachmentRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM attachments WHERE id = $1`, id)
	return err
}
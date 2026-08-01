package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ResolveEHRResultID finds an ehr_pathology row linked to analyzer results for this message.
func (s *Store) ResolveEHRResultID(ctx context.Context, messageID int64) (int64, error) {
	const q = `
		SELECT e.ehr_result_id
		FROM analyzer_results ar
		JOIN ehr_pathology e ON e.analyzer_result_id = ar.result_id
		WHERE ar.message_id = $1
		ORDER BY ar.result_id
		LIMIT 1`

	var id int64
	err := s.pool.QueryRow(ctx, q, messageID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return id, nil
}

// UploadResultAttachment registers a saved file via the LIS upload_result_attachment function.
func (s *Store) UploadResultAttachment(ctx context.Context,
	ehrResultID int64,
	attachmentType, filePath, mimeType string,
) (int, error) {
	const q = `
		SELECT upload_result_attachment(
			'test'::attachment_scope_enum,
			$1,
			$2::attachment_type_enum,
			$3,
			$4,
			NULL, NULL, NULL
		)`

	var id int
	err := s.pool.QueryRow(ctx, q, ehrResultID, attachmentType, filePath, mimeType).Scan(&id)
	return id, err
}

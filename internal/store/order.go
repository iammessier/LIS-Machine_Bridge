package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *Store) ResolvePatientSampleID(ctx context.Context, barcode string) (int, error) {
	if barcode == "" {
		return 0, nil
	}
	const q = `
		SELECT ps.patient_sample_id
		from patient_sample ps
		where ps.barcode = $1
		and ps.status not in ('recollect', 'rejected')
		order by ps.patient_sample_id Desc
		limit 1
		`

	var id int

	err := s.pool.QueryRow(ctx, q, barcode).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
	}
	return id, nil
}

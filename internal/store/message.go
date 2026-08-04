package store

import (
	"context"
)

func (s *Store) RecordInbound(ctx context.Context, instanceID int, connectionID *int64, MessageControlID, MessageType, barcode string, patientSampleID *int, parsedJSON []byte) (messageID int64, alreadyProcessed bool, err error) {
	const q = `
	select message_id, already_processed
	from record_analyzer_message($1, $2, $3, $4, $5, $6,$7::jsonb)
	`

	err = s.pool.QueryRow(ctx, q, instanceID, connectionID,
		MessageControlID, MessageType, barcode, patientSampleID, parsedJSON).Scan(&messageID, &alreadyProcessed)
	return
}

func (s *Store) MarkProcessed(ctx context.Context, messageID int64) error {
	_, err := s.pool.Exec(ctx, `SELECT mark_analyzer_message_processed($1)`, messageID)
	return err
}

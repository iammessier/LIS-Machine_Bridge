package store

import (
	"context"
	"time"
)

func (s *Store) WriteAnalyzerResult(ctx context.Context,
	instanceID int, messageID int64,
	barcode, analyzerCode, value, flag, unit, resultStatus, instrumentRunID string,
	receivedTime time.Time,
) (bool, error) {
	const q = `
		SELECT write_analyzer_result($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`

	var ok bool
	err := s.pool.QueryRow(ctx, q,
		instanceID, messageID, barcode, analyzerCode,
		value, flag, unit, resultStatus, instrumentRunID, receivedTime,
	).Scan(&ok)
	return ok, err
}

package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type OrderRow struct {
	PatientSampleID int
	Barcode         string
	CollectionTime  time.Time // nullable in DB — use pgtype or *time.Time if needed
	PatientName     string
	Sex             string
	SampleType      string
	VisitType       string
	Priority        string
	AnalyzerTests   []byte // JSON array from json_agg, e.g. ["Glu-G"]
}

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
		return 0, err
	}
	return id, nil
}

func (s *Store) LookupBySampleID(ctx context.Context, instanceID int, barcode string) (*OrderRow, error) {
	if barcode == "" {
		return nil, nil
	}

	const q = `
		SELECT
			ps.patient_sample_id,
			ps.barcode,
			ps.collection_time,
			p.name,
			p.gender::text,
			COALESCE(stype.name, ''),
			pv.visit_type,
			pv.priority::text,
			COALESCE(
				json_agg(DISTINCT itm.analyzer_code)
				FILTER (WHERE itm.analyzer_code IS NOT NULL),
				'[]'::json
			)
		FROM patient_sample ps
		JOIN patient_visits pv ON pv.booking_id = ps.booking_id
		JOIN patients p ON p.patient_id = pv.patient_id
		LEFT JOIN sample_types stype ON stype.sample_type_id = ps.sample_type_id
		JOIN specimen_tests st ON st.patient_sample_id = ps.patient_sample_id
		JOIN tests t ON t.test_id = st.test_id
		JOIN instrument_test_mapping itm
			ON itm.instance_id = $2
		   AND itm.internal_test_code = t.internal_test_code
		   AND itm.is_active = TRUE
		WHERE ps.barcode = $1
		  AND ps.status NOT IN ('recollect', 'rejected')
		  AND st.status NOT IN ('cancelled')
		  AND pv.status NOT IN ('cancelled')
		GROUP BY ps.patient_sample_id, ps.barcode, ps.collection_time,
		         p.name, p.gender, stype.name, pv.visit_type, pv.priority
		ORDER BY ps.patient_sample_id DESC
		LIMIT 1`

	var row OrderRow
	err := s.pool.QueryRow(ctx, q, barcode, instanceID).Scan(
		&row.PatientSampleID,
		&row.Barcode,
		&row.CollectionTime,
		&row.PatientName,
		&row.Sex,
		&row.SampleType,
		&row.VisitType,
		&row.Priority,
		&row.AnalyzerTests,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // sample not found → QCK NF
		}
		return nil, err
	}
	return &row, nil
}

func (s *Store) RecordOutbound(ctx context.Context, instanceID int, connectionID int64, messageControlID, messageType, barcode string, PatientSampleID *int, parsedJSON []byte) (int64, error) {
	const q = `
	INSERT INTO analyzer_messages(
	instance_id, connection_id, direction, message_type, message_control_id, barcode, patient_sample_id, parsed_json,status)
	VALUes ($1,$2,'OUT',$3,$4,$5,$6,$7::jsonb,'processed') returning message_id`

	var id int64
	err := s.pool.QueryRow(ctx, q, instanceID, connectionID, messageType, messageControlID, barcode, PatientSampleID, parsedJSON).Scan(&id)
	return id, err
}

func (s *Store) CreatePendingOrder(ctx context.Context, patientSampleID, instanceID int) (int64, error) {
	const q = `
		INSERT INTO analyzer_orders (patient_sample_id, instance_id, status)
		VALUES ($1, $2, 'pending')
		RETURNING order_id`
	var id int64
	err := s.pool.QueryRow(ctx, q, patientSampleID, instanceID).Scan(&id)
	return id, err
}

func (s *Store) MarkOrderSent(ctx context.Context, orderID, messageID int64) error {
	const q = `
		UPDATE analyzer_orders
		SET status = 'sent', sent_at = NOW(), message_id = $2
		WHERE order_id = $1`
	_, err := s.pool.Exec(ctx, q, orderID, messageID)
	return err
}

func (s *Store) AcknowledgeOrder(ctx context.Context, instanceID int, messageControlID string) error {
	const q = `
		UPDATE analyzer_orders ao
		SET status = 'acknowledged', acknowledged_at = NOW()
		FROM analyzer_messages am
		WHERE ao.message_id = am.message_id
		  AND ao.instance_id = $1
		  AND am.direction = 'OUT'
		  AND am.message_control_id = $2
		  AND ao.status = 'sent'`
	_, err := s.pool.Exec(ctx, q, instanceID, messageControlID)
	return err
}

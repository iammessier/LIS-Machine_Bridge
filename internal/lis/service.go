package lis

import (
	"context"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/store"
	"log"
	"time"
)

// Order holds patient demographics and test orders retrieved from the LIS.
type Order struct {
	SampleID       string
	PatientName    string
	Sex            string
	PatientType    string
	PaymentType    string
	SampleType     string
	SampleDisk     string
	SamplePosition string
	SampleNumber   string
	Dilution       string
	STAT           string
	Tests          []string
}

// Service provides LIS business operations for the bridge.
type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

// LookupBySampleID retrieves order information for the requested sample.
func (s *Service) LookupBySampleID(sampleID string) (*Order, error) {
	log.Printf("LIS lookup requested for sample ID: %s", sampleID)

	if sampleID == "" {
		return nil, nil
	}

	return &Order{
		SampleID:       sampleID,
		PatientName:    "DEMIGOD",
		Sex:            "M",
		PatientType:    "outpatient",
		PaymentType:    "own",
		SampleType:     "Serum",
		SampleDisk:     "1",
		SamplePosition: "1",
		SampleNumber:   "1",
		Dilution:       "1",
		STAT:           "N",
		Tests:          []string{"Glu-G^^^"},
	}, nil
}

func (s *Service) IngestORU(ctx context.Context, instanceID int, connectionID int64, msg *hl7.Message) (int64, bool, error) {
	barcode := ""
	instrumentRunID := ""
	if len(msg.Orders) > 0 {
		barcode = msg.Orders[0].SampleID()
		instrumentRunID = msg.Orders[0].FillerOrderNumber
	}

	sampleID, err := s.store.ResolvePatientSampleID(ctx, barcode)
	if err != nil {
		return 0, false, err
	}
	var sampleIDPtr *int
	if sampleID > 0 {
		sampleIDPtr = &sampleID
	}

	parsed, err := store.MessageToParsedJSON(msg, barcode)
	if err != nil {
		return 0, false, err
	}

	messageID, already, err := s.store.RecordInbound(ctx,
		instanceID, connectionID,
		msg.Header.MessageID, msg.Header.MessageType,
		barcode, sampleIDPtr, parsed,
	)
	if err != nil {
		return 0, false, err
	}
	if already {
		return messageID, true, nil
	}

	for _, r := range msg.Results {
		if r.Status != "F" && r.Status != "C" {
			continue
		}
		received := time.Now().UTC() // or parse r.ResultTime if present
		ok, err := s.store.WriteAnalyzerResult(ctx,
			instanceID, messageID, barcode,
			r.TestCode, r.Value, r.Flag, r.Unit, r.Status,
			instrumentRunID, received,
		)
		if err != nil {
			log.Printf("write_analyzer_result error: %v", err)
			continue
		}
		if !ok {
			log.Printf("write_analyzer_result rejected for %s", r.TestCode)
		}
	}

	if err := s.store.MarkProcessed(ctx, messageID); err != nil {
		return messageID, false, err
	}
	return messageID, false, nil
}

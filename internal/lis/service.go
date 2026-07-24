package lis

import (
	"context"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/store"
	"log"
	"time"
	"strings"
	"encoding/json"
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
func (s *Service) LookupBySampleID(ctx context.Context, instanceID int, barcode string) (*Order, error) {
	log.Printf("LIS lookup requested for sample ID: %s (instance=%d)", barcode, instanceID)

	if barcode == "" {
		return nil, nil
	}

	row, err := s.store.LookupBySampleID(ctx, instanceID, barcode)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}

	return rowToOrder(row)
}

func (s *Service) IngestORU(ctx context.Context, instanceID int, connectionID int64, msg *hl7.Message) (int64, bool, error) {
	barcode := ""
	instrumentRunID := ""
	if len(msg.Orders) > 0 {
		barcode = msg.Orders[0].SampleID()
		instrumentRunID = msg.Orders[0].FillerOrderNumber
	}

	log.Printf("IngestORU START instance=%d conn=%d barcode=%q results=%d",
		instanceID, connectionID, barcode, len(msg.Results))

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
	log.Printf("IngestORU RecordInbound id=%d already=%v err=%v", messageID, already, err)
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
		log.Printf("IngestORU write %s ok=%v err=%v", r.TestCode, ok, err)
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

func mapVisitType(vt string) string {
	switch strings.ToUpper(vt) {
	case "OPD":
		return "outpatient"
	case "IPD":
		return "inpatient"
	default:
		return "outpatient"
	}
}

func mapSTAT(priority string) string {
	if strings.EqualFold(priority, "stat") {
		return "Y"
	}
	return "N"
}

func mapSex(g string) string {
	switch strings.ToUpper(g) {
	case "M", "F", "O":
		return strings.ToUpper(g)
	default:
		return "O"
	}
}

func formatBS240ETests(codes []string) []string {
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if strings.HasSuffix(c, "^^^") {
			out = append(out, c)
		} else {
			out = append(out, c+"^^^")
		}
	}
	return out
}

func rowToOrder(row *store.OrderRow) (*Order, error) {
	var codes []string
	if len(row.AnalyzerTests) > 0 {
		if err := json.Unmarshal(row.AnalyzerTests, &codes); err != nil {
			return nil, err
		}
	}
	tests := formatBS240ETests(codes)
	if len(tests) == 0 {
		return nil, nil // no mapped tests for this instrument → treat as not found
	}

	return &Order{
		SampleID:       row.Barcode,
		PatientName:    row.PatientName,
		Sex:            mapSex(row.Sex),
		PatientType:    mapVisitType(row.VisitType),
		PaymentType:    "own",
		SampleType:     row.SampleType,
		SampleDisk:     "1",
		SamplePosition: "1",
		SampleNumber:   "1",
		Dilution:       "1",
		STAT:           mapSTAT(row.Priority),
		Tests:          tests,
	}, nil
}
package lis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers/h8"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/service/storage"
	"github.com/iammessier/lis-machine-bridge/internal/store"
)

// Order holds patient demographics and test orders retrieved from the LIS.
type Order struct {
	PatientSampleID int
	SampleID        string
	PatientName     string
	Sex             string
	PatientType     string
	PaymentType     string
	SampleType      string
	SampleDisk      string
	SamplePosition  string
	SampleNumber    string
	Dilution        string
	STAT            string
	Tests           []string
}

// Service provides LIS business operations for the bridge.
type Service struct {
	store          *store.Store
	attachmentsDir string
}

func NewService(st *store.Store, attachmentsDir string) *Service {
	return &Service{store: st, attachmentsDir: attachmentsDir}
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

	connID := connectionID
	messageID, already, err := s.store.RecordInbound(ctx,
		instanceID, &connID,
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

	var attachments []hl7.OBX

	for _, r := range msg.Results {
		if r.Status != "F" && r.Status != "C" {
			continue
		}
		if r.ValueType == hl7.ValueTypeED {
			attachments = append(attachments, r)
			continue
		}
		received := time.Now().UTC()
		analyzerCode := hl7.AnalyzerCode(r.TestCode)
		ok, err := s.store.WriteAnalyzerResult(ctx,
			instanceID, messageID, barcode,
			analyzerCode, r.Value, r.Flag, r.Unit, r.Status,
			instrumentRunID, received,
		)
		log.Printf("IngestORU write %s (%s) ok=%v err=%v", analyzerCode, r.TestCode, ok, err)
		if err != nil {
			log.Printf("write_analyzer_result error: %v", err)
			continue
		}
		if !ok {
			log.Printf("write_analyzer_result rejected for %s", r.TestCode)
		}
	}

	if err := s.saveAttachments(ctx, messageID, barcode, attachments); err != nil {
		log.Printf("attachments: %v", err)
	}

	if err := s.store.MarkProcessed(ctx, messageID); err != nil {
		return messageID, false, err
	}
	return messageID, false, nil
}

func (s *Service) saveAttachments(ctx context.Context, messageID int64, barcode string, obxs []hl7.OBX) error {
	if len(obxs) == 0 {
		return nil
	}
	if s.attachmentsDir == "" {
		log.Printf("ATTACHMENTS_DIR empty — skipping %d ED segments", len(obxs))
		return nil
	}

	ehrID, err := s.store.ResolveEHRResultID(ctx, messageID)
	if err != nil || ehrID == 0 {
		return fmt.Errorf("no ehr_result_id for message %d (scalars may have failed)", messageID)
	}

	dir := filepath.Join(s.attachmentsDir, barcode, fmt.Sprintf("msg-%d", messageID))
	for i, r := range obxs {
		if r.Attachment == nil || len(r.Attachment.Data) == 0 {
			continue
		}
		name := fmt.Sprintf("%03d_%s.bmp", i+1, sanitize(r.TestCode))
		path, err := storage.SaveBMP(dir, name, r.Attachment.Data)
		if err != nil {
			log.Printf("save BMP %s: %v", name, err)
			continue
		}
		attType := mapAttachmentType(r.TestCode, r.TestName, r.Attachment)
		id, err := s.store.UploadResultAttachment(ctx, ehrID, attType, path, "image/bmp")
		if err != nil {
			log.Printf("upload attachment %s: %v", path, err)
			continue
		}
		log.Printf("attachment saved id=%d path=%s type=%s", id, path, attType)
	}
	return nil
}

func mapAttachmentType(testCode, testName string, _ *hl7.ED) string {
	s := strings.ToLower(testCode + " " + testName)
	switch {
	case strings.Contains(s, "histogram"):
		return "histogram"
	case strings.Contains(s, "scatter"):
		return "scattergram"
	default:
		return "image"
	}
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "^", "_")
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "/", "_")
	if len(s) > 40 {
		s = s[:40]
	}
	return s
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
		return nil, nil
	}

	return &Order{
		PatientSampleID: row.PatientSampleID,
		SampleID:        row.Barcode,
		PatientName:     row.PatientName,
		Sex:             mapSex(row.Sex),
		PatientType:     mapVisitType(row.VisitType),
		PaymentType:     "own",
		SampleType:      row.SampleType,
		SampleDisk:      "1",
		SamplePosition:  "1",
		SampleNumber:    "1",
		Dilution:        "1",
		STAT:            mapSTAT(row.Priority),
		Tests:           tests,
	}, nil
}

func (s *Service) RecordOrderDownload(
	ctx context.Context,
	instanceID int,
	connectionID int64,
	order *Order,
	messageControlID string,
) (orderID int64, messageID int64, err error) {
	if order == nil || order.PatientSampleID == 0 {
		return 0, 0, nil
	}

	sampleID := order.PatientSampleID
	parsed, _ := json.Marshal(map[string]any{
		"message_type":       "DSR^Q03",
		"message_control_id": messageControlID,
		"barcode":            order.SampleID,
		"tests":              order.Tests,
	})

	messageID, err = s.store.RecordOutbound(ctx,
		instanceID, connectionID,
		messageControlID, "DSR^Q03", order.SampleID,
		&sampleID, parsed,
	)
	if err != nil {
		return 0, 0, err
	}

	orderID, err = s.store.CreatePendingOrder(ctx, order.PatientSampleID, instanceID)
	if err != nil {
		return 0, messageID, err
	}
	if err := s.store.MarkOrderSent(ctx, orderID, messageID); err != nil {
		return orderID, messageID, err
	}
	log.Printf("order download tracked order_id=%d message_id=%d barcode=%s",
		orderID, messageID, order.SampleID)
	return orderID, messageID, nil
}

func (s *Service) AcknowledgeOrderDownload(ctx context.Context, instanceID int, messageControlID string) error {
	log.Printf("ACK^Q03 acknowledge instance=%d control_id=%s", instanceID, messageControlID)
	return s.store.AcknowledgeOrder(ctx, instanceID, messageControlID)
}

const (
	h8MsgType   = "XPS^H8"
	h8CodeHbA1c = "HBA1C" // must match instrument_test_mapping
	h8CodeEAG   = "EAG"   // map to mg/dl value
)

func (s *Service) IngestH8Report(ctx context.Context, instanceID int, report *h8.Report) (int64, bool, error) {
	barcode := report.SampleID

	sampleID, err := s.store.ResolvePatientSampleID(ctx, barcode)
	if err != nil {
		return 0, false, err
	}
	var sampleIDPtr *int
	if sampleID > 0 {
		sampleIDPtr = &sampleID
	}

	parsed, err := json.Marshal(map[string]any{
		"message_type": h8MsgType,
		"series":       report.Series,
		"sample_id":    report.SampleID,
		"test_date":    report.TestDate,
		"hba1c_ngsp":   report.HbA1cNGSP,
		"hba1c_ifcc":   report.HbA1cIFCC,
		"eag_mgdl":     report.EAGmgdl,
		"eag_mmol":     report.EAGmmol,
		"source":       report.SourcePath,
	})
	if err != nil {
		return 0, false, err
	}

	messageID, already, err := s.store.RecordInbound(ctx,
		instanceID, nil, // no TCP connection
		report.ControlID, h8MsgType,
		barcode, sampleIDPtr, parsed,
	)
	if err != nil {
		return 0, false, err
	}
	if already {
		return messageID, true, nil
	}

	received := report.TestDate
	if received.IsZero() {
		received = time.Now().UTC()
	}

	ok, err := s.store.WriteAnalyzerResult(ctx,
		instanceID, messageID, barcode,
		h8CodeHbA1c, report.HbA1cNGSP, "", "%", "F",
		fmt.Sprintf("%d", report.Series), received,
	)
	if err != nil {
		log.Printf("H8 write HBA1C: %v", err)
	} else if !ok {
		log.Printf("H8 write HBA1C rejected for %s", barcode)
	}

	if report.EAGmgdl != "" {
		ok, err = s.store.WriteAnalyzerResult(ctx,
			instanceID, messageID, barcode,
			h8CodeEAG, report.EAGmgdl, "", "mg/dl", "F",
			fmt.Sprintf("%d", report.Series), received,
		)
		if err != nil {
			log.Printf("H8 write EAG: %v", err)
		} else if !ok {
			log.Printf("H8 write EAG rejected for %s", barcode)
		}
	}

	if err := s.attachH8PDF(ctx, messageID, barcode, report); err != nil {
		log.Printf("H8 PDF attach: %v", err)
	}

	if err := s.store.MarkProcessed(ctx, messageID); err != nil {
		return messageID, false, err
	}
	return messageID, false, nil
}

func (s *Service) attachH8PDF(ctx context.Context, messageID int64, barcode string, report *h8.Report) error {
	if s.attachmentsDir == "" {
		log.Printf("H8 ATTACHMENTS_DIR empty — skipping PDF for %s", barcode)
		return nil
	}

	tmpDir := filepath.Join(s.attachmentsDir, "_tmp", report.ControlID)
	defer os.RemoveAll(tmpDir)

	pdfPath, err := storage.ConvertXPSToPDF(report.SourcePath, tmpDir)
	if err != nil {
		return err
	}

	destDir := filepath.Join(s.attachmentsDir, barcode, fmt.Sprintf("msg-%d", messageID))
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	dest := filepath.Join(destDir, "report.pdf")
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return err
	}

	ehrID, err := s.store.ResolveEHRResultID(ctx, messageID)
	if err != nil {
		return err
	}
	if ehrID == 0 {
		return fmt.Errorf("no ehr_result_id for message %d (scalars may have failed)", messageID)
	}

	id, err := s.store.UploadResultAttachment(ctx, ehrID, "pdf", dest, "application/pdf")
	if err != nil {
		return err
	}
	log.Printf("H8 attachment id=%d path=%s", id, dest)
	return nil
}

package bs240e_test

import (
	"os"
	"strings"
	"testing"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers/bs240e"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
)

func TestBuildQCKMatchesVendorFormat(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/hl7/bs240e/query.hl7")
	if err != nil {
		t.Fatal(err)
	}

	msg, err := hl7.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}

	qck := string(bs240e.BuildQCK(msg, true))

	if !strings.Contains(qck, "MSH|^~\\&|BS240|LABAPP|LABAPP_LIS||") {
		t.Fatalf("unexpected QCK MSH: %s", qck)
	}
	if !strings.Contains(qck, "QCK^Q02|P|2.3.1||||1||ASCII|||") {
		t.Fatalf("unexpected QCK header tail: %s", qck)
	}
	if !strings.Contains(qck, "MSA|AA|1|Message accepted|||0|\r") {
		t.Fatalf("missing MSA segment: %s", qck)
	}
	if !strings.Contains(qck, "QAK|SR|OK|\r") {
		t.Fatalf("missing QAK segment: %s", qck)
	}
}

func TestBuildDSRForGluG(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/hl7/bs240e/query.hl7")
	if err != nil {
		t.Fatal(err)
	}

	msg, err := hl7.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}

	order := &lis.Order{
		SampleID:       "999999119P",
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
	}
	if err != nil {
		t.Fatal(err)
	}

	dsr := string(bs240e.BuildDSR(msg, raw, order))

	if !strings.Contains(dsr, "DSR^Q03|1|P|2.3.1||||||ASCII|||") {
		t.Fatalf("unexpected DSR MSH: %s", dsr)
	}
	if !strings.Contains(dsr, "QRF||||||RCT|COR|ALL||") {
		t.Fatalf("unexpected QRF: %s", dsr)
	}
	if !strings.Contains(dsr, "DSP|21||999999119P|||") {
		t.Fatalf("expected barcode DSP row: %s", dsr)
	}
	if !strings.Contains(dsr, "DSP|29||Glu-G^^^|||") {
		t.Fatalf("expected Glu-G test row: %s", dsr)
	}
	if !strings.Contains(dsr, "DSC||\r") {
		t.Fatalf("expected DSC terminator: %s", dsr)
	}
}

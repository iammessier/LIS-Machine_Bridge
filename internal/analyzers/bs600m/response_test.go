package bs600m_test

import (
	"strings"
	"testing"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers/bs600m"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
)

func TestBuildQCKUsesBS600MSender(t *testing.T) {
	msg := sampleQueryMessage(t)

	qck := string(bs600m.BuildQCK(msg))

	if !strings.Contains(qck, "MSH|^~\\&|BS600M|LABAPP|LABAPP_LIS||") {
		t.Fatalf("unexpected QCK MSH: %s", qck)
	}
	if !strings.Contains(qck, "QCK^Q02|P|2.3.1||||7021||ASCII|||") {
		t.Fatalf("unexpected QCK header tail: %s", qck)
	}
	if !strings.Contains(qck, "MSA|AA|7021|Message accepted|||0|\r") {
		t.Fatalf("missing MSA segment: %s", qck)
	}
	if !strings.Contains(qck, "QAK|SR|OK|\r") {
		t.Fatalf("missing QAK segment: %s", qck)
	}
}

func TestBuildDSRSingleTest(t *testing.T) {
	msg := sampleQueryMessage(t)
	order := sampleOrder([]string{"GLUG"})

	dsr := string(bs600m.BuildDSR(msg, order))

	if !strings.Contains(dsr, "DSR^Q03|7021|P|2.3.1||||||ASCII|||") {
		t.Fatalf("unexpected DSR MSH: %s", dsr)
	}
	if !strings.Contains(dsr, "QRD|20260618100310|R|D|2|||RD|700025404R|OTH|||T|") {
		t.Fatalf("unexpected QRD: %s", dsr)
	}
	if !strings.Contains(dsr, "DSP|21||700025404R|||") {
		t.Fatalf("expected barcode DSP row: %s", dsr)
	}
	if !strings.Contains(dsr, "DSP|29||GLUG^^^|||") {
		t.Fatalf("expected single test row: %s", dsr)
	}
	if strings.Contains(dsr, "DSP|30||") {
		t.Fatalf("unexpected extra test row: %s", dsr)
	}
	if !strings.Contains(dsr, "DSC||\r") {
		t.Fatalf("expected DSC terminator: %s", dsr)
	}
}

func TestBuildDSRPanelTests(t *testing.T) {
	msg := sampleQueryMessage(t)
	order := sampleOrder([]string{"ALBII", "ALT", "GLUG"})

	dsr := string(bs600m.BuildDSR(msg, order))

	if !strings.Contains(dsr, "DSP|29||ALBII^^^|||") {
		t.Fatalf("missing first panel test: %s", dsr)
	}
	if !strings.Contains(dsr, "DSP|30||ALT^^^|||") {
		t.Fatalf("missing second panel test: %s", dsr)
	}
	if !strings.Contains(dsr, "DSP|31||GLUG^^^|||") {
		t.Fatalf("missing third panel test: %s", dsr)
	}
}

func sampleQueryMessage(t *testing.T) *hl7.Message {
	t.Helper()

	raw := []byte("MSH|^~\\&|||||20260618100310||QRY^Q02|7021|P|2.3.1||||||UNICODE|||\r" +
		"QRD|20260618100310|R|D|7021|||RD|700025404R|OTH|||T|\r" +
		"QRF||||||RCT|COR|ALL||\r")

	msg, err := hl7.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func sampleOrder(tests []string) *lis.Order {
	return &lis.Order{
		SampleID:       "700025404R",
		PatientName:    "MANOHAR SINGH",
		Sex:            "M",
		PatientType:    "outpatient",
		PaymentType:    "own",
		SampleType:     "Serum",
		SampleDisk:     "1",
		SamplePosition: "1",
		SampleNumber:   "1",
		Dilution:       "1",
		STAT:           "N",
		Tests:          tests,
	}
}

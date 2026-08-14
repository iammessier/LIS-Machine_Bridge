package bs600m

import (
	"strconv"
	"strings"
	"time"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
)

const (
	qakFound = "OK"

	sendingApp   = "BS600M"
	sendingFac   = "LABAPP"
	receivingApp = "LABAPP_LIS"

	dspHeaderRows = 28
)

// BuildQCK builds a QCK^Q02 query acknowledgment for the BS600M.
// The vendor bridge always returns QAK|SR|OK on QCK, even when no order exists.
func BuildQCK(inbound *hl7.Message) []byte {
	reply := hl7.QueryReply{
		MSHLine: buildQCKMSH(inbound),
		MSA: hl7.MSA{
			AcknowledgmentCode: hl7.AckCodeAA,
			MessageControlID:   inbound.Header.MessageID,
		},
		QAK: hl7.QAK{
			QueryTag:       "SR",
			ResponseStatus: qakFound,
		},
	}

	return hl7.EncodeQCK(reply)
}

// BuildDSR builds a DSR^Q03 order download message for the BS600M.
// Demographics occupy DSP 1–28; each ordered test gets its own row from DSP 29 onward.
func BuildDSR(inbound *hl7.Message, order *lis.Order) []byte {
	ts := queryTimestamp(inbound)

	reply := hl7.QueryReply{
		MSHLine: buildDSRMSH(inbound),
		MSA: hl7.MSA{
			AcknowledgmentCode: hl7.AckCodeAA,
			MessageControlID:   inbound.Header.MessageID,
		},
		QAK: hl7.QAK{
			QueryTag:       "SR",
			ResponseStatus: qakFound,
		},
		RawQRD:     buildResponseQRD(inbound, ts),
		RawQRF:     hl7.EncodeQRFResponse(),
		DSP:        dspRows(order, ts),
		IncludeDSC: true,
	}

	return hl7.EncodeDSR(reply)
}

func buildQCKMSH(inbound *hl7.Message) string {
	ts := queryTimestamp(inbound)
	return "MSH|^~\\&|" + sendingApp + "|" + sendingFac + "|" + receivingApp +
		"||" + ts + "||QCK^Q02|P|2.3.1||||" + inbound.Header.MessageID + "||ASCII|||\r"
}

func buildDSRMSH(inbound *hl7.Message) string {
	ts := queryTimestamp(inbound)
	return "MSH|^~\\&|" + sendingApp + "|" + sendingFac + "|" + receivingApp +
		"||" + ts + "||DSR^Q03|" + inbound.Header.MessageID + "|P|2.3.1||||||ASCII|||\r"
}

func buildResponseQRD(inbound *hl7.Message, ts string) string {
	q := inbound.Query
	if q == nil {
		q = &hl7.QRD{}
	}

	barcode := hl7.SampleIDFromQuery(inbound)
	if barcode == "" {
		barcode = q.WhoSubjectFilter
	}

	return hl7.EncodeQRD(hl7.QRD{
		QueryDateTime:          ts,
		QueryFormatCode:        orDefault(q.QueryFormatCode, "R"),
		QueryPriority:          orDefault(q.QueryPriority, "D"),
		QueryID:                "2",
		QuantityLimitedRequest: orDefault(q.QuantityLimitedRequest, "RD"),
		WhoSubjectFilter:       barcode,
		WhatSubjectFilter:      orDefault(q.WhatSubjectFilter, "OTH"),
		WhatDepartmentDataCode: orDefault(q.WhatDepartmentDataCode, "T"),
	})
}

func dspRows(order *lis.Order, collectionTime string) []hl7.DSP {
	rows := make([]hl7.DSP, dspHeaderRows+len(order.Tests))
	for i := range rows {
		rows[i] = hl7.DSP{SetID: itoa(i + 1)}
	}

	rows[0].DataLine = order.SampleDisk
	rows[1].DataLine = order.SamplePosition
	rows[2].DataLine = order.PatientName
	rows[4].DataLine = order.Sex
	rows[14].DataLine = order.PatientType
	rows[16].DataLine = order.PaymentType
	rows[20].DataLine = order.SampleID
	rows[21].DataLine = order.SampleNumber
	rows[22].DataLine = collectionTime
	rows[23].DataLine = order.STAT
	rows[24].DataLine = order.Dilution
	rows[25].DataLine = order.SampleType

	for i, test := range order.Tests {
		rows[dspHeaderRows+i].DataLine = formatTestCode(test)
	}

	return rows
}

func formatTestCode(code string) string {
	if strings.HasSuffix(code, "^^^") {
		return code
	}
	return code + "^^^"
}

func queryTimestamp(inbound *hl7.Message) string {
	if inbound.Header.Timestamp != "" {
		return inbound.Header.Timestamp
	}
	if inbound.Query != nil && inbound.Query.QueryDateTime != "" {
		return inbound.Query.QueryDateTime
	}
	return time.Now().Format("20060102150405")
}

func orDefault(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

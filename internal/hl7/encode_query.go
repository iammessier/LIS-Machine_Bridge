package hl7

import "strings"

// QueryReply is the payload for QCK^Q02 and DSR^Q03 messages.
type QueryReply struct {
	MSHLine    string
	MSA        MSA
	QAK        QAK
	RawQRD     string
	RawQRF     string
	DSP        []DSP
	IncludeDSC bool
}

func RawSegment(raw []byte, name string) string {
	for _, seg := range strings.Split(string(raw), "\r") {
		seg = strings.TrimSpace(seg)
		if strings.HasPrefix(seg, name+"|") {
			return seg + "\r"
		}
	}
	return ""
}

func EncodeQCK(reply QueryReply) []byte {
	var b strings.Builder
	b.WriteString(reply.MSHLine)
	b.WriteString(encodeMSAQuery(reply.MSA))
	b.WriteString(encodeERR())
	b.WriteString(encodeQAK(reply.QAK))
	return []byte(b.String())
}

func EncodeDSR(reply QueryReply) []byte {
	var b strings.Builder
	b.WriteString(reply.MSHLine)
	b.WriteString(encodeMSAQuery(reply.MSA))
	b.WriteString(encodeERR())
	b.WriteString(encodeQAK(reply.QAK))
	b.WriteString(reply.RawQRD)
	b.WriteString(reply.RawQRF)
	for _, row := range reply.DSP {
		b.WriteString(encodeDSP(row))
	}
	if reply.IncludeDSC {
		b.WriteString("DSC||\r")
	}
	return []byte(b.String())
}

func encodeMSAQuery(msa MSA) string {
	return "MSA|" + msa.AcknowledgmentCode + "|" + msa.MessageControlID + "|Message accepted|||0|\r"
}

func encodeERR() string {
	return "ERR|0|\r"
}

func encodeQAK(qak QAK) string {
	return "QAK|" + qak.QueryTag + "|" + qak.ResponseStatus + "|\r"
}

func EncodeQRD(q QRD) string {
	return "QRD|" + q.QueryDateTime + "|" + q.QueryFormatCode + "|" + q.QueryPriority + "|" +
		q.QueryID + "|||" + q.QuantityLimitedRequest + "|" + q.WhoSubjectFilter + "|" +
		q.WhatSubjectFilter + "|||" + q.WhatDepartmentDataCode + "|\r"
}

// EncodeQRFResponse returns the short QRF echoed in BS240E DSR responses.
func EncodeQRFResponse() string {
	return "QRF||||||RCT|COR|ALL||\r"
}

func encodeDSP(d DSP) string {
	return "DSP|" + d.SetID + "||" + d.DataLine + "|||\r"
}

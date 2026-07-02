package bs240e

import "github.com/iammessier/lis-machine-bridge/internal/hl7"

// NormalizeQuery fills in query fields when the BS240E sends a minimal or QRF-heavy message.
func NormalizeQuery(msg *hl7.Message) {
	if msg.Query == nil && msg.Filter != nil && msg.Filter.Barcode != "" {
		msg.Query = &hl7.QRD{
			WhoSubjectFilter:       msg.Filter.Barcode,
			QuantityLimitedRequest: "RD",
			WhatSubjectFilter:      "OTH",
			WhatDepartmentDataCode: "T",
			QueryFormatCode:        "R",
			QueryPriority:          "D",
		}
	}

	if msg.Header.MessageType == "" {
		msg.Header.MessageType = hl7.MessageTypeQRY
	}
}

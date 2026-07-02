package hl7

func parseQRD(f []string) *QRD {
	return &QRD{
		QueryDateTime:          field(f, QRDQueryDateTime),
		QueryFormatCode:        field(f, QRDQueryFormatCode),
		QueryPriority:          field(f, QRDQueryPriority),
		QueryID:                field(f, QRDQueryID),
		QuantityLimitedRequest: field(f, QRDQuantityLimitedRequest),
		WhoSubjectFilter:       field(f, QRDWhoSubjectFilter),
		WhatSubjectFilter:      field(f, QRDWhatSubjectFilter),
		WhatDepartmentDataCode: field(f, QRDWhatDepartmentDataCode),
	}
}

func parseQRF(f []string) *QRF {
	return &QRF{
		WhereSubjectFilter:    field(f, QRFWhereSubjectFilter),
		WhenDataStartDateTime: field(f, QRFWhenDataStartDateTime),
		WhenDataEndDateTime:   field(f, QRFWhenDataEndDateTime),
		WhatUserQualifier:     field(f, QRFWhatUserQualifier),
		OtherSubjectFilter:    field(f, QRFOtherSubjectFilter),
		Barcode:               field(f, QRFBarcode),
	}
}

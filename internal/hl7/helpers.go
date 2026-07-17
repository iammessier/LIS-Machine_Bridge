package hl7

func field(fields []string, index int) string {
	if index >= len(fields) {
		return ""
	}
	return fields[index]
}

func (o OBR) SampleID() string {

	if o.PlacerOrderNumber != "" {
		return o.PlacerOrderNumber
	}

	return o.FillerOrderNumber
}

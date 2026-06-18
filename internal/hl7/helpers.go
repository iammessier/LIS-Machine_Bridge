package hl7

func field(fields []string, index int) string {
	if index >= len(fields) {
		return ""
	}
	return fields[index]
}
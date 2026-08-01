package hl7

import "strings"

// AnalyzerCode extracts the mapping key from an OBX-3 CE field.
//
// Mindray chemistry (BS-240E) sends a bare code: "Glu-G".
// Mindray hematology (BC-760) sends LOINC CE: "6690-2^WBC^LN" or
// vendor CE: "10002^PCT^99MRC". instrument_test_mapping stores the
// mnemonic (component 2) when present, otherwise the identifier.
func AnalyzerCode(obx3 string) string {
	obx3 = strings.TrimSpace(obx3)
	if obx3 == "" {
		return ""
	}
	parts := strings.Split(obx3, "^")
	mnemonic := ""
	if len(parts) >= 2 {
		mnemonic = strings.TrimSpace(parts[1])
	}
	if mnemonic != "" {
		// HL7 escape for '&' appears in research dual-channel mnemonics (Neu#\T\).
		return strings.ReplaceAll(mnemonic, `\T\`, "&")
	}
	return strings.TrimSpace(parts[0])
}

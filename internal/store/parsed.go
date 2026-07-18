package store

import (
	"encoding/json"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

type ParsedResult struct {
	TestCode string `json:"test_code"`
	TestName string `json:"test_name"`
	Value    string `json:"value"`
	Unit     string `json:"unit"`
	Flag     string `json:"flag"`
	Status   string `json:"status"`
}

type ParsedMessage struct {
	MessageType      string         `json:"message_type"`
	MessageControlID string         `json:"message_control_id"`
	Barcode          string         `json:"barcode"`
	OBXCount         int            `json:"obx_count"`
	Results          []ParsedResult `json:"results"`
}

func MessageToParsedJSON(msg *hl7.Message, barcode string) ([]byte, error) {
	parsed := ParsedMessage{
		MessageType:      msg.Header.MessageType,
		MessageControlID: msg.Header.MessageID,
		Barcode:          barcode,
		OBXCount:         len(msg.Results),
		Results:          make([]ParsedResult, 0, len(msg.Results)),
	}

	for _, r := range msg.Results {
		parsed.Results = append(parsed.Results, ParsedResult{
			TestCode: r.TestCode,
			TestName: r.TestName,
			Value:    r.Value,
			Unit:     r.Unit,
			Flag:     r.Flag,
			Status:   r.Status,
		})
	}
	return json.Marshal(parsed)
}

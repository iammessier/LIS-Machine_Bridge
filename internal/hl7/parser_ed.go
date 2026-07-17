package hl7

import (
	"encoding/base64"
	"strings"
)

func parseED(value string) (*ED, error) {

	fields := strings.Split(value, "^")

	ed := &ED{}

	if len(fields) > 0 {
		ed.SourceApplication = fields[0]
	}

	if len(fields) > 1 {
		ed.Type = fields[1]
	}

	if len(fields) > 2 {
		ed.Subtype = fields[2]
	}

	if len(fields) > 3 {
		ed.Encoding = fields[3]
	}

	if len(fields) > 4 {

		data, err := base64.StdEncoding.DecodeString(fields[4])
		if err != nil {
			return nil, err
		}

		ed.Data = data
	}

	return ed, nil
}

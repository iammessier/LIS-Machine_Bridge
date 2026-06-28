package analyzers

import "github.com/iammessier/lis-machine-bridge/internal/hl7"

func Detect(msg *hl7.Message) Type {

	// BS240E
	if msg.Header.SendingApplication == "BS240" {
		return BS240E
	}

	// BC760
	if msg.Header.SendingApplication == "LabXpert" {

		for _, r := range msg.Results {

			if r.TestCode == "09001" &&
				r.Value == "BC-7M Series_1" {

				return BC760
			}
		}

		return BC760
	}

	return Unknown
}
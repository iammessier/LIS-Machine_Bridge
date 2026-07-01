package bs240e

import "github.com/iammessier/lis-machine-bridge/internal/hl7"

type Mapper struct{}

func NewMapper() *Mapper {
	return &Mapper{}
}

func (m *Mapper) Normalize(msg *hl7.Message) error {
	return nil
}

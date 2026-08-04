package analyzers

import (
	"github.com/iammessier/lis-machine-bridge/internal/analyzers/bc760"
	"github.com/iammessier/lis-machine-bridge/internal/analyzers/bs240e"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

type Mapper interface {
	Normalize(*hl7.Message) error
}

func MapperFor(t Type) Mapper {
	switch t {
	case BS240E:
		return bs240e.NewMapper()
	case BC760:
		return bc760.NewMapper()
	case BS600M:
		return nopMapper{}
	default:
		return nopMapper{}
	}
}

type nopMapper struct{}

func (nopMapper) Normalize(*hl7.Message) error { return nil }

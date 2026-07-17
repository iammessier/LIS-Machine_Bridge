package analyzers

import "fmt"

type Config struct {
	ID         string
	Name       string
	Type       Type
	Address    string
	Port       int
	InstanceID int // maps to instrument_instances.instance_id
}

func (c Config) ListenAddr() string {
	if c.Address == "" {
		return fmt.Sprintf(":%d", c.Port)
	}
	return fmt.Sprintf("%s:%d", c.Address, c.Port)
}

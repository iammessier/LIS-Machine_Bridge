package analyzers

import "fmt"

type Config struct {
	ID      string
	Name    string
	Type    Type
	Address string
	Port    int
}

func (c Config) ListenAddr() string {
	if c.Address == "" {
		return fmt.Sprintf(":%d", c.Port)
	}
	return fmt.Sprintf("%s:%d", c.Address, c.Port)
}

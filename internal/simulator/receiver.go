package simulator

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (c *Client) receive(conn net.Conn) error {

	msg, err := mllp.ReadMessage(conn)
	if err != nil {
		return err
	}

	log.Println("========== ACK RECEIVED ==========")
	log.Println(string(msg))
	log.Println("==================================")

	return nil
}

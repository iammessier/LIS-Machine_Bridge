package simulator

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (c *Client) send(conn net.Conn) error {

	log.Println("Sending ORU message...")

	return mllp.WriteMessage(conn, []byte(SampleORU))
}

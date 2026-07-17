package simulator

import "net"

type Client struct {
	address string
}

func New(address string) *Client {

	return &Client{
		address: address,
	}

}

func (c *Client) Run() error {

	conn, err := net.Dial("tcp", c.address)
	if err != nil {
		return err
	}

	defer conn.Close()

	return c.send(conn)

}

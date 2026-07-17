package mllp

import (
	"bytes"
	"fmt"
	"io"
)

// const (
// 	SB byte = 0x0B // Start Block (VT)
// 	EB byte = 0x1C // End Block (FS)
// 	CR byte = 0x0D // Carriage Return
// )

func ReadMessage(r io.Reader) ([]byte, error) {

	var message bytes.Buffer

	buf := make([]byte, 1)

	// Wait for Start Block
	for {
		_, err := r.Read(buf)
		if err != nil {
			return nil, err
		}

		if buf[0] == SB {
			break
		}
	}

	// Read until End Block
	for {

		_, err := r.Read(buf)
		if err != nil {
			return nil, err
		}

		if buf[0] == EB {

			// Consume CR
			_, err := r.Read(buf)
			if err != nil {
				return nil, err
			}

			if buf[0] != CR {
				return nil, fmt.Errorf("expected CR after End Block")
			}

			break
		}

		message.WriteByte(buf[0])

	}

	return message.Bytes(), nil

}

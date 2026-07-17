package mllp

import "io"

const (
	SB byte = 0x0B // Start Block (VT)
	EB byte = 0x1C // End Block (FS)
	CR byte = 0x0D // Carriage Return
)

func WriteMessage(w io.Writer, message []byte) error {

	frame := make([]byte, 0, len(message)+3)

	frame = append(frame, SB)

	frame = append(frame, message...)

	frame = append(frame, EB)

	frame = append(frame, CR)

	_, err := w.Write(frame)

	return err
}

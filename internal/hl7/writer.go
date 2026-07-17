package hl7

// import "io"

// func WriteMessage(w io.Writer, message []byte) error {

// 	frame := make([]byte, 0, len(message)+3)

// 	frame = append(frame, SB)

// 	frame = append(frame, message...)

// 	frame = append(frame, EB)

// 	frame = append(frame, CR)

// 	_, err := w.Write(frame)

// 	return err
// }

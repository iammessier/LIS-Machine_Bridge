package main
import (
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	out := flag.String("out", "h8-capture.bin", "raw capture file")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	log.Printf("listening on %s — set H8 LIS PC IP to this machine, port to match", *addr)
	log.Printf("waiting for analyzer connection...")

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go handle(conn, *out)
	}
}

func handle(conn net.Conn, outPath string) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	log.Printf("CONNECTED from %s", remote)

	var all []byte
	buf := make([]byte, 4096)
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Minute))

	for {
		n, err := conn.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			all = append(all, chunk...)
			log.Printf("chunk %d bytes: %s", n, hex.EncodeToString(chunk[:min(32, n)]))

			// ASTM session control
			for _, b := range chunk {
				switch b {
				case 0x05: // ENQ
					log.Printf("got ENQ → sending ACK")
					_, _ = conn.Write([]byte{0x06})
				case 0x04: // EOT
					log.Printf("got EOT")
				case 0x02: // STX — start of data frame
					log.Printf("got STX")
				}
			}
			// ACK after a complete ASTM frame ending ETX (0x03) is often required too;
			// if you see STX...ETX and then silence, uncomment:
			// if chunk[n-1] == 0x03 || (n >= 2 && chunk[n-2] == 0x03) {
			// 	_, _ = conn.Write([]byte{0x06})
			// }
		}
		if err != nil {
			log.Printf("read done: %v (total %d bytes)", err, len(all))
			break
		}
	}

	if len(all) == 0 {
		log.Printf("empty — check ASTM flag / LIS enable / retransmit")
		return
	}
	fmt.Print(hex.Dump(all))
	_ = os.WriteFile(outPath, all, 0o644)
	log.Printf("wrote %s (%d bytes)", outPath, len(all))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
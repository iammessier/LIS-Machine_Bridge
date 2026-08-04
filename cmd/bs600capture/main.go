package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func main() {
	addr := flag.String("addr", ":5003", "listen address")
	out := flag.String("out", "bs600-capture.hl7", "output file")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	log.Printf("listening on %s (MLLP) — set BS-600M LIS host IP to this PC, port to match", *addr)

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
	_ = conn.SetDeadline(time.Now().Add(5 * time.Minute))

	raw, err := mllp.ReadMessage(conn)
	if err != nil {
		log.Printf("read MLLP from %s: %v", remote, err)
		return
	}

	log.Printf("received %d bytes HL7", len(raw))
	fmt.Println("---------- HL7 ----------")
	fmt.Println(string(raw))
	fmt.Println("-------------------------")

	if err := os.WriteFile(outPath, raw, 0o644); err != nil {
		log.Printf("write: %v", err)
	} else {
		log.Printf("wrote %s", outPath)
	}

	// Mindray usually expects an ACK or it may retry / complain
	msg, err := hl7.Parse(raw)
	if err != nil {
		log.Printf("parse (still saved raw): %v", err)
		return
	}
	ack := hl7.BuildACK(msg)
	data, err := hl7.Encode(ack)
	if err != nil {
		log.Printf("encode ACK: %v", err)
		return
	}
	if err := mllp.WriteMessage(conn, data); err != nil {
		log.Printf("send ACK: %v", err)
		return
	}
	log.Printf("ACK sent (%s)", ack.Header.MessageType)
}

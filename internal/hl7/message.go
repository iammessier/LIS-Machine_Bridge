package hl7

type Message struct {
	Header  MSH
	Patient PID
	Orders  []OBR
	Results []OBX
}

type ACK struct {
	Header MSH
	MSA    MSA
}
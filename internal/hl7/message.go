package hl7

type Message struct {
	Header  MSH
	Patient PID
	Orders  []OBR
	Results []OBX
	Query   *QRD
	Filter  *QRF

	MSA *MSA // pointer to MSA segment for ACK messages
}

type ACK struct {
	Header MSH
	MSA    MSA
}

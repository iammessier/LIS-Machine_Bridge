package lis

import (
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/store"
)

// Order holds patient demographics and test orders retrieved from the LIS.
type Order struct {
	SampleID       string
	PatientName    string
	Sex            string
	PatientType    string
	PaymentType    string
	SampleType     string
	SampleDisk     string
	SamplePosition string
	SampleNumber   string
	Dilution       string
	STAT           string
	Tests          []string
}

// Service provides LIS business operations for the bridge.
type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

// LookupBySampleID retrieves order information for the requested sample.
func (s *Service) LookupBySampleID(sampleID string) (*Order, error) {
	log.Printf("LIS lookup requested for sample ID: %s", sampleID)

	if sampleID == "" {
		return nil, nil
	}

	return &Order{
		SampleID:       sampleID,
		PatientName:    "DEMIGOD",
		Sex:            "M",
		PatientType:    "outpatient",
		PaymentType:    "own",
		SampleType:     "Serum",
		SampleDisk:     "1",
		SamplePosition: "1",
		SampleNumber:   "1",
		Dilution:       "1",
		STAT:           "N",
		Tests:          []string{"Glu-G^^^"},
	}, nil
}

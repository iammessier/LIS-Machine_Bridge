package h8

import "testing"

func TestParseFile_3835(t *testing.T) {
	r, err := ParseFile("../../../testdata/h8/3835-2026-08-01-700024880.xps")
	if err != nil {
		t.Fatal(err)
	}
	if r.SampleID != "700024880" {
		t.Fatalf("sample %q", r.SampleID)
	}
	if r.HbA1cNGSP != "6.8" {
		t.Fatalf("ngsp %q", r.HbA1cNGSP)
	}
	if r.HbA1cIFCC != "50.8" {
		t.Fatalf("ifcc %q", r.HbA1cIFCC)
	}
	if r.EAGmgdl != "148.4" {
		t.Fatalf("eag %q", r.EAGmgdl)
	}
	if r.ControlID != "3835-2026-08-01-700024880" {
		t.Fatalf("control %q", r.ControlID)
	}
}
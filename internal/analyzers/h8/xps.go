package h8

import (
	"archive/zip"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Report is the structured content we need from a SpeedBio XPS export.
type Report struct {
	Series     int       // from filename
	SampleID   string    // barcode from file name
	TestDate   time.Time // from XPS "Test Date:"
	HbA1cNGSP  string    
	HbA1cIFCC  string    
	EAGmgdl    string    
	EAGmmol    string   
	ControlID  string    // filename stem for dedup
	SourcePath string
}

var (
	filenameRe = regexp.MustCompile(`^(\d+)-(\d{4}-\d{2}-\d{2})-(.+)\.xps$`)
	unicodeRe  = regexp.MustCompile(`UnicodeString="([^"]*)"`)
)

func ParseFilename(name string) (series int, date string, sampleID string, err error) {
	base := filepath.Base(name)
	m := filenameRe.FindStringSubmatch(base)
	if m == nil {
		return 0, "", "", fmt.Errorf("bad xps name %q (want N-YYYY-MM-DD-sampleId.xps)", base)
	}
	series, _ = strconv.Atoi(m[1])
	return series, m[2], m[3], nil
}

func ParseFile(path string) (*Report, error) {
	series, _, sampleFromName, err := ParseFilename(path)
	if err != nil {
		return nil, err
	}

	texts, err := extractGlyphs(path)
	if err != nil {
		return nil, err
	}

	r := &Report{
		Series:     series,
		SampleID:   sampleFromName,
		ControlID:  strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
		SourcePath: path,
	}

	// Walk label → next value
	for i, t := range texts {
		next := func() string {
			if i+1 < len(texts) {
				return texts[i+1]
			}
			return ""
		}
		switch t {
		case "Sample Id:":
			if v := next(); v != "" {
				r.SampleID = v
			}
		case "Test Date:":
			if v := next(); v != "" {
				if ts, e := time.ParseInLocation("2006-01-02 15:04:05", v, time.Local); e == nil {
					r.TestDate = ts
				}
			}
		case "HbA1c(NGSP)=":
			r.HbA1cNGSP = next()
		case "HbA1c(IFCC)=":
			r.HbA1cIFCC = next()
		case "eAG(ADA)=":
			// appears twice: mg/dl then mmol/l — fill empty slots in order
			v := next()
			unit := ""
			if i+2 < len(texts) {
				unit = texts[i+2]
			}
			if unit == "mg/dl" && r.EAGmgdl == "" {
				r.EAGmgdl = v
			}
			if unit == "mmol/l" && r.EAGmmol == "" {
				r.EAGmmol = v
			}
		}
	}

	if r.SampleID == "" || r.HbA1cNGSP == "" {
		return nil, fmt.Errorf("xps missing sample id or HbA1c NGSP: %s", path)
	}
	return r, nil
}

func extractGlyphs(path string) ([]string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	var texts []string
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".fpage") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		for _, m := range unicodeRe.FindAllSubmatch(body, -1) {
			s := strings.TrimSpace(string(m[1]))
			if s != "" {
				texts = append(texts, s)
			}
		}
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("no UnicodeString glyphs in %s", path)
	}
	return texts, nil
}
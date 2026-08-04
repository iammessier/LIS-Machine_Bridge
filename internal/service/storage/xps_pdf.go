package storage

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ConvertXPSToPDF converts an XPS report to PDF via LibreOffice (libreoffice or soffice).
// Returns the absolute path of the produced PDF in outDir.
func ConvertXPSToPDF(xpsPath, outDir string) (string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}

	bin, err := lookLibreOffice()
	if err != nil {
		return "", err
	}

	cmd := exec.Command(bin, "--headless", "--convert-to", "pdf", "--outdir", outDir, xpsPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s convert: %w (%s)", bin, err, strings.TrimSpace(string(out)))
	}

	base := strings.TrimSuffix(filepath.Base(xpsPath), filepath.Ext(xpsPath)) + ".pdf"
	pdf := filepath.Join(outDir, base)
	if _, err := os.Stat(pdf); err != nil {
		return "", fmt.Errorf("pdf not created at %s: %w", pdf, err)
	}
	return pdf, nil
}

func lookLibreOffice() (string, error) {
	for _, name := range []string{"libreoffice", "soffice"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("libreoffice/soffice not found in PATH (needed for XPS→PDF)")
}

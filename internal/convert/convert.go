// Package convert calls headless LibreOffice (soffice) to convert Office → PDF.
package convert

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ExtFilter: the supported input formats, mapped to LibreOffice's PDF export
// filters. Excel files use the Calc filter, Word files use the Writer filter.
var ExtFilter = map[string]string{
	// Spreadsheets (Calc)
	".xlsx": "calc_pdf_Export",
	".xls":  "calc_pdf_Export",
	".xlsm": "calc_pdf_Export",
	".xlsb": "calc_pdf_Export",
	".ods":  "calc_pdf_Export",
	".csv":  "calc_pdf_Export",
	// Documents (Writer)
	".docx": "writer_pdf_Export",
	".doc":  "writer_pdf_Export",
	".docm": "writer_pdf_Export",
	".odt":  "writer_pdf_Export",
	".rtf":  "writer_pdf_Export",
}

// ToPDF runs headless LibreOffice to convert inputPath → PDF inside dir.
// The output PDF keeps the input's name (only the extension changes to .pdf).
//
// Each conversion uses its own profile (-env:UserInstallation) — by default
// LibreOffice locks its profile and allows only one instance; a per-job
// profile lets multiple conversions run in parallel.
func ToPDF(ctx context.Context, dir, inputPath, pdfFilter string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	profile := filepath.Join(dir, "lo-profile")
	cmd := exec.CommandContext(ctx, "soffice",
		"--headless", "--norestore", "--nolockcheck", "--nodefault", "--nologo",
		"-env:UserInstallation=file://"+profile,
		"--convert-to", "pdf:"+pdfFilter,
		"--outdir", dir,
		inputPath,
	)
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("timed out after %s", timeout)
	}
	if err != nil {
		return fmt.Errorf("soffice: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

package server

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"office2pdf/internal/convert"
	"office2pdf/internal/filename"
)

// handleConvert handles POST /convert. Flow:
//
//  1. Validate the request (method, multipart, file format)
//  2. Decide the download name + the internal processing name (YYYYMMDD_hhmmss_FileName)
//  3. Wait for a free slot (limit on parallel soffice processes)
//  4. Save the upload into its own job dir → convert → return the PDF
//  5. Remove the whole job dir once the response is done (defer RemoveAll)
func (a *App) handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	// --- 1. Validate the request ---

	// Reject oversized uploads as soon as we start reading the body.
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxUploadBytes)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			jsonError(w, http.StatusRequestEntityTooLarge,
				fmt.Sprintf("upload exceeds %d bytes", a.cfg.MaxUploadBytes))
			return
		}
		jsonError(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
		return
	}

	file, hdr, err := r.FormFile("file")
	if err != nil {
		jsonError(w, http.StatusBadRequest, `missing form field "file"`)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	pdfFilter, ok := convert.ExtFilter[ext]
	if !ok {
		jsonError(w, http.StatusBadRequest,
			"unsupported file type "+ext+
				" (allowed: xlsx, xls, xlsm, xlsb, ods, csv, docx, doc, docm, odt, rtf)")
		return
	}

	// --- 2. Decide the filenames ---

	// Download name: the "filename" field if present, otherwise the upload's name.
	downloadBase := strings.TrimSpace(r.FormValue("filename"))
	downloadBase = strings.TrimSuffix(downloadBase, ".pdf")
	if downloadBase == "" {
		downloadBase = strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
	}
	downloadBase = filename.Sanitize(downloadBase)

	// Internal processing name: YYYYMMDD_hhmmss_FileName (unique within its own job dir).
	internalBase := time.Now().Format("20060102_150405") + "_" + downloadBase

	// --- 3. Wait for a convert slot ---

	// Semaphore: at most cfg.Concurrency soffice processes at once; excess
	// requests queue. If the client cancels the request, bail out immediately.
	select {
	case a.sem <- struct{}{}:
		defer func() { <-a.sem }()
	case <-r.Context().Done():
		return
	}

	// --- 4. Save the file + convert ---

	// A dedicated job dir per request: holds the input, output, and LO profile.
	// RemoveAll after the response means files are deleted as soon as the
	// download finishes.
	jobDir, err := os.MkdirTemp(a.cfg.WorkDir, "job-")
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "cannot create job dir")
		return
	}
	defer os.RemoveAll(jobDir)

	inputPath := filepath.Join(jobDir, internalBase+ext)
	if err := saveUpload(inputPath, file); err != nil {
		jsonError(w, http.StatusInternalServerError, "cannot save upload: "+err.Error())
		return
	}

	pdfPath := filepath.Join(jobDir, internalBase+".pdf")
	if err := convert.ToPDF(r.Context(), jobDir, inputPath, pdfFilter, a.cfg.ConvertTimeout); err != nil {
		log.Printf("convert failed for %q: %v", hdr.Filename, err)
		jsonError(w, http.StatusInternalServerError, "conversion failed: "+err.Error())
		return
	}

	// --- 5. Return the PDF ---

	pdf, err := os.Open(pdfPath)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "converted file not found")
		return
	}
	defer pdf.Close()
	st, err := pdf.Stat()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "cannot stat output")
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
	w.Header().Set("Content-Disposition", filename.ContentDisposition(downloadBase))
	if _, err := io.Copy(w, pdf); err != nil {
		log.Printf("send failed for %s.pdf: %v", downloadBase, err)
	}
}

// saveUpload writes the upload's contents to a file on disk.
func saveUpload(path string, src io.Reader) error {
	dst, err := os.Create(path)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

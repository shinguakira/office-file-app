package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net/http"
	"sort"
	"strings"

	"office-preview/converter"
	"office-preview/pdfinfo"
)

// Sample files live under samples/docx and samples/pdf and are embedded whole
// at build time — drop a file in the folder and it shows up as a sample.
//
//go:embed samples/docx
var docxFS embed.FS

//go:embed samples/pdf
var pdfFS embed.FS

type SampleMeta struct {
	Name string        `json:"name"`
	Info *pdfinfo.Info `json:"info,omitempty"`
}

func main() {
	mux := http.NewServeMux()

	// Word (docx) feature.
	mux.HandleFunc("/api/docx/samples", handleDocxSamples)
	mux.HandleFunc("/api/docx/samples/", handleDocxSamplePreview)
	mux.HandleFunc("/api/docx/convert", handleDocxConvert)

	// PDF feature.
	mux.HandleFunc("/api/pdf/samples", handlePdfSamples)
	mux.HandleFunc("/api/pdf/samples/", handlePdfSampleFile)
	mux.HandleFunc("/api/pdf/info", handlePdfInfo)

	log.Println("Backend listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", cors(mux)))
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// listNames returns sorted regular-file names directly under dir in fsys.
func listNames(fsys fs.FS, dir string) []string {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// safeName rejects path traversal / subpaths in a sample file name.
func safeName(name string) bool {
	return name != "" && !strings.Contains(name, "/") && !strings.Contains(name, "..")
}

// ---- Word (docx) handlers -------------------------------------------------

func handleDocxSamples(w http.ResponseWriter, r *http.Request) {
	out := make([]SampleMeta, 0)
	for _, n := range listNames(docxFS, "samples/docx") {
		out = append(out, SampleMeta{Name: n})
	}
	writeJSON(w, http.StatusOK, out)
}

func handleDocxSamplePreview(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/docx/samples/")
	if !safeName(name) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid name"})
		return
	}
	data, err := docxFS.ReadFile("samples/docx/" + name)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "sample not found"})
		return
	}
	html, err := converter.ConvertDocxToHTML(bytes.NewReader(data))
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"html": html})
}

func handleDocxConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file too large"})
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no file provided"})
		return
	}
	defer file.Close()

	html, err := converter.ConvertDocxToHTML(file)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"html": html})
}

// ---- PDF handlers ---------------------------------------------------------

func handlePdfSamples(w http.ResponseWriter, r *http.Request) {
	out := make([]SampleMeta, 0)
	for _, n := range listNames(pdfFS, "samples/pdf") {
		data, err := pdfFS.ReadFile("samples/pdf/" + n)
		if err != nil {
			continue
		}
		info := pdfinfo.Extract(data)
		out = append(out, SampleMeta{Name: n, Info: &info})
	}
	writeJSON(w, http.StatusOK, out)
}

func handlePdfSampleFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/pdf/samples/")
	if !safeName(name) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid name"})
		return
	}
	data, err := pdfFS.ReadFile("samples/pdf/" + name)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "sample not found"})
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline; filename=\""+name+"\"")
	w.Write(data)
}

func handlePdfInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file too large"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no file provided"})
		return
	}
	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "only .pdf files are supported"})
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "read failed"})
		return
	}
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "not a valid PDF (missing %PDF- header)"})
		return
	}
	writeJSON(w, http.StatusOK, pdfinfo.Extract(data))
}

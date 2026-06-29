package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"office-preview/converter"
	"strings"
)

// Embed the three sample documents at compile time.
//
//go:embed samples/report.docx
var sampleReport []byte

//go:embed samples/minutes.docx
var sampleMinutes []byte

//go:embed samples/resume.docx
var sampleResume []byte

type SampleMeta struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
}

var sampleList = []SampleMeta{
	{Name: "report.docx", Label: "Business Report", Icon: "chart"},
	{Name: "minutes.docx", Label: "Meeting Minutes", Icon: "users"},
	{Name: "resume.docx", Label: "Resume / CV", Icon: "person"},
}

var sampleData = map[string][]byte{
	"report.docx":  sampleReport,
	"minutes.docx": sampleMinutes,
	"resume.docx":  sampleResume,
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/convert", handleConvert)
	mux.HandleFunc("/api/samples", handleSamplesList)
	mux.HandleFunc("/api/samples/", handleSamplePreview)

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

func handleSamplesList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, sampleList)
}

func handleSamplePreview(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/samples/")
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid name"})
		return
	}
	data, ok := sampleData[name]
	if !ok {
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

func handleConvert(w http.ResponseWriter, r *http.Request) {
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

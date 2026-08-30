package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

const (
	uploadDir = "./uploads"
	port      = ":3000"
)

func main() {
	// Create uploads directory if it doesn't exist
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", serveHome)
	http.HandleFunc("/unlock", handleUnlock)
	http.HandleFunc("/download/", handleDownload)

	fmt.Printf("Server starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func serveHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "index.html")
}

func handleUnlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB max
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	// Get file and password
	file, header, err := r.FormFile("pdf")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	password := r.FormValue("password")
	if password == "" {
		http.Error(w, "Password is required", http.StatusBadRequest)
		return
	}

	// Generate unique filenames
	timestamp := time.Now().UnixNano()
	inputPath := filepath.Join(uploadDir, fmt.Sprintf("%d_%s", timestamp, header.Filename))
	outputPath := filepath.Join(uploadDir, fmt.Sprintf("%d_unlocked_%s", timestamp, header.Filename))

	// Save uploaded file
	dst, err := os.Create(inputPath)
	if err != nil {
		http.Error(w, "Error saving file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		os.Remove(inputPath)
		http.Error(w, "Error saving file", http.StatusInternalServerError)
		return
	}

	// Decrypt PDF
	conf := model.NewDefaultConfiguration()
	conf.UserPW = password

	if err := api.DecryptFile(inputPath, outputPath, conf); err != nil {
		os.Remove(inputPath)
		http.Error(w, fmt.Sprintf("Failed to unlock PDF: %v", err), http.StatusBadRequest)
		return
	}

	// Clean up input file immediately
	os.Remove(inputPath)

	// Return download URL
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true, "downloadUrl": "/download/%s"}`, filepath.Base(outputPath))
}

func handleDownload(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(r.URL.Path)
	filePath := filepath.Join(uploadDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}

	// Serve file
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Type", "application/pdf")

	http.ServeFile(w, r, filePath)

	// Delete file after serving
	go func() {
		time.Sleep(1 * time.Second)
		os.Remove(filePath)
	}()
}

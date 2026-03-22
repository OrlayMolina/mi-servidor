package main

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ImageData holds the encoded image and its metadata
type ImageData struct {
	Name     string
	Data     string
	MimeType string
}

// PageData holds all data passed to the HTML template
type PageData struct {
	Hostname string
	Images   []ImageData
	Author   string
	Year     int
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Uso: %s <puerto> <carpeta_fotos>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Ejemplo: %s 8000 ./fotos\n", os.Args[0])
		os.Exit(1)
	}

	port := os.Args[1]
	folder := os.Args[2]

	// Verify folder exists
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: la carpeta '%s' no existe.\n", folder)
		os.Exit(1)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handleImages(w, r, folder)
	})

	fmt.Printf("Servidor de imágenes iniciado en puerto %s\n", port)
	fmt.Printf("Carpeta de imágenes: %s\n", folder)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleImages(w http.ResponseWriter, r *http.Request, folder string) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "desconocido"
	}

	// Read all entries in the folder
	entries, err := os.ReadDir(folder)
	if err != nil {
		http.Error(w, "Error leyendo la carpeta de imágenes: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Filter only valid image files (.jpg, .jpeg, .png)
	var validFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
			validFiles = append(validFiles, entry.Name())
		}
	}

	if len(validFiles) == 0 {
		http.Error(w, "No se encontraron imágenes en la carpeta especificada.", http.StatusNotFound)
		return
	}

	// Seed random and shuffle to avoid repetition
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Shuffle slice to get unique random selection
	rng.Shuffle(len(validFiles), func(i, j int) {
		validFiles[i], validFiles[j] = validFiles[j], validFiles[i]
	})

	// Pick a random number of images (1 to total count)
	count := rng.Intn(len(validFiles)) + 1
	selected := validFiles[:count]

	// Encode selected images to Base64
	var images []ImageData
	for _, name := range selected {
		path := filepath.Join(folder, name)
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("Error leyendo imagen %s: %v", name, err)
			continue
		}

		ext := strings.ToLower(filepath.Ext(name))
		mimeType := "image/jpeg"
		if ext == ".png" {
			mimeType = "image/png"
		}

		encoded := base64.StdEncoding.EncodeToString(data)
		images = append(images, ImageData{
			Name:     name,
			Data:     encoded,
			MimeType: mimeType,
		})
	}

	// Parse and execute the HTML template
	tmpl, err := template.ParseFiles("template.tmpl")
	if err != nil {
		http.Error(w, "Error cargando plantilla HTML: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pageData := PageData{
		Hostname: hostname,
		Images:   images,
		Author:   "Orlay Andres Molina Gomez",
		Year:     time.Now().Year(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, pageData); err != nil {
		log.Printf("Error ejecutando plantilla: %v", err)
	}
}

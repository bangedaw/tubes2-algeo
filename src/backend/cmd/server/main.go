package main

import (
	"encoding/json"
	"fmt"
	stdimage "image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/IRK-23/algeo2-boelangoesonk/internal/api"
	"github.com/IRK-23/algeo2-boelangoesonk/internal/books"
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

// Struktur Data untuk Mapper
type BookEntry struct {
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

// Global Variables untuk Model
var (
	pcaModel *image.PCAModel
	lsaModel *text.LSAModel
)

// Menentukan lokasi folder data
func resolveDataRoot() string {
	candidates := []string{
		"../../data", "data", "./", "/data",
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			if _, err := os.Stat(filepath.Join(path, "mapper.json")); err == nil {
				return path
			}
		}
	}
	return "/data" // Default untuk Docker volume
}

// Fungsi Load Data (Membaca file gambar dan teks)
func loadData(dataRoot string) (map[string]stdimage.Image, map[string]string, error) {
	mapperPath := filepath.Join(dataRoot, "mapper.json")
	content, err := os.ReadFile(mapperPath)
	if err != nil {
		return nil, nil, err
	}

	var mapper map[string]BookEntry
	if err := json.Unmarshal(content, &mapper); err != nil {
		return nil, nil, err
	}

	images := make(map[string]stdimage.Image)
	docContents := make(map[string]string)

	fmt.Printf("[LOADER] Memuat %d entri dari mapper...\n", len(mapper))
	
	for _, entry := range mapper {
		// 1. Load Image
		img, err := image.LoadImage(filepath.Join(dataRoot, entry.Cover))
		if err == nil {
			images[filepath.Base(entry.Cover)] = img
		}

		// 2. Load Text
		txtPath := filepath.Join(dataRoot, entry.Txt)
		txtBytes, err := os.ReadFile(txtPath)
		if err == nil {
			filename := filepath.Base(entry.Txt)
			docContents[filename] = string(txtBytes)
		}
	}
	return images, docContents, nil
}

// Inisialisasi Model (Cek Cache atau Train Ulang)
func initModels(dataRoot string) error {
	cacheDir := filepath.Join(dataRoot, "cache")
	
	// --- 1. PCA Model ---
	log.Println("[INIT] Mencoba memuat model PCA dari cache...")
	var err error
	pcaModel, err = image.LoadModel(cacheDir)
	if err == nil {
		log.Println("[INIT] Model PCA berhasil dimuat dari cache.")
	} else {
		log.Printf("[INIT] Cache PCA miss (%v). Memulai training...", err)
		
		// Load data hanya jika perlu training
		imagesMap, _, errLoad := loadData(dataRoot)
		if errLoad != nil {
			return fmt.Errorf("gagal load data gambar: %v", errLoad)
		}
		
		if len(imagesMap) > 0 {
			X, filenames := image.CreateDataMatrix(imagesMap)
			k := 100 // Jumlah komponen PCA
			if len(imagesMap) < k { k = len(imagesMap) }
			
			log.Printf("[TRAIN] Melatih PCA dengan k=%d...", k)
			pcaModel, err = image.TrainPCA(X, k)
			if err != nil {
				return fmt.Errorf("training PCA gagal: %v", err)
			}
			pcaModel.Filenames = filenames
			
			// Save to cache
			if err := pcaModel.SaveModel(cacheDir); err != nil {
				log.Printf("[WARN] Gagal menyimpan cache PCA: %v", err)
			}
		}
	}

	// --- 2. LSA Model ---
	log.Println("[INIT] Mencoba memuat model LSA dari cache...")
	lsaModel, err = text.LoadModel(cacheDir)
	if err == nil {
		log.Println("[INIT] Model LSA berhasil dimuat dari cache.")
	} else {
		log.Printf("[INIT] Cache LSA miss (%v). Memulai training...", err)
		
		_, docContents, errLoad := loadData(dataRoot)
		if errLoad != nil {
			return fmt.Errorf("gagal load data teks: %v", errLoad)
		}

		if len(docContents) > 0 {
			k := 200 // Jumlah topik LSA
			if len(docContents) < k { k = len(docContents) }
			
			log.Printf("[TRAIN] Melatih LSA dengan k=%d...", k)
			lsaModel, err = text.TrainLSA(docContents, k)
			if err != nil {
				return fmt.Errorf("training LSA gagal: %v", err)
			}
			
			// Save to cache
			if err := lsaModel.SaveModel(cacheDir); err != nil {
				log.Printf("[WARN] Gagal menyimpan cache LSA: %v", err)
			}
		}
	}

	return nil
}

func main() {
	dataRoot := resolveDataRoot()
	log.Printf("[INFO] Root Data: %s", dataRoot)

	// 1. Inisialisasi Model (LSA & PCA)
	// Langkah ini penting agar variabel global lsaModel dan pcaModel terisi
	if err := initModels(dataRoot); err != nil {
		// Jangan fatal jika hanya development, tapi sebaiknya fatal di production
		log.Printf("[ERROR] Init models failed: %v", err)
	}

	// 2. Setup Repository
	repo, err := books.NewRepository(dataRoot)
	if err != nil {
		log.Fatalf("[FATAL] Gagal membuat repository buku: %v", err)
	}

	// 3. Setup Router
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 4. Register Routes
	// PERBAIKAN: Mengirimkan 4 argumen sesuai definisi di routes.go
	api.RegisterRoutes(r, repo, lsaModel, pcaModel)

	// 5. Static Files untuk Cover Buku
	r.Static("/covers", filepath.Join(dataRoot, "covers"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("[SERVER] Berjalan di port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
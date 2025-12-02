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

type BookEntry struct {
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

// Global Variables
var (
	pcaModel *image.PCAModel
	lsaModel *text.LSAModel
)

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
	return "/data"
}

// Return 2 maps: Images, ContentPure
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
	docContentsPure := make(map[string]string)

	fmt.Printf("[LOADER] Memuat %d entri dari mapper...\n", len(mapper))
	
	for id, entry := range mapper {
		// 1. Load Image
		imgPath := filepath.Join(dataRoot, entry.Cover)
		img, err := image.LoadImage(imgPath)
		if err == nil {
			images[filepath.Base(entry.Cover)] = img
		}

		// 2. Load Text
		txtPath := filepath.Join(dataRoot, entry.Txt)
		txtBytes, err := os.ReadFile(txtPath)
		if err == nil {
			pure := string(txtBytes)
			docContentsPure[id] = pure
		}
	}
	return images, docContentsPure, nil
}

func initModels(dataRoot string) error {
	baseCacheDir := filepath.Join(dataRoot, "cache")

	// --- 1. PCA Model ---
	pcaCacheDir := filepath.Join(baseCacheDir, "pca")
	log.Println("[INIT] Memuat PCA Model...")

	var err error
	pcaModel, err = image.LoadModel(pcaCacheDir)

	// Variable penampung data jika training diperlukan
	var imagesMap map[string]stdimage.Image
	var pureDocs map[string]string
	dataLoaded := false

	if err != nil {
		log.Printf("[INIT] Cache PCA miss. Loading data...")
		imagesMap, pureDocs, err = loadData(dataRoot)
		if err != nil {
			return err
		}
		dataLoaded = true

		if len(imagesMap) > 0 {
			X, filenames := image.CreateDataMatrix(imagesMap)
			k := 100
			if len(imagesMap) < k {
				k = len(imagesMap)
			}

			log.Printf("[TRAIN] Melatih PCA (k=%d)...", k)
			pcaModel, err = image.TrainPCA(X, k)
			if err != nil {
				return err
			}
			pcaModel.Filenames = filenames
			pcaModel.SaveModel(pcaCacheDir)
		}
	}

	// --- 2. LSA Model (Pure Content) ---
	// Kita gunakan satu folder cache utama untuk LSA
	lsaCacheDir := filepath.Join(baseCacheDir, "lsa_pure")
	log.Println("[INIT] Memuat LSA Model (Pure)...")
	
	lsaModel, err = text.LoadModel(lsaCacheDir)
	if err != nil {
		log.Printf("[INIT] Cache LSA Pure miss. Training...")
		if !dataLoaded {
			_, pureDocs, err = loadData(dataRoot)
			if err != nil { return err }
		}

		if len(pureDocs) > 0 {
			k := 200
			if len(pureDocs) < k { k = len(pureDocs) }
			log.Printf("[TRAIN] Melatih LSA Pure Content (k=%d)...", k)
			lsaModel, err = text.TrainLSA(pureDocs, k)
			if err != nil { return err }
			lsaModel.SaveModel(lsaCacheDir)
		}
	}

	return nil
}

func main() {
	dataRoot := resolveDataRoot()
	log.Printf("[INFO] Root Data: %s", dataRoot)

	if err := initModels(dataRoot); err != nil {
		log.Printf("[ERROR] Init models failed: %v", err)
	}

	repo, err := books.NewRepository(dataRoot)
	if err != nil {
		log.Fatalf("[FATAL] Gagal membuat repository: %v", err)
	}

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Register Routes dengan 2 Model LSA
	api.RegisterRoutes(r, repo, lsaModel, pcaModel)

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

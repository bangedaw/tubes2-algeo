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
	pcaModel     *image.PCAModel
	lsaModelText *text.LSAModel // Untuk Search By Text (Title Boosted)
	lsaModelDoc  *text.LSAModel // Untuk Search By Document (Pure Content)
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

// Return 3 maps: Images, ContentForTextSearch (Boosted), ContentForDocSearch (Pure)
func loadData(dataRoot string) (map[string]stdimage.Image, map[string]string, map[string]string, error) {
	mapperPath := filepath.Join(dataRoot, "mapper.json")
	content, err := os.ReadFile(mapperPath)
	if err != nil {
		return nil, nil, nil, err
	}

	var mapper map[string]BookEntry
	if err := json.Unmarshal(content, &mapper); err != nil {
		return nil, nil, nil, err
	}

	images := make(map[string]stdimage.Image)

	docContentsText := make(map[string]string)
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
			rawContent := string(txtBytes)

			// A. Versi Boosted (3x Judul) - Untuk Query Text Pendek
			boosted := fmt.Sprintf("%s %s %s \n %s", entry.Title, entry.Title, entry.Title, rawContent)
			docContentsText[id] = boosted

			// B. Versi Pure - Untuk Query Dokumen
			pure := fmt.Sprintf("%s", rawContent)
			docContentsPure[id] = pure
		}
	}
	return images, docContentsText, docContentsPure, nil
}

func initModels(dataRoot string) error {
	baseCacheDir := filepath.Join(dataRoot, "cache")

	// --- 1. PCA Model ---
	pcaCacheDir := filepath.Join(baseCacheDir, "pca")
	log.Println("[INIT] Memuat PCA Model...")

	var err error
	pcaModel, err = image.LoadModel(pcaCacheDir)

	// Kita butuh data mentah jika salah satu model perlu di-train
	var imagesMap map[string]stdimage.Image
	var textDocs, pureDocs map[string]string
	dataLoaded := false

	if err != nil {
		log.Printf("[INIT] Cache PCA miss. Loading data...")
		imagesMap, textDocs, pureDocs, err = loadData(dataRoot)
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

	// --- 2. LSA Model (Text Search - Title Boosted) ---
	lsaTextCacheDir := filepath.Join(baseCacheDir, "lsa_text")
	log.Println("[INIT] Memuat LSA Text Model...")

	lsaModelText, err = text.LoadModel(lsaTextCacheDir)
	if err != nil {
		log.Printf("[INIT] Cache LSA Text miss. Training...")
		if !dataLoaded {
			imagesMap, textDocs, pureDocs, err = loadData(dataRoot)
			if err != nil {
				return err
			}
			dataLoaded = true
		}

		if len(textDocs) > 0 {
			k := 200
			if len(textDocs) < k {
				k = len(textDocs)
			}
			log.Printf("[TRAIN] Melatih LSA Text (Boosted)...")
			lsaModelText, err = text.TrainLSA(textDocs, k)
			if err != nil {
				return err
			}
			lsaModelText.SaveModel(lsaTextCacheDir)
		}
	}

	// --- 3. LSA Model (Doc Search - Pure Content) ---
	lsaDocCacheDir := filepath.Join(baseCacheDir, "lsa_doc")
	log.Println("[INIT] Memuat LSA Document Model...")

	lsaModelDoc, err = text.LoadModel(lsaDocCacheDir)
	if err != nil {
		log.Printf("[INIT] Cache LSA Doc miss. Training...")
		if !dataLoaded {
			_, _, pureDocs, err = loadData(dataRoot)
			if err != nil {
				return err
			}
		}

		if len(pureDocs) > 0 {
			k := 200
			if len(pureDocs) < k {
				k = len(pureDocs)
			}
			log.Printf("[TRAIN] Melatih LSA Document (Pure)...")
			lsaModelDoc, err = text.TrainLSA(pureDocs, k)
			if err != nil {
				return err
			}
			lsaModelDoc.SaveModel(lsaDocCacheDir)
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
	api.RegisterRoutes(r, repo, lsaModelText, lsaModelDoc, pcaModel)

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

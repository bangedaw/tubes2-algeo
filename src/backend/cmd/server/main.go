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
	"sort"
	"strings"
	"time"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/image"
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
	"github.com/IRK-23/algeo2-boelangoesonk/pkg/text"
)

// ---------------------------------------------------------
// STRUKTUR DATA
// ---------------------------------------------------------

type BookEntry struct {
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

// SearchResult menampung hasil gabungan text search
type SearchResult struct {
	DocID        string
	Title        string
	ContentScore float64 // Dari LSA
	TitleScore   float64 // Dari String Matching
	FinalScore   float64 // Weighted Sum
}

// ---------------------------------------------------------
// DATA LOADING
// ---------------------------------------------------------

func resolveDataRoot() string {
	candidates := []string{
		"../../data", "data", "./",
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			if _, err := os.Stat(filepath.Join(path, "mapper.json")); err == nil {
				return path
			}
		}
	}
	return "../../data"
}

// Memuat data dan memisahkan antara Konten (untuk LSA) dan Judul (untuk Title Matching)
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
	docContents := make(map[string]string)
	docTitles := make(map[string]string)

	fmt.Printf("[INFO] Memuat %d data dari mapper...\n", len(mapper))
	count := 0

	for _, entry := range mapper {
		// 1. Image
		img, err := image.LoadImage(filepath.Join(dataRoot, entry.Cover))
		if err == nil {
			images[filepath.Base(entry.Cover)] = img
		}

		// 2. Text & Title (DIPISAH)
		txtPath := filepath.Join(dataRoot, entry.Txt)
		txtBytes, err := os.ReadFile(txtPath)
		if err == nil {
			filename := filepath.Base(entry.Txt)

			// Simpan Konten Murni untuk LSA
			docContents[filename] = string(txtBytes)

			// Simpan Judul untuk Title Search
			docTitles[filename] = entry.Title
		}

		count++
		if count%100 == 0 {
			fmt.Printf("... %d data termuat\n", count)
		}
	}

	return images, docContents, docTitles, nil
}

// ---------------------------------------------------------
// LOGIKA PENCARIAN HYBRID (TEXT)
// ---------------------------------------------------------

func calculateTitleScore(query, title string) float64 {
	query = strings.ToLower(query)
	title = strings.ToLower(title)

	// 1. Exact Match (Bobot Tertinggi)
	if query == title {
		return 1.0
	}

	// 2. Contains Match (Query ada di dalam Judul)
	if strings.Contains(title, query) {
		return 0.8 + (float64(len(query)) / float64(len(title)) * 0.2)
	}

	// 3. Reverse Contains
	if strings.Contains(query, title) {
		return 0.8
	}

	// 4. Word Overlap
	qWords := strings.Fields(query)
	tWords := strings.Fields(title)
	matchCount := 0
	for _, qw := range qWords {
		for _, tw := range tWords {
			if qw == tw {
				matchCount++
				break
			}
		}
	}

	if len(qWords) > 0 {
		return float64(matchCount) / float64(len(qWords)) * 0.5
	}

	return 0.0
}

func runHybridTextSearch(model *text.LSAModel, docTitles map[string]string, query string, topK int) {
	fmt.Printf("\n[TEST TEXT] Pencarian Hybrid untuk: \"%s\"\n", query)

	// 1. Hitung Vector Query LSA
	queryVec, err := model.QueryDocument(query)
	if err != nil {
		log.Printf("Gagal memproses query LSA: %v", err)
		return
	}

	var results []SearchResult

	// 2. Iterasi semua dokumen
	n := model.DocumentEmbeddings.Rows()

	for i := 0; i < n; i++ {
		docID := model.IndexToDoc[i]
		title := docTitles[docID]

		// Content Score (LSA)
		docVec := model.DocumentEmbeddings.GetRow(i)
		contentScore := matrix.CosineSimilarity(queryVec, docVec)

		// Title Score (String Matching)
		titleScore := calculateTitleScore(query, title)

		// Final Score (Bobot: Title 70%, Content 30%)
		finalScore := (titleScore * 0.7) + (contentScore * 0.3)

		// Boost jika title match kuat
		if titleScore > 0.9 {
			finalScore += 0.5
		}

		results = append(results, SearchResult{
			DocID:        docID,
			Title:        title,
			ContentScore: contentScore,
			TitleScore:   titleScore,
			FinalScore:   finalScore,
		})
	}

	// 3. Sorting Descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].FinalScore > results[j].FinalScore
	})

	// 4. Tampilkan Hasil
	for i := 0; i < topK && i < len(results); i++ {
		res := results[i]
		fmt.Printf("  %d. [%s] %s\n", i+1, res.DocID, res.Title)
		fmt.Printf("     Final: %.4f | Title Match: %.2f | Content Sim: %.4f\n",
			res.FinalScore, res.TitleScore, res.ContentScore)
	}
}

// ---------------------------------------------------------
// LOGIKA PENCARIAN IMAGE (PCA)
// ---------------------------------------------------------

func runImageTest(imagesMap map[string]stdimage.Image) {
	fmt.Println("\n==================================================")
	fmt.Println("    TESTING 1: IMAGE PROCESSING (PCA)             ")
	fmt.Println("==================================================")

	// 1. Preprocessing
	fmt.Println("[INFO] Melakukan preprocessing (Resize -> Grayscale -> Vectorize)...")
	preprocessStart := time.Now()

	X, filenames := image.CreateDataMatrix(imagesMap)
	if X == nil {
		log.Println("[ERROR] Gagal membuat matriks data gambar.")
		return
	}

	rows, cols := X.Shape()
	fmt.Printf("[INFO] Matriks Data: %d fitur x %d sampel (Waktu: %v)\n", rows, cols, time.Since(preprocessStart))

	// 2. Training PCA
	k := 200
	if len(imagesMap) < k {
		k = len(imagesMap)
	}
	fmt.Printf("[INFO] Melatih model PCA dengan k=%d...\n", k)

	trainStart := time.Now()
	model, err := image.TrainPCA(X, k)
	if err != nil {
		log.Printf("[ERROR] Training PCA gagal: %v\n", err)
		return
	}
	model.Filenames = filenames // Simpan referensi nama file
	fmt.Printf("[SUKSES] Model PCA dilatih dalam %v\n", time.Since(trainStart))

	// 3. Test Search (Self-Test dengan gambar pertama)
	if len(filenames) > 0 {
		queryFilename := filenames[0]
		queryImage := imagesMap[queryFilename]
		fmt.Printf("\n[TEST IMAGE] Pencarian Gambar Query: %s\n", queryFilename)

		queryCoeffs := model.ProjectQuery(queryImage)
		results := model.FindSimilarImages(queryCoeffs, 5)

		for i, res := range results {
			fmt.Printf("  %d. %s | Similarity: %.2f%%\n", i+1, res.Filename, res.Similarity)
		}
	}
}

// ---------------------------------------------------------
// MAIN PROGRAM
// ---------------------------------------------------------

func main() {
	dataRoot := resolveDataRoot()
	fmt.Printf("[INFO] Root Data: %s\n", dataRoot)

	// Load Data
	imagesMap, docContents, docTitles, err := loadData(dataRoot)
	if err != nil {
		log.Fatalf("[FATAL] Gagal load data: %v", err)
	}

	fmt.Printf("[INFO] Total Dokumen: %d | Total Gambar: %d\n", len(docContents), len(imagesMap))

	// --- 1. IMAGE PROCESSING (PCA) ---
	if len(imagesMap) > 0 {
		runImageTest(imagesMap)
	} else {
		fmt.Println("[SKIP] Tidak ada data gambar untuk testing PCA.")
	}

	// --- 2. TEXT PROCESSING (HYBRID LSA) ---
	if len(docContents) > 0 {
		fmt.Println("\n==================================================")
		fmt.Println("    TESTING 2: TEXT PROCESSING (HYBRID LSA)       ")
		fmt.Println("==================================================")

		k := 200
		if len(docContents) < k {
			k = len(docContents)
		}

		fmt.Printf("[INFO] Melatih LSA pada KONTEN buku (k=%d)...\n", k)
		start := time.Now()
		// Latih hanya dengan KONTEN
		model, err := text.TrainLSA(docContents, k)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("[SUKSES] Training Text selesai dalam %v\n", time.Since(start))

		// Test Case 1: Exact Title Match (Should match perfectly via TitleScore)
		query1 := "The Expedition of Humphry Clinker"
		runHybridTextSearch(model, docTitles, query1, 5)

		// Test Case 2: Topic/Content Search (Should match via ContentScore)
		query2 := "makan nasi pake kuah ayam kecap"
		runHybridTextSearch(model, docTitles, query2, 5)
	}
}

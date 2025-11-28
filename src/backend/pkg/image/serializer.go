package image

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

type pcaMetadata struct {
	MeanVector []float64 `json:"mean_vector"`
	Filenames  []string  `json:"filenames"`
}

// SaveModel saves the PCA model components to the specified directory.
func (model *PCAModel) SaveModel(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 1. Save Metadata (Mean Vector & Filenames)
	meta := pcaMetadata{
		MeanVector: model.MeanVector,
		Filenames:  model.Filenames,
	}
	metaPath := filepath.Join(dir, "pca_metadata.json")
	metaFile, err := os.Create(metaPath)
	if err != nil {
		return err
	}
	defer metaFile.Close()
	if err := json.NewEncoder(metaFile).Encode(meta); err != nil {
		return err
	}

	// 2. Save EigenFaces Matrix (Binary)
	if err := model.EigenFaces.SaveBinary(filepath.Join(dir, "pca_eigenfaces.bin")); err != nil {
		return err
	}

	// 3. Save Projected Data (Binary)
	if err := model.ProjectedData.SaveBinary(filepath.Join(dir, "pca_projected.bin")); err != nil {
		return err
	}

	return nil
}

// LoadModel loads the PCA model from the specified directory.
func LoadModel(dir string) (*PCAModel, error) {
	// 1. Load Metadata
	metaPath := filepath.Join(dir, "pca_metadata.json")
	metaFile, err := os.Open(metaPath)
	if err != nil {
		return nil, err
	}
	defer metaFile.Close()

	var meta pcaMetadata
	if err := json.NewDecoder(metaFile).Decode(&meta); err != nil {
		return nil, err
	}

	// 2. Load Matrices
	eigenFaces, err := matrix.LoadBinary(filepath.Join(dir, "pca_eigenfaces.bin"))
	if err != nil {
		return nil, err
	}

	projectedData, err := matrix.LoadBinary(filepath.Join(dir, "pca_projected.bin"))
	if err != nil {
		return nil, err
	}

	return &PCAModel{
		MeanVector:    meta.MeanVector,
		EigenFaces:    eigenFaces,
		ProjectedData: projectedData,
		Filenames:     meta.Filenames,
	}, nil
}
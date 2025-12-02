package text

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

type lsaMetadata struct {
	K              int            `json:"k"`
	TermToIndex    map[string]int `json:"term_to_index"`
	IndexToTerm    map[int]string `json:"index_to_term"`
	DocToIndex     map[string]int `json:"doc_to_index"`
	IndexToDoc     map[int]string `json:"index_to_doc"`
	SingularValues []float64      `json:"singular_values"`
	IDF 		   []float64	  `json:"idf"`
}

func (lsa *LSAModel) SaveModel(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 1. Metadata
	meta := lsaMetadata{
		K:              lsa.K,
		TermToIndex:    lsa.TermToIndex,
		IndexToTerm:    lsa.IndexToTerm,
		DocToIndex:     lsa.DocToIndex,
		IndexToDoc:     lsa.IndexToDoc,
		SingularValues: lsa.SVD.S,
		IDF:			lsa.IDF,
	}
	
	metaFile, err := os.Create(filepath.Join(dir, "lsa_metadata.json"))
	if err != nil {
		return err
	}
	defer metaFile.Close()
	if err := json.NewEncoder(metaFile).Encode(meta); err != nil {
		return err
	}

	// 2. Matrices
	if err := lsa.DocumentEmbeddings.SaveBinary(filepath.Join(dir, "lsa_doc_embeddings.bin")); err != nil {
		return err
	}
	if err := lsa.TermEmbeddings.SaveBinary(filepath.Join(dir, "lsa_term_embeddings.bin")); err != nil {
		return err
	}
	// We need SVD.U for projecting queries
	if err := lsa.SVD.U.SaveBinary(filepath.Join(dir, "lsa_u_matrix.bin")); err != nil {
		return err
	}
	// SVD.V is optional if we have document embeddings, but good to keep for completeness
	if err := lsa.SVD.V.SaveBinary(filepath.Join(dir, "lsa_v_matrix.bin")); err != nil {
		return err
	}

	return nil
}

func LoadModel(dir string) (*LSAModel, error) {
	// 1. Metadata
	metaFile, err := os.Open(filepath.Join(dir, "lsa_metadata.json"))
	if err != nil {
		return nil, err
	}
	defer metaFile.Close()

	var meta lsaMetadata
	if err := json.NewDecoder(metaFile).Decode(&meta); err != nil {
		return nil, err
	}

	// 2. Matrices
	docEmb, err := matrix.LoadBinary(filepath.Join(dir, "lsa_doc_embeddings.bin"))
	if err != nil { return nil, err }
	
	termEmb, err := matrix.LoadBinary(filepath.Join(dir, "lsa_term_embeddings.bin"))
	if err != nil { return nil, err }

	uMatrix, err := matrix.LoadBinary(filepath.Join(dir, "lsa_u_matrix.bin"))
	if err != nil { return nil, err }

	vMatrix, err := matrix.LoadBinary(filepath.Join(dir, "lsa_v_matrix.bin"))
	if err != nil { return nil, err }

	// Reconstruct SVD Result
	svd := &matrix.SVDResult{
		U:              uMatrix,
		S:              meta.SingularValues,
		V:              vMatrix,
		SingularMatrix: matrix.Diagonal(meta.SingularValues),
	}

	return &LSAModel{
		SVD:                svd,
		K:                  meta.K,
		TermToIndex:        meta.TermToIndex,
		IndexToTerm:        meta.IndexToTerm,
		DocToIndex:         meta.DocToIndex,
		IndexToDoc:         meta.IndexToDoc,
		DocumentEmbeddings: docEmb,
		TermEmbeddings:     termEmb,
		IDF:				meta.IDF,
	}, nil
}
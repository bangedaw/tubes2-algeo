package matrix

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// SaveBinary saves the matrix to a binary file.
// Format: [Rows(int64)][Cols(int64)][Data(float64...)]
func (m *Matrix) SaveBinary(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// Write Dimensions
	if err := binary.Write(f, binary.LittleEndian, int64(m.rows)); err != nil {
		return err
	}
	if err := binary.Write(f, binary.LittleEndian, int64(m.cols)); err != nil {
		return err
	}

	// Write Data Row by Row to ensure contiguity (handle stride)
	for i := 0; i < m.rows; i++ {
		row := m.data[i*m.stride : i*m.stride+m.cols]
		if err := binary.Write(f, binary.LittleEndian, row); err != nil {
			return err
		}
	}

	return nil
}

// LoadBinary loads a matrix from a binary file.
func LoadBinary(path string) (*Matrix, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var rows, cols int64
	if err := binary.Read(f, binary.LittleEndian, &rows); err != nil {
		return nil, err
	}
	if err := binary.Read(f, binary.LittleEndian, &cols); err != nil {
		return nil, err
	}

	m := New(int(rows), int(cols))
	// Data in New() is contiguous, so we can read directly into m.data
	if err := binary.Read(f, binary.LittleEndian, m.data); err != nil {
		if err == io.EOF {
			// This might happen if file is truncated/corrupt
			return nil, fmt.Errorf("unexpected EOF while reading matrix data")
		}
		return nil, err
	}

	return m, nil
}
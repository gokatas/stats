package main

import "fmt"

// Matrix is a generic data structure.
type Matrix[T Number] struct {
	Rows int
	Cols int
	data []T
}

func NewMatrix[T Number](rows, cols int) (*Matrix[T], error) {
	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("bad dimensions: %d/%d", rows, cols)
	}
	return &Matrix[T]{
		Rows: rows,
		Cols: cols,
		data: make([]T, rows*cols),
	}, nil
}

// Set updates the element at row, col. NOTE: ignoring bounds validation
// for simplicity - see At below for more robust implementation.
func (m *Matrix[T]) Set(row, col int, val T) {

	i := (row * m.Cols) + col
	m.data[i] = val
}

// At returns the element at (row, col) or an error if out of bounds.
func (m *Matrix[T]) At(row, col int) (T, error) {
	i, err := m.index(row, col)
	if err != nil {
		var zero T
		return zero, err
	}
	return m.data[i], nil
}

// index validates 2D coordinates and converts them to a 1D slice index.
func (m *Matrix[T]) index(row, col int) (int, error) {
	if row < 0 || row >= m.Rows || col < 0 || col >= m.Cols {
		return 0, fmt.Errorf("index out of bounds: (%d, %d) for matrix of size %dx%d", row, col, m.Rows, m.Cols)
	}
	return (row * m.Cols) + col, nil
}

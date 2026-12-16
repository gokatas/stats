package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	fmt.Println(Relu(1.2))
	fmt.Println(Relu(-5))
	fmt.Println(Relu(time.February))

	m, err := NewMatrix[float64](5, 2)
	if err != nil {
		log.Fatal(err)
	}
	m.Set(2, 1, 7)
	fmt.Println(m)
	fmt.Println(m.At(2, 1))
}

type Number interface {
	~int | ~float64
}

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

// index validates 2D coordinates and converts them to a 1D slice index.
func (m *Matrix[T]) index(row, col int) (int, error) {
	if row < 0 || row >= m.Rows || col < 0 || col >= m.Cols {
		return 0, fmt.Errorf("index out of bounds: (%d, %d) for matrix of size %dx%d", row, col, m.Rows, m.Cols)
	}
	return (row * m.Cols) + col, nil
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

// Set updates the element at (row, col) or returns an error if out of bounds.
func (m *Matrix[T]) Set(row, col int, val T) error {
	i, err := m.index(row, col)
	if err != nil {
		return err
	}
	m.data[i] = val
	return nil
}

// T is a "type constraint" (not a new type)
func Relu[T Number](v T) T {
	if v < 0 {
		return 0
	}

	return v
}

func ReluInt(i int) int {
	if i < 0 {
		return 0
	}

	return i
}

func ReluFloat64(f float64) float64 {
	if f < 0 {
		return 0
	}

	return f
}

package main

// Number represents any type that is an int or a float64
// or is based on an int or a float64, like time.Month.
type Number interface {
	~int | ~float64
}

// Relu is a generic function replacing two functions below.
// T is a "type constraint" (not a new type).
func Relu[T Number](v T) T {
	if v < 0 {
		return 0
	}

	return v
}

// func ReluInt(i int) int {
// 	if i < 0 {
// 		return 0
// 	}
//
// 	return i
// }

// func ReluFloat64(f float64) float64 {
// 	if f < 0 {
// 		return 0
// 	}
//
// 	return f
// }

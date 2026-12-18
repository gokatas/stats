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

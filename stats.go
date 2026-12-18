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

	m, err := NewMatrix[int](3, 2)
	if err != nil {
		log.Fatal(err)
	}
	m.Set(2, 1, 7)
	fmt.Printf("%#v\n", m)
	fmt.Println(m.At(2, 1))
}

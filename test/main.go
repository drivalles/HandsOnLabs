package main

import (
	"fmt"
	"math"
)

func main() {
	Welcome()
	SerieFibonacci()
}

func Welcome() {
	fmt.Println("Hello World")

	var name string = "Adrian"
	var lastname string = "del Valle"
	var age string = "43"
	var gender string = "M"

	fmt.Println("Name: " + name + "\n" +
		"Lastname " + lastname + "\n" +
		"Age: " + age + "\n" +
		"Gender: " + gender + "\n")
}

func SerieFibonacci() {

	var sum []int

	for i := 0; i < 20; i++ {
		if i == 0 || i == 1 {
			sum = append(sum, i)
		} else {
			sum = append(sum, sum[i-1]+sum[i-2])
		}
	}

	// for i := 0; i < len(sum); i++ {
	// 	fmt.Println(strconv.Itoa(sum[i]) + " ")
	// }
	// fmt.Printf("sum: %v\n", sum)

	fmt.Printf("SerieFibonacci %v\n", sum)

	fmt.Printf("%.1f", math.Log2(128))



	// triangulo de pascal
	// Fila 0:               1
	// Fila 1:             1   1
	// Fila 2:           1   2   1
	// Fila 3:         1   3   3   1
	// Fila 4:       1   4   6   4   1
	// Fila 5:     1   5  10  10   5   1
	// Fila 6:   1   6  15  20  15   6   1
	// Fila 7: 1   7  21  35  35  21   7   1
	// Fila 8:1   8  28  56  70  56  28   8   1
	// Fila 9:1  9  36  84 126 126  84  36   9   1





	
	


}

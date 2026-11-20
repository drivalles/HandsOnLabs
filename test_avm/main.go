package main

import (
	"fmt"
)

func main() {

	// ========================
	//WELCOME
	// ========================

	//Println("Hello World")
	//SerieFibonacci()

	// ========================
	// SLICES
	// ========================

	//**********************************
	// nums := []int{4, 9, 2, 7, 5, 1}
	// max := nums[0]

	// for i := 0; i < len(nums); i++ {
	// 	if nums[i] > max {
	// 		max = nums[i]
	// 	}
	// }

	// fmt.Println("El máximo es ", max)

	//**********************************
	// integers := []int{1, 2, 3, 4, 5, 6}
	// inverted := make([]int, 0)

	// for i := len(integers) - 1; i >= 0; i-- {
	// 	inverted = append(inverted, integers[i])
	// }

	// fmt.Println("Listado invertido ", inverted)

	//**********************************
	// numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	// pares := 0
	// impares := 0

	// for i := 0; i < len(numbers); i++ {
	// 	if numbers[i]%2 == 0 {
	// 		pares++
	// 	} else {
	// 		impares++
	// 	}
	// }

	// fmt.Println("Pares: ", pares, "Impares: ", impares)

	//**********************************
	// myslice := make([]string, 0)

	// myslice = append(myslice, "Adrian")
	// myslice = append(myslice, "Bertha")
	// myslice = append(myslice, "Gilberto")
	// myslice = append(myslice, "Mario")

	// fmt.Println(myslice)

	//**********************************
	// myslice := []int{5, 12, 8, 20, 3, 15, 60, 87, 3, 1, 0, 54}
	// mayores10 := make([]int, 0)

	// for i := 0; i < len(myslice); i++ {
	// 	if myslice[i] > 10 {
	// 		mayores10 = append(mayores10, myslice[i])
	// 	}
	// }

	// fmt.Println(mayores10)

	//**********************************
	// colores := []string{"rojo", "verde", "azul", "amarillo"}

	// fmt.Println("Colores completos ", colores)

	// for i := 0; i < len(colores); i++ {
	// 	if colores[i] == "azul" {
	// 		colores = myDelete(colores, i)
	// 	}
	// }

	// fmt.Println("Eliminados ", colores)

	//**********************************
	// sliceOrg := []int{1, 2, 3}
	// sliceOrgCopy := make([]int, len(sliceOrg))
	// copy(sliceOrgCopy, sliceOrg)
	// sliceOrgCopy[0] = 99

	// fmt.Println("Original ", sliceOrg)
	// fmt.Println("Modificado ", sliceOrgCopy)

	//**********************************
	// ss := [][]int{{1, 2}, {3, 4, 5}, {6, 7, 8, 9}}

	// for i := 0; i < len(ss); i++ {
	// 	fmt.Println(ss[i])
	// }

	// Ejercicio 10: Concatenar dos slices
	// Enunciado: Dados los slices a := []int{1, 2, 3} y b := []int{4, 5, 6}, concaténalos en un nuevo slice e imprime el resultado.

	// Resultado esperado:
	// Slice concatenado: [1 2 3 4 5 6]

	// slicea := []int{1, 2, 3}
	// sliceb := []int{4, 5, 6}

	// concatenado := []int{}

	// concatenado = append(concatenado, slicea...)
	// concatenado = append(concatenado, sliceb...)

	// fmt.Println(concatenado)

	// ========================
	// STRUCTS
	// ========================

	// Ejercicio 11: Crear y mostrar un struct
	// Enunciado: Define un struct llamado Libro con los campos Titulo (string), Autor (string) y Anio (int). Crea una instancia con los valores "Cien años de soledad", "Gabriel García Márquez", 1967. Imprime cada campo.

	// Resultado esperado:
	// Título: Cien años de soledad
	// Autor: Gabriel García Márquez
	// Año: 1967

	// type Libro struct {
	// 	Titulo string
	// 	Autor  string
	// 	Anio   int
	// }

	// book := Libro{
	// 	Titulo: "Cien años de soledad",
	// 	Autor:  "Gabriel García Márquez",
	// 	Anio:   1967,
	// }

	// fmt.Println(book.Titulo + "\n" + book.Autor + "\n" + strconv.Itoa(book.Anio))

	//**********************************
	// 	--- Ejercicio 12: Struct con método ---
	// Enunciado: Define un struct Rectangulo con campos Ancho y Alto (float64). Añade un método llamado Area() que retorne el área. Crea un rectángulo de 5x3 e imprime su área.

	// Resultado esperado:
	//El área del rectángulo es: 15.00

	// rectangulo := Rectangulo{
	// 	Ancho: 6,
	// 	Alto:  5,
	// }

	// fmt.Println(rectangulo.Area())

	//**********************************
	// 	--- Ejercicio 13: Slice de structs ---
	// Enunciado: Define un struct Producto con campos Nombre (string) y Precio (float64). Crea un slice con tres productos: {"Manzana", 1.5}, {"Pan", 2.0}, {"Leche", 1.2}. Recorre el slice e imprime cada producto con su precio.

	// Resultado esperado:
	// Manzana: 1.50
	// Pan: 2.00
	// Leche: 1.20

	// type Producto struct {
	// 	Name   string
	// 	Precio float64
	// }

	// productos := []Producto{
	// 	{"Manzana", 1.5}, {"Pan", 2.0}, {"Leche", 1.2},
	// }

	// for i := 0; i < len(productos); i++ {
	// 	fmt.Print(productos[i].Name, " ")
	// 	fmt.Print(productos[i].Precio)
	// 	fmt.Println()
	// }

	// ???????????????
	// ???????????????
	// ???????????????
	// ???????????????
	// // 	--- Ejercicio 16: Calcular el promedio de un slice de structs ---
	// // Enunciado: Define un struct Estudiante con Nombre (string) y Nota (float64). Crea un slice con tres estudiantes: {"Ana", 8.5}, {"Luis", 7.0}, {"María", 9.5}. Calcula e imprime el promedio de las notas.

	// // Resultado esperado:
	// // Promedio de notas: 8.33

	// type Estudiante struct {
	// 	Name string
	// 	Nota float64
	// }

	// estudiantes := []Estudiante{{"Ana", 8.5}, {"Luis", 7.0}, {"María", 9.5}}

	// var sum float64 = 0
	// var total float64 = len(estudiantes)

	// for i := 0; i < len(estudiantes); i++ {
	// 	sum += float64(estudiantes[i].Nota)
	// }

	// fmt.Print(sum/len(estudiantes))

	// ???????????????
	// ???????????????
	// ???????????????
	// ???????????????

	// 	--- Ejercicio 6: Buscar un elemento y contar ocurrencias ---
	// Enunciado: Dado un array de 10 enteros {2, 5, 2, 8, 2, 1, 5, 2, 9, 2}, busca el número 2 e imprime cuántas veces aparece y en qué índices.
	// Resultado esperado:
	// El número 2 aparece 5 veces en los índices: 0 2 4 7 9

	//**********************************
	// enteros := []int{2, 5, 2, 8, 2, 1, 5, 2, 9, 2}

	// total := 0
	// indices := []int{}

	// for i := 0; i < len(enteros); i++ {
	// 	if enteros[i] == 2 {
	// 		total++
	// 		indices = append(indices, i)
	// 	}
	// }

	// fmt.Println("El 2 aparece", total, "veces en los indices", indices)

	// 	--- Ejercicio 7: Comprobar si un array es palíndromo ---
	// Enunciado: Dado un array de 5 enteros {1, 2, 3, 2, 1}, determina si es un palíndromo (se lee igual de izquierda a derecha que de derecha a izquierda) e imprime el resultado.
	// Resultado esperado:
	// ¿El array es palíndromo? true

	// enteros := []int{1, 2, 3, 7, 3, 2, 1}
	// total := len(enteros)
	// j := total - 1

	// espalindromo := 1

	// for i := 0; i < len(enteros); i++ {
	// 	if enteros[i] != enteros[j] {
	// 		espalindromo = 0
	// 		break
	// 	} else {
	// 		j--
	// 	}
	// }

	// if espalindromo == 0 {
	// 	fmt.Println("No es palindromo")
	// } else {
	// 	fmt.Println("Es palindromo")
	// }

	// 	--- Ejercicio 14: Eliminar duplicados de un slice ---
	// Enunciado: Dado el slice []int{1, 2, 2, 3, 4, 4, 4, 5, 1}, crea un nuevo slice que contenga solo los elementos únicos, conservando el orden de primera aparición. Imprime el resultado.
	// Resultado esperado:
	// Slice original: [1 2 2 3 4 4 4 5 1]
	// Slice sin duplicados: [1 2 3 4 5]

	// integers := []int{1, 2, 2, 3, 4, 4, 4, 5, 1}
	// newslice := []int{}

	// for i := 0; i < len(integers); i++ {
	// 	if Exist(newslice, integers[i]) == false {
	// 		newslice = append(newslice, integers[i])
	// 	}
	// }

	// fmt.Println(integers)
	// fmt.Println(newslice)

	// 	--- Ejercicio 15: Invertir un slice in-place ---
	// Enunciado: Dado el slice []int{10, 20, 30, 40, 50}, invierte sus elementos en el mismo slice (sin crear uno nuevo) e imprime el resultado.
	// Resultado esperado:
	// Slice invertido: [50 40 30 20 10]

	// islice := []int{10, 20, 30, 40, 50}
	// j := len(islice) - 1
	// tmp := 0

	// fmt.Println(islice)
	// for i := 0; i < len(islice); i++ {
	// 	if i != j && i < j {
	// 		tmp = islice[i]
	// 		islice[i] = islice[j]
	// 		islice[j] = tmp
	// 		j--
	// 	} else {
	// 		break
	// 	}
	// }

	// fmt.Println(islice)

	// 	--- Ejercicio 16: Dividir un slice en pares e impares ---
	// Enunciado: Dado el slice []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, crea dos slices: uno con los números pares y otro con los impares. Imprime ambos.
	// Resultado esperado:
	// Pares:   [2 4 6 8 10]
	// Impares: [1 3 5 7 9]

	// numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// pares := []int{}
	// impares := []int{}

	// for i := 0; i < len(numbers); i++ {
	// 	if numbers[i]%2 == 0 {
	// 		pares = append(pares, numbers[i])
	// 	} else {
	// 		impares = append(impares, numbers[i])
	// 	}
	// }

	// fmt.Println(numbers)
	// fmt.Println(pares)
	// fmt.Println(impares)

}

func myDelete(s []string, i int) []string {
	return append(s[:i], s[i+1:]...)
}

type Rectangulo struct {
	Ancho float64
	Alto  float64
}

func (r *Rectangulo) Area() (float64, string) {

	if r.Ancho < 0 || r.Alto < 0 {
		return -1, "Invalid dimensions"
	} else {
		return r.Alto * r.Ancho, ""
	}
}

func SerieFibonacci() {

	var sum []int

	for i := 0; i < 15; i++ {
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
}

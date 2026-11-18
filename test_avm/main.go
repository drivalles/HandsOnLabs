package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello World")
	SerieFibonacci()

	// db := connectToPostgreSQL()
	// query := "SELECT AlbumId, Title, ArtistId FROM public.Album"

	// albums := getAlbums(db, query)

	// **********************************
	// numbers := []int{10, 20, 30, 40, 50}
	// sum := 0

	// for i := 0; i < len(numbers); i++ {
	// 	sum += numbers[i]
	// }

	// fmt.Print(sum)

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

	// //**********************************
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

	//**********************************
	// ========================
	// STRUCTS
	// ========================

	// --- Ejercicio 11: Crear y mostrar un struct ---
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
	// El área del rectángulo es: 15.00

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

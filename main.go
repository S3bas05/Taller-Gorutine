package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Ingrese los números separados por espacios:")
	entrada, _ := reader.ReadString('\n')

	datos := strings.Fields(entrada)

	if len(datos) == 0 {
		fmt.Println("La lista no puede estar vacía.")
		return
	}

	numeros := make([]int64, 0, len(datos))

	for _, dato := range datos {
		numero, err := strconv.ParseInt(dato, 10, 64)
		if err != nil {
			fmt.Println("Error: ingrese solamente números enteros.")
			return
		}
		numeros = append(numeros, numero)
	}

	canalMaximo := make(chan int64)
	canalProducto := make(chan int64)
	canalPares := make(chan int)

	go func() {
		maximo := numeros[0]

		for _, numero := range numeros {
			if numero > maximo {
				maximo = numero
			}
		}

		canalMaximo <- maximo
	}()

	go func() {
		producto := int64(1)

		for _, numero := range numeros {
			producto *= numero
		}

		canalProducto <- producto
	}()

	go func() {
		contador := 0

		for _, numero := range numeros {
			if numero%2 == 0 {
				contador++
			}
		}

		canalPares <- contador
	}()

	maximo := <-canalMaximo
	producto := <-canalProducto
	cantidadPares := <-canalPares

	fmt.Println("\nResultados:")
	fmt.Println("Número máximo:", maximo)
	fmt.Println("Producto de los elementos:", producto)
	fmt.Println("Cantidad de números pares:", cantidadPares)
}

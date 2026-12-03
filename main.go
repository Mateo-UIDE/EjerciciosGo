package main

import "fmt"

func maximo(nums []int, ch chan int) {
	max := nums[0]
	for _, n := range nums {
		if n > max {
			max = n
		}
	}
	ch <- max
}

func producto(nums []int, ch chan int) {
	prod := 1
	for _, n := range nums {
		prod = prod * n
	}
	ch <- prod
}

func contarPares(nums []int, ch chan int) {
	pares := 0
	for _, n := range nums {
		if n%2 == 0 {
			pares++
		}
	}
	ch <- pares
}

func main() {
	nums := []int{4, 7, 2, 9, 6}

	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	go maximo(nums, chMax)
	go producto(nums, chProd)
	go contarPares(nums, chPares)

	max := <-chMax
	prod := <-chProd
	pares := <-chPares

	fmt.Println("Lista:", nums)
	fmt.Println("Máximo:", max)
	fmt.Println("Producto:", prod)
	fmt.Println("Cantidad de pares:", pares)
}

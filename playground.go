package main

import (
	"fmt"
	"reflect"
)

func testing() {
	var x int = 1

	const HOME string = "Welcome to my abode"

	const (
		one  = 1
		two  = 2
		name = "karleb"
	)

	var newArr = []string{"hello", "world"}
	var mulitArr = [][]string{}
	var arr []int
	arr = append(arr, 10)

	yy := make([]int, 10)

	var y int = 3
	z := 1
	fmt.Println("Welcome")
	fmt.Println(x + y - z)
	fmt.Println(HOME)
	fmt.Println(one, two, name, arr, newArr, mulitArr, yy)
	fmt.Println(reflect.TypeOf(arr))
	fmt.Println(len(mulitArr))
}

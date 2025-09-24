package main

import (
	"fmt"
	"math/rand/v2"
	"practice/sorting"
)

func CompareInt(a, b int) bool {
	return a > b
}

func GenerateArrayInt(size int) []int {
	temp := []int{}
	for i := 0; i < size; i++ {
		temp = append(temp, rand.IntN(100))
	}
	return temp
}

func TestStrategy(name string, strategy sorting.Strategy[int]) {
	nums := GenerateArrayInt(20)
	sorter := &sorting.Sorter[int]{}
	fmt.Print(name)
	fmt.Println(" Sort :-")
	fmt.Println(nums)
	sorter.SetStrategy(strategy)
	result := sorter.Sort(nums, CompareInt)
	fmt.Println(result)
}

func main() {
	fmt.Println("Hello ! Let's test sorting")

	testPool := map[string]sorting.Strategy[int]{
		"Bubble": sorting.BubbleSort[int]{},
		"Merge":  sorting.MergeSort[int]{},
	}

	for key, value := range testPool {
		TestStrategy(key, value)
	}

}

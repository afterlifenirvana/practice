package main

import (
	"fmt"
	"practice/heap"
)


func minCompare(a, b int) bool{
	if (a < b) {
		return true
	}
	return false
}

func maxCompare(a, b int) bool {
	if (a > b){
		return true
	}
	return false
}

func main () {
	fmt.Println("Heap Implementation")
	inArr := []int{5,11,22,44,2, 3, 55}
	// Insertion check
	h := heap.NewHeap[int]([]int{}, false, maxCompare)
	h.Insert(4)
	h.Insert(1)
	h.Insert(24)
	h.Insert(23)
	h.Insert(11)
	h.Insert(55)
	h.Insert(6)
	fmt.Println(h.GetArray())
	h2 := heap.BuildHeap(inArr, maxCompare)
	fmt.Println(h2.GetArray())
}

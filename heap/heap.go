package heap

import "fmt"

type Heap[T any]struct {
	arr []T
	minHeap bool
	less func(a, b T) bool
}

func NewHeap[T any](arr []T, isMinHeap bool, less func(a, b T) bool) Heap[T] {
	return Heap[T]{
		arr: arr,
		minHeap: isMinHeap,	
		less: less, 
	}
}

func (h *Heap[T]) GetArray () []T {
	return h.arr
}

func (h *Heap[T]) GetParent (index int) int{
	if (index == 0){
		return -1 
	}
	return index/2 
}

func (h *Heap[T]) LeftChild(index int) int {
	left := (2*index) + 1 
	if (left >= len(h.arr)) {
		return -1
	}
	return left
}

func (h *Heap[T]) RightChild(index int) int {
	right := (2*index) + 2 
	if (right >= len(h.arr)) {
		return -1
	}
	return right
}


func (h *Heap[T]) Insert (val T) int {
	h.arr = append(h.arr, val)
	index := len(h.arr) - 1
	h.ShiftUp(index)
	return 0
}

func (h *Heap[T]) ShiftUp (index int) int {
	parent := h.GetParent(index) 
	if (parent == -1) {
		return -1
	}
	if !h.less(h.arr[parent], h.arr[index]) {
		h.arr[parent], h.arr[index] = h.arr[index], h.arr[parent]	
		return h.ShiftUp(parent)
	}
	return index 
}

func (h *Heap[T]) ShiftDown(index int) int {
	if (index >= len(h.arr)) {
		return -1
	}
	left := h.LeftChild(index)
	right := h.RightChild(index)
	
	if right != -1 && h.less(h.arr[right], h.arr[index]) {
		h.arr[right], h.arr[index] = h.arr[index], h.arr[right]
		h.ShiftDown(right)
	}
	if left != -1 && h.less(h.arr[left], h.arr[index]) {
		h.arr[left], h.arr[index] = h.arr[index], h.arr[left]
		h.ShiftDown(left)
	}
	return index
}

func BuildHeap[T any](arr []T, less func(a, b T) bool) Heap[T] {
	heap := NewHeap[T](arr, false, less)
	n := len(arr) -1
	for i := n/2; i >= 0; i-- {
		heap.Heapify(i, n)
	}
	return heap
}

func (h *Heap[T])Heapify (index, last int) {
	left := h.LeftChild(index)
	right := h.RightChild(index)
	fmt.Println(h.arr)
	fmt.Println(left, right, index)
	if right != -1 && h.less(h.arr[right], h.arr[index]){
		h.arr[right], h.arr[index] = h.arr[index], h.arr[right]
		h.ShiftDown(right)
	}
	if left != -1 && h.less(h.arr[left], h.arr[index]) {
		h.arr[left], h.arr[index] = h.arr[index], h.arr[left]
		h.ShiftDown(left)
	}
}

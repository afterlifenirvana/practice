// Package sorting implements here
package sorting 

// import "fmt"

type Strategy[T any] interface {
	Sort(arr []T, less func(T, T) bool) []T
}

type Sorter[T any] struct {
	strategy Strategy[T]
}

func (s *Sorter[T]) SetStrategy(strategy Strategy[T]) {
	s.strategy = strategy
}

func (s *Sorter[T]) Sort(arr []T, less func(T, T) bool) []T {
	return s.strategy.Sort(arr, less)
}

type BubbleSort[T any] struct{}

func (b BubbleSort[T]) Sort(arr []T, less func(T, T) bool) []T {

	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if less(arr[j], arr[j+1]) {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
	return arr
}

type MergeSort[T any] struct{}

func (m MergeSort[T]) merge(a []T, b []T, less func(T, T) bool) []T {
	result := make([]T, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if less(a[i], b[j]) {
			result = append(result, b[j])
			j++
		} else {
			result = append(result, a[i])
			i++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

func (m MergeSort[T]) Sort(arr []T, less func(T, T) bool) []T {
	n := len(arr)
	mid := n / 2
	if len(arr) <= 1 {
		return arr
	}
	a := m.Sort(arr[:mid], less)
	b := m.Sort(arr[mid:], less)
	return m.merge(a, b, less)
}

type InsertionSort[T any] struct{}


func (i InsertionSort[T]) Sort(arr []T, less func(T, T) bool) []T {
	n := len(arr)
	for right := 1 ; right < n; right++ {
		for left := right-1; left >= 0; left-- {
			if !less(arr[right], arr[left]) {
				arr[right], arr[left] = arr[left], arr[right]
				right = left
			}
		}			
	}
	return arr
}

type SelectionSort[T any] struct {}

func (s SelectionSort[T]) Sort(arr []T, less func(T, T) bool) []T {
	n := len(arr)
	for i := 0; i < n; i++{
		x := i
		for j := i+1 ; j < n-1 ; j++ {
			if !less(arr[j], arr[x]) {
				x = j 
			}
		}
		arr[x], arr[i] = arr[i], arr[x]
	}
	return arr
}

type QuickSort[T any] struct{}

func (q QuickSort[T]) Sort(arr []T, less func(T, T) bool) []T {
	return arr
}

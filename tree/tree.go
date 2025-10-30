package tree

import (
	"errors"
	"fmt"
)

type Node[T any] struct{
	Value T
	Left *Node[T]
	Right *Node[T]
}

type Tree[T any] struct{
	head *Node[T]
	Compare func(a, b T) int
}

func (t Tree[T]) GetRoot() *Node[T] {
	return t.head
}

func (t *Tree[T]) IsEmpty() bool {
	if t.head == nil {
		return true
	}
	return false
}

func (t *Tree[T]) Insert(val T) bool {
	if t.IsEmpty() {
		fmt.Println("First node")
		t.head = &Node[T]{Value: val}	
		return true
	}
	cursor := t.head
	newNode := Node[T]{Value: val}
	for cursor != nil{
		if t.Compare(cursor.Value, newNode.Value) > 0 && cursor.Left== nil {
			fmt.Println("insert left")
			cursor.Left= &newNode 
			return true
		}
		if t.Compare(cursor.Value, newNode.Value) > 0 && cursor.Left != nil {
			fmt.Println("move left")
			cursor = cursor.Left
		}
		if t.Compare(cursor.Value, newNode.Value) < 0 && cursor.Right == nil {
			fmt.Println("insert right")
			cursor.Right = &newNode
			return true
		}
		if t.Compare(cursor.Value, newNode.Value) < 0 && cursor.Right!= nil {
			fmt.Println("move right")
			cursor = cursor.Right
		}
	}
	return false
}

func (t *Tree[T]) Remove(val T) (bool, error) {
	if t.IsEmpty() {
		return false, errors.New("Tree Empty")
	}	
	cursor := t.head
	for cursor != nil {
		return false, nil
	}
	return false, nil
}

func (t *Tree[T]) Bfs(cursor *Node[T]) {
}

func (t *Tree[T]) Dfs(root *Node[T]) {
	cursor := root
	
	if (cursor == nil) {
		return 
	}
	fmt.Print(cursor.Value)
	t.Dfs(cursor.Left)
	t.Dfs(cursor.Right)
}

func (t *Tree[T]) GetHeight () {

}

func (t *Tree[T]) IsBst () {

}

func (t *Tree[T]) FindMin () {


}

func (t *Tree[T]) FindMax () {

}


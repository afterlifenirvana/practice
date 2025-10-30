package main

import (
	"fmt"
	"practice/tree"
)

func Compare(a,b int) int {
	return a - b
}

func main () {
	fmt.Println("Tree Implementations")
	t := tree.Tree[int]{
		Compare: Compare,
	}
	t.Insert(10)
	t.Insert(5)
	t.Insert(7)
	t.Insert(4)
	t.Insert(15)
	
	t.Dfs(t.GetRoot())
}


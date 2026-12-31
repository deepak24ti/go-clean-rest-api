package main

import (
	"fmt"
	"slices"
)

func main() {
	base := []int{10, 20, 30, 40}
	sub := base[:2]            // shares backing array, cap=4!
	sub = append(sub, 999)     // OVERWRITES base[2]!
	fmt.Println("bug:", base)  // [10 20 999 40]

	safeBase := []int{10, 20, 30, 40}
	safeSub := safeBase[:2:2]  // full-slice cap=2 -> forces alloc
	safeSub = append(safeSub, 999)
	cloned := slices.Clone(safeBase[:2])
	cloned = append(cloned, 777)
	fmt.Println("safe:", safeBase, safeSub, cloned)
}

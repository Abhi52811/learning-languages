package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("---- seeded generator (repeatable, not for security) ----")
	// The same seed gives the same sequence on every run.
	r := rand.New(rand.NewSource(42))
	fmt.Println("intn(100) in range:", r.Intn(100) < 100)
	f := r.Float64()
	fmt.Println("float64 in [0,1):", f >= 0 && f < 1)

	fmt.Println("---- random permutation ----")
	fmt.Println("perm length:", len(r.Perm(5)))

	fmt.Println("---- shuffle in place ----")
	nums := []int{1, 2, 3, 4, 5}
	r.Shuffle(len(nums), func(i, j int) {
		nums[i], nums[j] = nums[j], nums[i]
	})
	sum := 0
	for _, n := range nums {
		sum += n
	}
	fmt.Println("sum stays 15:", sum)
}

package main

import (
	"fmt"
	"sort"
)

type Person struct {
	Name string
	Age  int
}

// ByAge implements sort.Interface so sort.Sort and sort.Stable can order a []Person.
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }

func main() {
	// 1. Built-in helpers for basic slices.
	nums := []int{5, 2, 8, 1}
	sort.Ints(nums)
	fmt.Println("ints ascending:", nums)

	words := []string{"pear", "apple", "fig"}
	sort.Strings(words)
	fmt.Println("strings ascending:", words)

	// 2. Reverse wraps any sort.Interface to flip the order.
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))
	fmt.Println("ints descending:", nums)

	// 3. sort.Slice takes a less function; SliceStable keeps equal items in their original order.
	people := []Person{{"Ann", 31}, {"Bob", 25}, {"Cy", 31}, {"Dee", 19}}
	sort.SliceStable(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})
	fmt.Printf("by age (stable): %+v\n", people)

	// 4. sort.Interface: implement Len, Swap, Less on your own type.
	people = []Person{{"Ann", 31}, {"Bob", 25}, {"Cy", 31}, {"Dee", 19}}
	sort.Stable(ByAge(people))
	fmt.Printf("ByAge: %+v\n", people)

	// 5. Multiple keys: age descending, then name ascending for ties.
	sort.Slice(people, func(i, j int) bool {
		if people[i].Age != people[j].Age {
			return people[i].Age > people[j].Age
		}
		return people[i].Name < people[j].Name
	})
	fmt.Printf("age desc, name asc: %+v\n", people)

	// 6. sort.Search does binary search on a sorted slice.
	sorted := []int{1, 3, 5, 7, 9}
	fmt.Println("SearchInts(5):", sort.SearchInts(sorted, 5))
	idx := sort.Search(len(sorted), func(i int) bool { return sorted[i] >= 6 })
	fmt.Println("first index >= 6:", idx)
}

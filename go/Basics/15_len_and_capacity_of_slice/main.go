package main

import "fmt"

func main() {
	// ---- len vs cap ----
	// len = number of elements currently in the slice
	// cap = number of elements the underlying array can hold before Go must reallocate
	fmt.Println("---- len vs cap ----")
	nums := []int{10, 20, 30}
	fmt.Println(nums, "len:", len(nums), "cap:", cap(nums))

	// ---- make() with length and capacity given separately ----
	// make([]T, len, cap) -> len usable elements now, room to grow to cap without reallocating
	fmt.Println("---- make(T, len, cap) ----")
	s := make([]int, 3, 10)
	fmt.Println(s, "len:", len(s), "cap:", cap(s))

	// ---- cap grows automatically as you append past it ----
	// when append() needs more room than cap allows, Go allocates a new, bigger array
	// and copies the old elements into it - the slice variable now points to new memory
	fmt.Println("---- cap growth on append ----")
	grow := make([]int, 0, 2)
	for i := 1; i <= 5; i++ {
		grow = append(grow, i)
		fmt.Println(grow, "len:", len(grow), "cap:", cap(grow))
	}

	// ---- reslicing changes len and cap, without copying data ----
	// letters[low:high] -> len = high-low, cap = (original cap) - low
	fmt.Println("---- reslicing changes len/cap ----")
	letters := []string{"a", "b", "c", "d", "e"}
	fmt.Println("letters:", letters, "len:", len(letters), "cap:", cap(letters))

	sub := letters[1:3] // "b","c"
	fmt.Println("sub := letters[1:3]:", sub, "len:", len(sub), "cap:", cap(sub))

	// ---- a reslice can grow back into capacity it doesn't "own" yet ----
	// sub only shows 2 elements, but its cap reaches to the end of the original array,
	// so appending to sub can silently overwrite elements in "letters"
	fmt.Println("---- reslice shares the underlying array ----")
	sub = append(sub, "ZZZ")
	fmt.Println("sub after append:", sub)
	fmt.Println("letters after sub's append:", letters) // "d" got overwritten!

	// ---- full slice expression: letters[low:high:max] caps the capacity too ----
	// this limits cap to max-low, so append() is forced to allocate a new array
	// instead of silently overwriting the original data
	fmt.Println("---- full slice expression [low:high:max] ----")
	safe := letters[1:3:3] // len = 2, cap = 2 (3-1)
	fmt.Println("safe:", safe, "len:", len(safe), "cap:", cap(safe))
	safe = append(safe, "NEW") // exceeds cap -> new array allocated, original untouched
	fmt.Println("safe after append:", safe)
	fmt.Println("letters unaffected:", letters)
}

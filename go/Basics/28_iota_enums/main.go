package main

import "fmt"

// Weekday is a named int type, so it can have methods and be an enum.
type Weekday int

const (
	Sunday  Weekday = iota // 0
	Monday                 // 1, repeats the previous expression with iota=1
	Tuesday                // 2
)

var weekdayNames = [...]string{"Sunday", "Monday", "Tuesday"}

func (d Weekday) String() string {
	if int(d) < 0 || int(d) >= len(weekdayNames) {
		return fmt.Sprintf("Weekday(%d)", int(d))
	}
	return weekdayNames[d]
}

// ByteSize uses iota with shifts to build KB, MB, GB.
type ByteSize float64

const (
	_           = iota             // skip 0
	KB ByteSize = 1 << (10 * iota) // iota is 1 here
	MB
	GB
)

// Permission is a bit flag enum: each value is a single bit.
type Permission uint8

const (
	Read    Permission = 1 << iota // 1
	Write                          // 2
	Execute                        // 4
)

// Level shows iota with an expression and a skipped value.
const (
	Low    = iota * 10 // 0
	_                  // 10 skipped
	Medium             // 20
	High               // 30
)

func main() {
	fmt.Println("Monday value:", int(Monday))
	fmt.Println("Monday name:", Monday)
	fmt.Println("Tuesday name:", Tuesday)
	fmt.Println("Invalid:", Weekday(7))

	switch today := Tuesday; today {
	case Monday:
		fmt.Println("start of week")
	case Tuesday:
		fmt.Println("second day")
	default:
		fmt.Println("other day")
	}

	fmt.Println("KB:", KB, "MB:", MB, "GB:", GB)

	perm := Read | Write
	fmt.Println("perm:", perm)
	fmt.Println("can read:", perm&Read != 0)
	fmt.Println("can execute:", perm&Execute != 0)

	fmt.Println("Low:", Low, "Medium:", Medium, "High:", High)
}

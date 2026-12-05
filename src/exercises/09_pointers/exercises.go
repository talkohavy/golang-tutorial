//go:build !solutions

// Package pointers covers pointers and the difference between values and
// references.
//
// Quick syntax reminder:
//
//	x := 5
//	p := &x        // p is a *int that points to x
//	*p = 10        // dereference: x is now 10
//	var q *int     // nil pointer: dereferencing it panics
//	n := new(int)  // allocates a zero int and returns its address
//	u := &User{}   // pointer to a struct literal
//	u.Name = "Al"  // Go auto-dereferences struct pointers (no (*u).Name needed)
//
// Everything in Go is passed BY VALUE (copied). To let a function modify the
// caller's variable, pass a pointer to it. Slices and maps feel like
// references because they contain a pointer internally, but the slice header
// itself (pointer, length, capacity) is still copied.
package pointers

// User is used by several exercises below.
type User struct {
	Name string
	Age  int
}

// Node is one element of a singly linked list.
type Node struct {
	Value int
	Next  *Node
}

// Exercise 1: Increment
//
// Create a function named Increment, that accepts p,
// and adds one to the int that p points to.

// Exercise 2: Swap
//
// Create a function named Swap, that swaps
// the values that a and b (ints) point to.

// Exercise 3: NewInt
//
// Create a function named NewInt, that accepts v int,
// and returns a pointer to a new int holding v.
// Each call must return a different pointer.

// Exercise 4: ValueOrDefault
//
// Create a function named ValueOrDefault, that accepts a pointer p (int) & def (int),
// and returns the value which p points to, or def if p is nil.

// Exercise 5: Birthday
//
// Create a function named Birthday, that accepts a pointer to a User u,
// and increases his age by one.

// Exercise 6: BirthdayAll
//
// Create a function named BirthdayAll,
// that accepts users []User, and increases every user's age by one,
// modifying the slice's elements.

// Exercise 7: FindUser
//
// Create a function named FindUser, that accepts a users slice,
// and a name value (string), and return a pointer to the user
// with the given name INSIDE the slice!
// (so the caller can modify it through the pointer)
// or nil if not found.
//
//	p := FindUser(users, "Bob"); p.Age = 99 → users[i].Age == 99

// Exercise 8: AppendTo
//
// Create a function named AppendTo, that accepts s - a slice of ints,
// and a value v (int) to append. Append v to the slice that s points to,
// so the caller sees the new element.

// Exercise 9: ListFromSlice
//
// Create a function named ListFromSlice, that accepts nums (int slice),
// and build a linked list with the same values, in order, and return its head.
// Return nil for an empty slice, and not an empty list.
//
//	ListFromSlice([]int{1, 2, 3}) → 1 -> 2 -> 3 -> nil

// Exercise 10: ListToSlice
//
// Create a function named ListToSlice, that accepts a head of type Node.
// Walk the list from head and collect its values. Return it as a slice of int.
//
//	for n := head; n != nil; n = n.Next { ... }

// Exercise 11: ListLength
//
// Create a function named ListLength, which accepts a head,
// and returns the number of nodes in the list.

// Exercise 12: ReverseList
//
// Create a function named ReverseList.
// ReverseList accepts head, and reverses the list in place
// (by re-pointing Next fields) and returning the new head.
//
//	1 -> 2 -> 3  becomes  3 -> 2 -> 1

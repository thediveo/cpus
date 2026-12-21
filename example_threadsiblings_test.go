package cpus

import "fmt"

// Retrieve the information which logical cpus are online and are siblings.
func ExampleThreadSiblings() {
	siblings := ThreadSiblings()
	online := Online()
	fmt.Println(siblings.Restrict(online))
	// Output:
}

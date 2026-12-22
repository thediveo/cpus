package cpus

import "fmt"

// Retrieve the information which logical cpus are online and are siblings.
func ExampleThreadSiblings() {
	siblings := ThreadSiblings()
	online := Online()
	println(fmt.Sprintf("%v", siblings.Restrict(online)))
	// Output:
}

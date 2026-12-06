// packages are ways of grouping up related Go code together
package main 

import "fmt"

// declared a const here
const greeting = "Hello "

// Hello Function returns a string
func Hello(name string) string {
	if name == "" {
		name = "World"
	}
	return greeting +  name
}
func main() {

	fmt.Println(Hello("World")) // prints to stdout
}
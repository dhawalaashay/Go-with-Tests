// packages are ways of grouping up related Go code together
package main 

import "fmt"

// consts declared here
const(
	greeting = "Hello "
	spanish = "Spanish"
	french = "French"
	spanishGreeting = "Hola "
	frenchGreeting  = "Bonjour "	
)

// Hello Function returns a string
func Hello(name, language string) string {
	if name == "" {
		name = "World"
	}

	return getPrefix(language) +  name
}

// this function has a named return -> creates a variable called prefix in the function,
// a zero value is assigned to it, return prefix is not required
func getPrefix(language string) (prefix string) {
	switch language {
		case spanish:
			prefix = spanishGreeting
		case french:
			prefix = frenchGreeting
		default:
			prefix = greeting
	}
	return
}

func main() {

	fmt.Println(Hello("World", "English")) // prints to stdout
}
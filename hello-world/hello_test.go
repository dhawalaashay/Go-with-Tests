package main
import "testing"

/*
 For now, it's enough to know that your 
 t of type *testing.T is your "hook" into the testing framework 
 so you can do things like t.Fail() when you want to fail.
 */

func TestHello(t *testing.T) {
	// multiple tests can be added as such
	t.Run("saying hello to people", func(t *testing.T) {
	got := Hello("Aashay")
	want := "Hello Aashay"

	if got != want {
		// f stands here for format, which allows us to build a string with values inserted into the placeholder
		// %q - wraps values in double quotes
		t.Errorf("got %q want %q", got, want)
	}
	})

	t.Run("say 'Hello World' when an empty string is supplied", func(t *testing.T){
		got := Hello("")
		want := "Hello World"

		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})

}
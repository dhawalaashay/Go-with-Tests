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
	got := Hello("Aashay", "")
	want := "Hello Aashay"

	// if got != want {
	// 	// f stands here for format, which allows us to build a string with values inserted into the placeholder
	// 	// %q - wraps values in double quotes
	// 	t.Errorf("got %q want %q", got, want)
	// }
	// The commented code is further refactored!
	assertCorrectMessage(t, got,want)
	})

	t.Run("empty string defaults to 'world'", func(t *testing.T){
		got := Hello("","")
		want := "Hello World"
		assertCorrectMessage(t, got,want)
	})

	t.Run("in Spanish", func(t *testing.T) {
		got := Hello("Elodie", "Spanish")
		want := "Hola Elodie"
		assertCorrectMessage(t, got,want)
	})

}

func assertCorrectMessage(t testing.TB, got, want string) {
	/*
	 * t.Helper()
	 * Needed to tell the test suite that this method is a helper
	 * By doing this, when it fails, the line number reported will be in our function call rather than inside our test helper.
	* This will help other developers track down problems more easily.
	* ToDo - confirm the same by commenting this out - Done
	
	* Failing Test gives a clear idea about which test is failing
	 */
	t.Helper() 
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
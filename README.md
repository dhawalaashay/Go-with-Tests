## Go language
    1. Statically typed language, listens to the compiler
    2. 
    
## View package details in the system - 
    1. Go has a built-in tool, doc, which lets you examine any package installed on your system, or the module you're currently working on. To view that same documentation for the Printing verbs:
    eg. - go doc fmt
    

## Writing Tests
    Writing a test is just like writing a function, with a few rules - 
        
    1. It needs to be in a file with a name like xxx_test.go
    2. The test function must start with the word Test
    3. The test function takes one argument only t *testing.T
    4. To use the *testing.T type, you need to import "testing", like we did with fmt in the other file


## When to write tests
    1. Start by capturing the requirements in a test. This is basic Test-Driven development and allows us to make sure our test is actually testing what we want.
    2. Part of the TDD cycle, we should now refactor.


## Discipline
    - Write a test
    - Make the compiler pass
    - Run the test, see that it fails and check the error message is meaningful
    - Write enough code to make the test pass
    - Refactor  

## The TDD process and why the steps are important
    
    - Write a failing test and see it fail so we know we have written a relevant test for our requirements and seen that it produces an easy to understand description of the failure
    - Writing the smallest amount of code to make it pass so we know we have working software
    - Then refactor, backed with the safety of our tests to ensure we have well-crafted code that is easy to work with


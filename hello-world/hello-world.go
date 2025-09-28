package main 

import "fmt"

// a := 1	=> syntax error: non-declaration statement outside function body

func main() {
	// Comment
	fmt.Println("Hello World") // Comment

	/* 
		Multi-line Comment
	*/

	// Variables
	var myAge int = 24;
	var myName string = "Mohammad";
	var myLove = "Coding";
	var yearsLater int;
	separator := "...";

	fmt.Printf("My name is %v. I'm %v years old.\n", myName, myAge);
	fmt.Printf("I love %v.\n", myLove);
	fmt.Printf("%v\n", separator);

	yearsLater = 2;
	myAge = myAge + yearsLater;
	fmt.Printf("%v years later.\n", yearsLater); // Passing too many argument causes %!(EXTRA type=value) in the output
	fmt.Printf("I'm %v years old now.\n", myAge);
	
	var father, mother, brother string = "Reza", "Tooran", "Hossein";
	fmt.Printf("%s is my father, %s is my mother and %s is my brother.\n", father, mother, brother);

	
	var	(
		a int
		b int
		c string = "hello"
	)
	fmt.Printf("%v", b); // If we comment this line, compiler says b is declared and not used!
	b = a;
	c = c;
}
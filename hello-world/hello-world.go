package main

import "fmt"

// a := 1	=> syntax error: non-declaration statement outside function body
const separator string = "...";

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
	fmt.Printf("Default value of int is %v\n", b); // If we comment this line, compiler says b is declared and not used!
	b = a;
	c = c;

	// Arrays and Slices
	var myFriends = [...]string{"Parsa", "Daniyal", "Mersad"};
	// var myFriends [3]string = [...]string{"Parsa", "Daniyal", "Mersad"};
	fmt.Println("These are my friends:", myFriends);
	fmt.Println("These are my friends:", myFriends[0], myFriends[1], myFriends[2]);

	var topThreeFavoriteGames = [3]string{"Detroit", "COD WWII", "Control"};
	fmt.Printf("%v, %v and %v are the best games I've ever played.\n", topThreeFavoriteGames[0], topThreeFavoriteGames[1], topThreeFavoriteGames[2])

	semiInitializedArray := [...]int{1:1000, 4:4000, 5:5}; // Array => Fixed size => Stack
	semiInitializedSlice := []int{1:1000, 4:4000, 5:5};    // Slice => Dynamic size => Heap
	fmt.Println(semiInitializedArray, "length: ", len(semiInitializedArray));
	fmt.Println(semiInitializedSlice, "length: ", len(semiInitializedSlice));
	fmt.Println(semiInitializedSlice, "capacity: ", cap(semiInitializedSlice));
	fmt.Println(semiInitializedArray[1:3]);

	firstSlice := make([]int, 4, 8);
	secondSlice := []int{1, 2, 3};
	// var newSlice []int = make([]int, 4, 8);
	fmt.Println(firstSlice);
	// fmt.Println(firstSlice...); => error
	firstSlice = append(firstSlice, secondSlice...);
	fmt.Println(firstSlice);

	// If statement
	num := 20;
	if num >= 10 {
		fmt.Println("Num is more than 10.");
		if num > 15 {
			fmt.Println("Num is also more than 15.");
		}
	} else if num >= 5 {
		fmt.Println("Num is less than 10 and more than 5.");
	} else {
		fmt.Println("Num is less than 5.");
	}

	// Switch statements
	// The switch statement in Go is similar to the ones in C, C++, Java, JavaScript, and PHP. 
	// The difference is that it only runs the matched case so it does not need a break statement.
	printDayStatus(0);
	printDayStatus(1);
	printDayStatus(6);

	separatorLine();
	// Loop
	nestedLoopDemo();
	fruits := [3]string{"apple", "orange", "banana"}
	for idx, val := range fruits {
		fmt.Printf("%v\t%v\n", idx, val)
	}
}

/* 
	When using slices, Go loads all the underlying elements into the memory. 
	If the array is large and you need only a few elements, it is better to copy those elements using the copy() function.
*/

func createSlice() []int {
	bigArray := make([]int, 1_000_000) // Large array
	return bigArray[100:110]           // Small slice of it
}

func createCopiedSlice() []int {
	bigArray := make([]int, 1_000_000)
	sub := bigArray[100:110]         // Slice pointing to big array

	result := make([]int, len(sub))  // Allocate new slice
	copy(result, sub)                // Copy the needed values
	return result                    // No reference to big array anymore
}


func printDayStatus(dayOfWeek int) {
	status, _ := dayStatus(dayOfWeek);
	fmt.Println(status);
}

func dayStatus(dayOfWeek int) (status string, statusCode int) {
	switch dayOfWeek {
	case 1, 2, 3, 4, 5:	
		status = "Busy";
		statusCode = 1
	case 6, 7:
		status = "Off-Work";
		statusCode = 2
	default:
		status = "Invalid";
		statusCode = 3
	}
	return
}

func separatorLine() {
	fmt.Println(separator);
}

func nestedLoopDemo() {
	adj := [2]string{"big", "tasty"}
	fruits := [3]string{"apple", "orange", "banana"}
	for i:=0; i < len(adj); i++ {
		for j:=0; j < len(fruits); j++ {
			fmt.Println(adj[i],fruits[j])
		}
	}
}
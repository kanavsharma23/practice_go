package main

import "fmt"

func runVariables(){
	fmt.Println("Hello, World!")
	forrr()
}

// // func exampleFunction() {
// // 	var integerVar int = 10
// // 	var floatVar float64 = 20.5
// // 	var stringVar string = "GoLang"
// // 	var boolVar bool = true
// // 	fmt.Println(integerVar, floatVar, stringVar, boolVar)
// // }


// // func dataTypes(){
// // 	var name string = "mAJNU";
// // 	var n = "Alice";
// // 	var age int = 30;

// // 	var pi float64 = 3.14;

// // 	var number []int = []int{1,2,3,4};
// // 	var isActive bool = true;

// // 	slice := []string{"Hello", "World"};
// // 	var numbers [5]int = [5]int{1,2,3,4,5};
// // 	person:= map[string]int{"Alice":30, "Bob":25};

// // }


// // func add(a int, b int) int {
// // 	return a + b;
// // }

// // func constants(){
// // 	const n = 500000;
// // 	const s string = "String";
// // }

func forrr(){
	if num := 9; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 8 {
		fmt.Println(num, "has 1 digit")
	} else {
		fmt.Println(num, "has multiple digits")
	}

	num := "Alice"
	fmt.Println(num)
}



// func tryingSwitch(){
// 	i := 2
// 	switch i{
// 	case 1:
// 		fmt.Println("One");
// 	case 2:
// 		fmt.Println("Two");
// 	case 3:
// 		fmt.Println("Three");
// 	default:
// 		fmt.Println("Other Number");
// 	}


// 	whatAmI := func(i interface{}){
// 		switch t := i.(type){
// 		case bool:
// 			fmt.Println("I'm a bool");
// 		case int:
// 			fmt.Println("I'm an int");
// 		default:
// 			fmt.Printf("Don't know type %T\n", t);
// 		}
// 	}



// 	// closure i.e function returning another function
// 	intSeq := func() func() int{
// 		i := 0
// 		return func() int{
// 			i++
// 			return i
// 		}
// 	}

// 	nextInt := intSeq();
// 	fmt.Println(nextInt());
// }

// func recursion(){
// 	var fib func(n int) int

// 	fib = func(n int) int{
// 		if n < 2 {
// 			return n
// 		}
// 		return fib(n-1) + fib(n-2)
// 	}
// }
package main

import "fmt"

const jwtoken int64 = 11500123123

func main() {
	var username string = "Sandipan" 
	fmt.Println(username) //fmt.Println is used for printing plain strings or values with a newline at the end. It does not support format specifiers like %T
	fmt.Printf("Variables type of username : %T \n", username)
    // fmt.Println is used for printing plain strings or values with a newline at the end. It does not support format specifiers like %T

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("Variables type of isLoggedIn : %T \n\n",isLoggedIn)

	var smallInt uint8 = 255
	fmt.Println(smallInt)
	fmt.Printf("Variables type of smallInt : %T \n\n",smallInt)

	var smallFloat float32 = 255.654424764562
	fmt.Println(smallFloat)
	fmt.Printf("Variables type of smallFloat : %T \n\n",smallFloat)

	var largefloat float64 = 255.654424764562
	fmt.Println(largefloat)
	fmt.Printf("Variables type of largefloat : %T \n\n",largefloat)

	// default values
	var anothervariable int
	fmt.Println(anothervariable)
	fmt.Printf("variable type of anothervariable : %T \n\n", anothervariable)

	var i int        // Default value is 0
	var b bool       // Default value is false
	var s string     // Default value is ""
	var p *int       // Default value is nil
	fmt.Println(i, b, s, p)

	// implicit type : ability to declare and initialize a variable without explicitly specifying its type
	var website = "https://www.youtube.com/watch?v=9fYqg6uo-UU&list=PLRAV69dS1uWQGDQoBYMZWKjzuhCaOnBpa&index=6"
	fmt.Printf("\n%s \n\n", website)	

	// no var type, without var keyword
	myroll := 11500123123 // this method only can be used inside a function, not at the package level
	fmt.Printf("myroll is : %d \n\n", myroll )

	print(jwtoken)
}

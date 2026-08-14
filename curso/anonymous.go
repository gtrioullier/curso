package main

import "fmt"

/*An anonymous function is a function that is declared without any named identifier to refer to it.
They can accept inputs and return outputs just as standard functions do.
They act as subroutines*/

var (my_func_1 = func(s string) {
	fmt.Println("Hey there,", s)
	}
)

func main() {
	var (
			my_func_2 = func(s string) {
				fmt.Println("Hey there,", s)
			}
	)

    x := func(l int, b int) int {
    return l * b
    }

	y := func(l int, b int) int{
	return l * b
	}(30, 40)

	my_func_1("Billy")
	my_func_2("Joel")
	fmt.Println(x(20, 30))
	fmt.Printf("%T \n", x)
	fmt.Println(y)

}
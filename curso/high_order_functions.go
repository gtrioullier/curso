package main

import "fmt"

/*funciones compuestas*/

func addHundred(x int) int {
        return x + 100
}

func partialSum(x ...int) func() {
        sum := 0
        for _, value := range x {
                sum += value
        }
        return func() {
                fmt.Println(addHundred(sum))
        }
}

func addHundred2(x int) {
        fmt.Println(x + 100)
}
func partialSum2(add100 func(x int), x ...int) int {
        sum := 0
        for _, value := range x {
                sum += value
        }
        add100(sum)
        return 0
}
func main() {

        partial := partialSum(1, 2, 3, 4, 5)
        partial()

        partial2 := partialSum2(addHundred2, 1, 2, 3)
        fmt.Println(partial2)
}
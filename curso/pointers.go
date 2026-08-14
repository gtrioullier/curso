package main

import "fmt"

/*
Operators:
get the address of a variable with &
get the value of a pointer with *

Declaration of a pointer
  var <name> *<type>

 eg: var prt_i *int
     var prt_s *string

initializing a pointer

var <name> *<type> = &<var>
var <name> = &<var
<name> := &<var>

eg: var prt_i *int = &i
    var ptr_s = &s
     prt_s2 := &s2

Dereferencing a pointer
*<name>

eg: *ptr_s

*/

func main(){
    s:= "Hello"
    fmt.Printf("%T %v \n", s, s)
    ps := &s
    *ps = "World!"
    fmt.Printf("%T %v \n", s, s)

/* En este caso, lee el contenido * de la direccion & del array y[0] sin necesidad de inicializar un puntero*/
    y := [3]int{10, 20, 30}
    fmt.Printf("%v \n", y)
    (*&y)[0] = 100
    fmt.Printf("%v \n", y)
}
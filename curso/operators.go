package main

import (
        "fmt"
)

func main(){
    var a,b string = "foo", "bar"
    var c,d float64 = 70.43, 45.67
    var e,f int = 3, 7
    fmt.Println(a + b)
    /*
    addition operator can use with strings. It works as concatenation.
    subtraction operator can't be used with strings
    operation can't mix data types
    % solo funciona con enteros (int, int64, etc.).
    */
    fmt.Println(c - d)
    fmt.Println(e * f)
    fmt.Println(f / e)
    fmt.Println(f % e)
    e++
    f--
    fmt.Println(e)
    fmt.Println(f)

    /*
    Assignment operators
    x+= y means x = x + y
    x-= y means x = x - y
    x*= y means x = x * y
    x/= y means x = x / y
    x%= y means x = x % y
    */
}
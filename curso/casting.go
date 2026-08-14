package main

import (
        "fmt"
        "strconv"
        "reflect"
)

func main(){
    integer := 2
    flotante := 2.5
    number := "34"

    fmt.Println("Input Type: ", reflect.TypeOf(integer))
    fmt.Println("Int to Float: ", float32(integer))
    fmt.Println("Input Type: ", reflect.TypeOf(flotante))
    fmt.Println("Float to Int: ", int(flotante))
    fmt.Println("Input Type: ", reflect.TypeOf(integer))
    fmt.Println("Int to string: ", strconv.Itoa(integer))
    fmt.Println("Input Type: ", reflect.TypeOf(number))
    /*
    strconv.Itoa(int) → retorna solo string (no error)
    strconv.Atoi(string) → retorna (int, error) (dos valores)
    Para ignorar valores usa _ (underscore), no - (guion)
    */
    num, _ := strconv.Atoi(number)
    fmt.Println("string to Int: ", num)
}

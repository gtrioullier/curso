package main

import "fmt"

func main(){
city := "London"
    {
    country := "UK"
    fmt.Println(country)
    fmt.Println(city)
    }
// country var in inner block can't be read by outer block
fmt.Println(city)
}
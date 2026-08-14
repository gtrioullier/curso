package main

import "fmt"

const global_var = "global scope"

func main(){
    var local_var string = "local var"
    fmt.Printf("%s : %s\n", global_var,local_var)
}
package main

import (
        "fmt"
)

func main(){
/*
for [initialization]; condition; post {
    execute
}
*/
    for i := 1; i <= 3; i++ {
        if i == 2 {
        continue  // will skip 2
        }
        fmt.Println(i)
    }

    i := 1
    for i <= 5{
        fmt.Println(i * i)
        i += 1
    }

    sum := 0
    for{
        sum++
        if sum == 25 {
            break  // will exit at 25
        }
    }
    fmt.Println(sum)
}
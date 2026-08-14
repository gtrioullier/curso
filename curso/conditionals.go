package main

import (
        "fmt"
)

func main(){
/*
if condition_1 {
    execute when 1 is true
} else if condition_2 {
    execute when 1 is false and 2 is true
} else if condition_3 {
    execute when 1 and 2 are false and 3 is true
} else {
    execute when all of the above are false
}
IMPORTANTE: no jode tanto la identación, pero si la forma de concatenar las condiciones.
es decir, "} else condition {"" o "} else {" deben estar en la misma línea.
El orden también , puesto que si una condición se cumple, el bucle termina
*/

/*
switch expression {
case value_1:
    execute when expression equals value_1
case value_2:
    execute when expression equals value_2
default:
    execute when expression doesn't match any defined value
}
los casos pueden tener más de un valor
El orden importa, puesto que si una condición se cumple, el bucle termina
existe la directiva fallthrough que fuerza la ejecución del caso siguiente inmediato,
se haya cumplido la condition o no
*/

    var i int = 10
    switch i {
    case -5:
        fmt.Println("-5")
    case 10:
        fmt.Println("10")
        fallthrough
    case 20:
        fmt.Println("20")
        fallthrough
    default:
        fmt.Println("default")
    }
}
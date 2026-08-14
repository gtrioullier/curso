package main

import "fmt"

/* NOTE: slices and maps are passed by reference by default

package main
import "fmt"

func modify(numbers ...int) {
    for i := range numbers {
            numbers[i] -= 5
    }
}
func main() {
    arr := []int{10, 20, 30}
    fmt.Println(arr)
    modify(arr...)
    fmt.Println(arr)
}

En Go, los ... tienen dos usos relacionados pero distintos en tu código:
1. En la declaración de la función: numbers ...int
Se llaman parámetros variádicos (variadic parameters). Permiten que una función acepte un número variable de argumentos del mismo tipo.
gofunc modify(numbers ...int) {
    // numbers se convierte en un slice []int dentro de la función
}
Dentro de la función, numbers es tratado como un []int (slice de enteros), sin importar cuántos argumentos se pasen.
2. En la llamada a la función: modify(arr...)
Se llama operador de expansión o spread operator (aunque en Go se conoce más formalmente como "unpacking" o "desempaquetado"). Desempaqueta un slice para pasarlo como argumentos individuales a una función variádica.
goarr := []int{10, 20, 30}
modify(arr...)  // Equivale a: modify(10, 20, 30)
```

## ¿Por qué se modifica el slice original?

En tu ejemplo, el slice `arr` se modifica porque los slices en Go son tipos de referencia. Cuando pasas `arr...`, estás desempaquetando los valores, pero la función variádica recibe un slice que apunta a los mismos datos subyacentes.

**Salida del programa:**
```
[10 20 30]
[5 15 25]
Otros ejemplos de uso
go// Puedes llamar a modify de varias formas:
modify(1, 2, 3, 4, 5)        // Argumentos individuales
modify(arr...)                // Desempaquetando un slice
modify()                      // Sin argumentos (numbers será un slice vacío)

*/


func modify(s *string){
    *s = "world!"
}

func main(){
    a := "Hello"
    fmt.Println(a)
    modify(&a)
    fmt.Println(a)

}
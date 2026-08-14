package main

import "fmt"

/* NOTE arrays are pass by value by default

package main
import "fmt"

func modify(numbers [3]int) {
	for i := range numbers {
			numbers[i] -= 5
	}
}
func main() {
	arr := [3]int{10, 20, 30}
	fmt.Println(arr)
	modify(arr)
	fmt.Println(arr)
}

gofunc modify(numbers [3]int) {  // Array de tamaño fijo
    // Recibe una COPIA completa del array
    numbers[i] -= 5  // Modifica la copia, no el original
}

arr := [3]int{10, 20, 30}
modify(arr)  // Se copia todo el array
```

El array completo se copia al pasar a la función. Cualquier modificación afecta solo a la copia local.

**Salida:**
```
[10 20 30]
[10 20 30]  // No se modificó

Si quieres modificar el array original, usa un puntero:
gofunc modify(numbers *[3]int) {
    for i := range numbers {
        numbers[i] -= 5
    }
}

arr := [3]int{10, 20, 30}
modify(&arr)  // Ahora sí se modifica el original
Resumen: Los arrays en Go son tipos de valor (se copian), mientras que los slices son tipos de referencia (comparten los datos subyacentes).

*/

func modify(s string) string{
    s = "world!"
    return s
}

func main(){
    a := "Hello"
    fmt.Println(a)
    b := modify(a)
    fmt.Println(a)
    fmt.Println(b)
}
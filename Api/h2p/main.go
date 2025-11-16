package main

import (
	"fmt"
	"time"
)

type Potato struct {
	Number int
}

// Lógica del nodo
func nodo(id int, value int, prev chan Potato, next chan Potato, inbox chan Potato) {
	for {
		p := <-inbox
		fmt.Printf("Nodo %d recibió %d\n", id, p.Number)

		if p.Number <= 0 {
			fmt.Printf("Nodo %d: El valor llegó a 0 → FIN\n", id)
			return
		}

		// Lógica pedida
		if p.Number%value == 0 {
			fmt.Printf("Nodo %d: %d es múltiplo de %d → envío al nodo ANTERIOR\n", id, p.Number, value)
			prev <- Potato{p.Number - 1}
		} else {
			fmt.Printf("Nodo %d: %d no es múltiplo de %d → envío al nodo SIGUIENTE\n", id, p.Number, value)
			next <- Potato{p.Number - 1}
		}
	}
}

func main() {
	var n int
	fmt.Print("Cantidad de nodos: ")
	fmt.Scan(&n)

	// Valores de cada nodo
	values := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Valor del nodo %d: ", i)
		fmt.Scan(&values[i])
	}

	// Crear canales
	ch := make([]chan Potato, n)
	for i := 0; i < n; i++ {
		ch[i] = make(chan Potato)
	}

	// Crear nodos con goroutines
	for i := 0; i < n; i++ {
		prev := ch[(i-1+n)%n] // nodo anterior (circular)
		next := ch[(i+1)%n]   // siguiente nodo
		go nodo(i, values[i], prev, next, ch[i])
	}

	// Enviar número inicial
	var start int
	fmt.Print("Número inicial del hot potato: ")
	fmt.Scan(&start)

	fmt.Printf("\nIniciando en nodo 0 con número %d...\n\n", start)
	ch[0] <- Potato{start}

	// Para que main no termine
	time.Sleep(time.Hour)
}

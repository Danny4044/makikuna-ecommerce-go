package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"makikuna-ecommerce-go/internal/carrito"
	"makikuna-ecommerce-go/internal/errores"
	"makikuna-ecommerce-go/internal/notificacion"
	"makikuna-ecommerce-go/internal/pago"
	"makikuna-ecommerce-go/internal/producto"
)

func main() {
	repo := producto.NewRepositorioMemoria()

	pulsera, _ := producto.NewProducto("P001", "Pulsera de acero trenzada", producto.Pulsera, 2550, 10)
	collar, _ := producto.NewProducto("C001", "Collar de cuero negro", producto.Collar, 4000, 5)
	_ = repo.Guardar(pulsera)
	_ = repo.Guardar(collar)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "MAKIKUNA API: disponible")
	})

	// Endpoint de demostración: calcula subtotal con descuento del 10%.
	http.HandleFunc("/carrito/demo", func(w http.ResponseWriter, r *http.Request) {
		items := []carrito.ItemCarrito{
			{Producto: pulsera, Cantidad: 2},
			{Producto: collar, Cantidad: 1},
		}
		subtotal, err := carrito.CalcularSubtotal(items, carrito.DescuentoPorcentaje{Porcentaje: 10})
		if err != nil {
			if errors.Is(err, errores.ErrStockInsuficiente) {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]int{"subtotalCentavos": subtotal})
	})

	// Endpoint de demostración: pago simulado + notificación.
	http.HandleFunc("/pago/demo", func(w http.ResponseWriter, r *http.Request) {
		procesador := pago.ProcesadorSimulado{}
		notificador := notificacion.NotificadorConsola{}
		if err := procesador.Cobrar(5000, "tok_demo"); err != nil {
			http.Error(w, err.Error(), http.StatusPaymentRequired)
			return
		}
		_ = notificador.Enviar("cliente@makikuna.com", "Pedido confirmado")
		fmt.Fprint(w, "Pago y notificación OK")
	})

	log.Println("MAKIKUNA API escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

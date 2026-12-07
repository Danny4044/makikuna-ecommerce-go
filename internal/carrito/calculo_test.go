package carrito_test

import (
	"errors"
	"testing"

	"makikuna-ecommerce-go/internal/carrito"
	"makikuna-ecommerce-go/internal/errores"
	"makikuna-ecommerce-go/internal/producto"
)

func TestCalcularSubtotalConDescuento(t *testing.T) {
	p, _ := producto.NewProducto("P001", "Pulsera", producto.Pulsera, 1000, 5)
	items := []carrito.ItemCarrito{{Producto: p, Cantidad: 2}}

	got, err := carrito.CalcularSubtotal(items, carrito.DescuentoPorcentaje{Porcentaje: 10})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	want := 1800 // 1000 * 0.9 * 2
	if got != want {
		t.Errorf("subtotal = %d; want %d", got, want)
	}
}

func TestCalcularSubtotalStockInsuficiente(t *testing.T) {
	p, _ := producto.NewProducto("P001", "Pulsera", producto.Pulsera, 1000, 1)
	items := []carrito.ItemCarrito{{Producto: p, Cantidad: 5}}

	_, err := carrito.CalcularSubtotal(items, carrito.SinDescuento{})
	if !errors.Is(err, errores.ErrStockInsuficiente) {
		t.Errorf("se esperaba ErrStockInsuficiente, se obtuvo: %v", err)
	}
}

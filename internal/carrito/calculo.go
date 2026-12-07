package carrito

import (
	"fmt"

	"makikuna-ecommerce-go/internal/errores"
	"makikuna-ecommerce-go/internal/producto"
)

type ItemCarrito struct {
	Producto producto.Producto
	Cantidad int
}

// CalcularSubtotal recorre los ítems y valida reglas del negocio.
// COMPLEJIDAD: O(n) por el ciclo for. Valida activo, cantidad y stock.
// Usa centavos (int) para evitar errores de precisión con float.
func CalcularSubtotal(items []ItemCarrito, estrategia EstrategiaDescuento) (int, error) {
	if len(items) == 0 {
		return 0, errores.ErrorValidacion{Campo: "items", Mensaje: "el carrito está vacío"}
	}

	subtotal := 0
	for _, item := range items {
		if !item.Producto.Activo() {
			return 0, fmt.Errorf("producto %s inactivo: %w", item.Producto.ID(), errores.ErrProductoNoEncontrado)
		}
		if item.Cantidad <= 0 {
			return 0, errores.ErrorValidacion{Campo: "cantidad", Mensaje: "debe ser mayor a cero"}
		}
		if item.Producto.Stock() < item.Cantidad {
			return 0, fmt.Errorf("%w: producto %s, solicitado %d, disponible %d", errores.ErrStockInsuficiente, item.Producto.ID(), item.Cantidad, item.Producto.Stock())
		}
		precioConDescuento := estrategia.Aplicar(item.Producto.PrecioCentavos())
		subtotal += precioConDescuento * item.Cantidad
	}
	return subtotal, nil
}

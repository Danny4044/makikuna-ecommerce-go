package pedido_test

import (
	"errors"
	"testing"

	"makikuna-ecommerce-go/internal/errores"
	"makikuna-ecommerce-go/internal/pedido"
)

func TestPuedeCambiarEstado(t *testing.T) {
	err := pedido.PuedeCambiarEstado(pedido.Pendiente, pedido.Pagado)
	if err != nil {
		t.Errorf("Se esperaba transición válida, dio error: %v", err)
	}

	err = pedido.PuedeCambiarEstado(pedido.Entregado, pedido.Pendiente)
	if !errors.Is(err, errores.ErrTransicionInvalida) {
		t.Errorf("Se esperaba ErrTransicionInvalida, se obtuvo: %v", err)
	}
}

package pedido

import (
	"fmt"

	"makikuna-ecommerce-go/internal/errores"
)

type Estado string

const (
	Pendiente Estado = "pendiente"
	Pagado    Estado = "pagado"
	Enviado   Estado = "enviado"
	Entregado Estado = "entregado"
	Cancelado Estado = "cancelado"
)

// PuedeCambiarEstado valida transiciones permitidas usando un switch.
// Retorna un error centinela si la transición no está permitida.
func PuedeCambiarEstado(actual, siguiente Estado) error {
	switch actual {
	case Pendiente:
		if siguiente == Pagado || siguiente == Cancelado {
			return nil
		}
	case Pagado:
		if siguiente == Enviado || siguiente == Cancelado {
			return nil
		}
	case Enviado:
		if siguiente == Entregado {
			return nil
		}
	case Entregado, Cancelado:
		return fmt.Errorf("%w: estado final %s no permite cambios", errores.ErrTransicionInvalida, actual)
	}
	return fmt.Errorf("%w: %s → %s", errores.ErrTransicionInvalida, actual, siguiente)
}

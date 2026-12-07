package pago

import (
	"fmt"
	"makikuna-ecommerce-go/internal/errores"
)

type ProcesadorSimulado struct{}

func (ProcesadorSimulado) Cobrar(montoCentavos int, token string) error {
	if token == "" {
		return fmt.Errorf("%w: token vacío", errores.ErrPagoRechazado)
	}
	if montoCentavos <= 0 {
		return fmt.Errorf("%w: monto inválido %d", errores.ErrPagoRechazado, montoCentavos)
	}
	return nil
}

var _ ProcesadorPago = (*ProcesadorSimulado)(nil)

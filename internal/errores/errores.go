package errores

import "errors"

// Errores centinela: permiten comparación con errors.Is desde otros paquetes.
var (
	ErrProductoNoEncontrado = errors.New("producto no encontrado")
	ErrStockInsuficiente    = errors.New("stock insuficiente")
	ErrTransicionInvalida   = errors.New("transición de estado inválida")
	ErrPagoRechazado        = errors.New("pago rechazado")
)

// ErrorValidacion es un error personalizado con campo y mensaje.
type ErrorValidacion struct {
	Campo   string
	Mensaje string
}

func (e ErrorValidacion) Error() string {
	return e.Campo + ": " + e.Mensaje
}

package pago

// ProcesadorPago abstrae la pasarela de pago.
type ProcesadorPago interface {
	Cobrar(montoCentavos int, token string) error
}

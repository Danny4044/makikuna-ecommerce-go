package carrito

// EstrategiaDescuento permite distintas reglas sin modificar CalcularSubtotal.
type EstrategiaDescuento interface {
	Aplicar(precioCentavos int) int
}

type SinDescuento struct{}

func (SinDescuento) Aplicar(precioCentavos int) int { return precioCentavos }

type DescuentoPorcentaje struct{ Porcentaje int }

func (d DescuentoPorcentaje) Aplicar(precioCentavos int) int {
	if d.Porcentaje <= 0 || d.Porcentaje > 100 {
		return precioCentavos
	}
	return precioCentavos * (100 - d.Porcentaje) / 100
}

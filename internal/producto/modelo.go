package producto

import (
	"encoding/json"
	"fmt"

	"makikuna-ecommerce-go/internal/errores"
)

type Categoria string

const (
	Pulsera Categoria = "pulsera"
	Collar  Categoria = "collar"
)

// Producto representa un accesorio masculino con ENCAPSULACIÓN.
// Todos los campos son privados (minúscula).
type Producto struct {
	id             string
	nombre         string
	categoria      Categoria
	precioCentavos int
	stock          int
	activo         bool
}

// NewProducto es el constructor. Valida que los datos sean correctos antes de crear el producto.
func NewProducto(id, nombre string, categoria Categoria, precioCentavos, stock int) (Producto, error) {
	if id == "" {
		return Producto{}, errores.ErrorValidacion{Campo: "id", Mensaje: "no puede estar vacío"}
	}
	if nombre == "" {
		return Producto{}, errores.ErrorValidacion{Campo: "nombre", Mensaje: "no puede estar vacío"}
	}
	if precioCentavos <= 0 {
		return Producto{}, errores.ErrorValidacion{Campo: "precioCentavos", Mensaje: "debe ser mayor a cero"}
	}

	return Producto{
		id:             id,
		nombre:         nombre,
		categoria:      categoria,
		precioCentavos: precioCentavos,
		stock:          stock,
		activo:         true,
	}, nil
}

// Getters (métodos para leer los datos privados)
func (p Producto) ID() string           { return p.id }
func (p Producto) Nombre() string       { return p.nombre }
func (p Producto) Categoria() Categoria { return p.categoria }
func (p Producto) PrecioCentavos() int  { return p.precioCentavos }
func (p Producto) Stock() int           { return p.stock }
func (p Producto) Activo() bool         { return p.activo }

// DescontarStock retorna una copia del producto con menos stock
func (p Producto) DescontarStock(cantidad int) (Producto, error) {
	if p.stock < cantidad {
		return p, fmt.Errorf("%w: producto %s, solicitado %d, disponible %d", errores.ErrStockInsuficiente, p.id, cantidad, p.stock)
	}
	p.stock -= cantidad
	return p, nil
}

// Desactivar cambia el estado del producto a inactivo
func (p *Producto) Desactivar() error {
	p.activo = false
	return nil
}

// MarshalJSON permite que el producto se convierta a JSON
// sin romper la encapsulación de sus campos privados.
func (p Producto) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID             string    `json:"id"`
		Nombre         string    `json:"nombre"`
		Categoria      Categoria `json:"categoria"`
		PrecioCentavos int       `json:"precio_centavos"`
		Stock          int       `json:"stock"`
		Activo         bool      `json:"activo"`
	}{
		ID:             p.id,
		Nombre:         p.nombre,
		Categoria:      p.categoria,
		PrecioCentavos: p.precioCentavos,
		Stock:          p.stock,
		Activo:         p.activo,
	})
}

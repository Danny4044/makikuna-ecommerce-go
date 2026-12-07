package cliente

import "errors"

// Cliente representa al comprador de Makikuna (Encapsulado).
type Cliente struct {
	id     string
	nombre string
	email  string
}

func NewCliente(id, nombre, email string) (Cliente, error) {
	if id == "" || nombre == "" || email == "" {
		return Cliente{}, errors.New("todos los campos son obligatorios")
	}
	return Cliente{id: id, nombre: nombre, email: email}, nil
}

func (c Cliente) ID() string     { return c.id }
func (c Cliente) Nombre() string { return c.nombre }
func (c Cliente) Email() string  { return c.email }

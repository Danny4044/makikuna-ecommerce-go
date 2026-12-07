package producto

import (
	"fmt"

	"makikuna-ecommerce-go/internal/errores"
)

type RepositorioMemoria struct {
	datos map[string]Producto
}

func NewRepositorioMemoria() *RepositorioMemoria {
	return &RepositorioMemoria{datos: make(map[string]Producto)}
}

func (r *RepositorioMemoria) Guardar(p Producto) error {
	r.datos[p.ID()] = p
	return nil
}

func (r *RepositorioMemoria) BuscarPorID(id string) (Producto, error) {
	p, ok := r.datos[id]
	if !ok {
		return Producto{}, fmt.Errorf("%w: id=%s", errores.ErrProductoNoEncontrado, id)
	}
	return p, nil
}

func (r *RepositorioMemoria) Listar() ([]Producto, error) {
	lista := make([]Producto, 0, len(r.datos))
	for _, p := range r.datos {
		lista = append(lista, p)
	}
	return lista, nil
}

// Verificación en tiempo de compilación de que cumple la interfaz
var _ RepositorioProducto = (*RepositorioMemoria)(nil)

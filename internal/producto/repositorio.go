package producto

// RepositorioProducto abstrae la persistencia (base de datos o memoria).
type RepositorioProducto interface {
	Guardar(p Producto) error
	BuscarPorID(id string) (Producto, error)
	Listar() ([]Producto, error)
}

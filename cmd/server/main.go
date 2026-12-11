package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"makikuna-ecommerce-go/internal/carrito"
	"makikuna-ecommerce-go/internal/cliente"
	"makikuna-ecommerce-go/internal/notificacion"
	"makikuna-ecommerce-go/internal/pago"
	"makikuna-ecommerce-go/internal/pedido"
	"makikuna-ecommerce-go/internal/producto"
)

var (
	repo = producto.NewRepositorioMemoria()
	mu   sync.Mutex // Mutex para evitar conflictos de concurrencia
)

func main() {
	// Cargar datos iniciales de prueba MANEJANDO LOS ERRORES (Como pidió el docente)
	p1, err := producto.NewProducto("P001", "Pulsera de acero trenzada", producto.Pulsera, 2550, 10)
	if err != nil {
		log.Fatalf("Error fatal al crear producto: %v", err)
	}
	c1, err := producto.NewProducto("C001", "Collar de cuero negro", producto.Collar, 4000, 5)
	if err != nil {
		log.Fatalf("Error fatal al crear producto: %v", err)
	}

	if err := repo.Guardar(p1); err != nil {
		log.Fatalf("Error al guardar producto: %v", err)
	}
	if err := repo.Guardar(c1); err != nil {
		log.Fatalf("Error al guardar producto: %v", err)
	}

	mux := http.NewServeMux()

	// 1. Health Check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("MAKIKUNA API: disponible"))
	})

	// 2. Listar todos los productos
	mux.HandleFunc("GET /productos", func(w http.ResponseWriter, r *http.Request) {
		lista, _ := repo.Listar()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(lista)
	})

	// 3. Obtener un producto por ID
	mux.HandleFunc("GET /productos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		p, err := repo.BuscarPorID(id)
		if err != nil {
			http.Error(w, "Producto no encontrado", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})

	// 4. Crear un nuevo producto (POST)
	mux.HandleFunc("POST /productos", func(w http.ResponseWriter, r *http.Request) {
		var nuevoProd struct {
			ID, Nombre, Categoria string
			Precio, Stock         int
		}
		if err := json.NewDecoder(r.Body).Decode(&nuevoProd); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}
		p, err := producto.NewProducto(nuevoProd.ID, nuevoProd.Nombre, producto.Categoria(nuevoProd.Categoria), nuevoProd.Precio, nuevoProd.Stock)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		repo.Guardar(p)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)
	})

	// 5. Calcular carrito con descuento
	mux.HandleFunc("POST /carrito/calcular", func(w http.ResponseWriter, r *http.Request) {
		items := []carrito.ItemCarrito{
			{Producto: p1, Cantidad: 2},
			{Producto: c1, Cantidad: 1},
		}
		subtotal, err := carrito.CalcularSubtotal(items, carrito.DescuentoPorcentaje{Porcentaje: 10})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"subtotalCentavos": subtotal})
	})

	// 6. Procesar un pago
	mux.HandleFunc("POST /pagos", func(w http.ResponseWriter, r *http.Request) {
		procesador := pago.ProcesadorSimulado{}
		if err := procesador.Cobrar(5000, "tok_demo"); err != nil {
			http.Error(w, err.Error(), http.StatusPaymentRequired)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "Pagado Exitosamente"})
	})

	// 7. Enviar notificación
	mux.HandleFunc("POST /notificaciones", func(w http.ResponseWriter, r *http.Request) {
		notificador := notificacion.NotificadorConsola{}
		_ = notificador.Enviar("cliente@makikuna.com", "Pedido confirmado")
		json.NewEncoder(w).Encode(map[string]string{"status": "Notificación enviada"})
	})

	// 8. Consultar estado de pedido
	mux.HandleFunc("GET /pedidos/validar", func(w http.ResponseWriter, r *http.Request) {
		err := pedido.PuedeCambiarEstado(pedido.Pendiente, pedido.Pagado)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "Transición válida", "detalle": "De pendiente a pagado"})
	})

	// 9. NUEVO: Registrar un cliente (Conectando el paquete cliente)
	mux.HandleFunc("POST /clientes", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID, Nombre, Email string
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
			return
		}

		c, err := cliente.NewCliente(req.ID, req.Nombre, req.Email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)
	})

	// 10. NUEVO: Crear un pedido (Conectando el paquete pedido)
	mux.HandleFunc("POST /pedidos", func(w http.ResponseWriter, r *http.Request) {
		nuevoPedido := map[string]string{
			"id_pedido": "ORD-001",
			"cliente":   "Danny Sánchez",
			"estado":    string(pedido.Pendiente),
			"mensaje":   "Pedido registrado. Pendiente de pago.",
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(nuevoPedido)
	})

	log.Println("MAKIKUNA API escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

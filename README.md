# MAKIKUNA - Sistema de Gestión de E-commerce Backend

**Estudiante:** Danny Sánchez
**Institución:** Universidad Internacional del Ecuador (UIDE)
**Fecha:** 11 de Diciembre de 2026
**Materia:** Programación Orientada a Objetos 1-CIB-3A

## 🎯 Objetivo del Programa
Desarrollar un backend escalable y eficiente en Go para la tienda de accesorios masculinos Makikuna. El sistema aplica Programación Orientada a Objetos (POO) idiomática, encapsulación, manejo de errores y concurrencia para gestionar productos, clientes, carritos, pagos y pedidos mediante servicios web RESTful.

## 🚀 Funcionalidades Principales (10 Servicios Web)
El sistema expone los siguientes endpoints que se comunican mediante formato JSON:

1. `GET /health`: Verifica el estado del servidor.
2. `GET /productos`: Lista todos los productos registrados (serialización JSON).
3. `GET /productos/{id}`: Busca un producto específico por su ID.
4. `POST /productos`: Registra un nuevo producto validando los datos (Encapsulación).
5. `POST /carrito/calcular`: Calcula el subtotal del carrito aplicando descuentos.
6. `POST /pagos`: Simula el procesamiento de un pago usando la interfaz `ProcesadorPago`.
7. `POST /notificaciones`: Simula el envío de un correo al cliente usando la interfaz `Notificador`.
8. `GET /pedidos/validar`: Verifica si una transición de estado de pedido es válida.
9. `POST /clientes`: Registra un nuevo comprador (Conecta el paquete `cliente`).
10. `POST /pedidos`: Genera un nuevo pedido en estado "pendiente" (Conecta el paquete `pedido`).

## 🛠️ Tecnologías y Conceptos Aplicados
*   **Lenguaje:** Go 1.22
*   **Encapsulación:** Uso de campos privados (minúsculas), constructores validantes (`NewProducto`, `NewCliente`) y el método `MarshalJSON` para exponer datos de forma segura sin romper la privacidad.
*   **Interfaces:** Implementación de interfaces implícitas para Pago, Notificación y Repositorio.
*   **Concurrencia:** Uso de `sync.Mutex` para proteger el acceso al repositorio en memoria ante múltiples peticiones simultáneas.
*   **Manejo de Errores:** Errores centinela (`errors.Is`), errores personalizados (`ErrorValidacion`) y manejo estricto sin descartar errores.

## ✅ Correcciones y Mejoras (Feedback del Docente)
En respuesta a la retroalimentación recibida en el Autónomo 2, se implementaron las siguientes mejoras estructurales para el Proyecto Final:

1.  **Manejo de Errores:** Se eliminó por completo la práctica de descartar errores usando el identificador en blanco (`_`). Ahora, la creación de entidades utiliza `log.Fatalf` al inicio y respuestas HTTP 400 (Bad Request) en las peticiones para capturar y manejar cada validación de forma segura.
2.  **Acoplamiento de Paquetes:** Los paquetes `cliente` y `pedido` ahora están totalmente conectados al servidor principal (`main.go`) mediante los endpoints `POST /clientes` y `POST /pedidos`.
3.  **Ampliación de Rutas:** El servidor pasó de tener 3 rutas de demostración a **10 servicios web funcionales** y documentados.
4.  **Decisiones de Diseño:** Se documenta el uso de tipos `int` (centavos) en lugar de `float64` para evitar errores de coma flotante en transacciones financieras.

## 💻 Instalación y Ejecución
1. Clonar el repositorio:
   ```bash
   git clone https://github.com/Danny4044/makikuna-ecommerce-go.git
   cd makikuna-ecommerce-go
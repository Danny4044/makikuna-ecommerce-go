# MAKIKUNA - Sistema de Gestión de E-commerce

**Estudiante:** Danny Sánchez
**Institución:** Universidad Internacional del Ecuador (UIDE)
**Fecha:** 11 de Diciembre de 2026

## Objetivo del Programa
Desarrollar un backend escalable y eficiente en Go para la tienda de accesorios masculinos Makikuna. El sistema aplica Programación Orientada a Objetos (POO) idiomática, encapsulación, manejo de errores y concurrencia para gestionar productos, carritos, pagos y pedidos mediante servicios web.

## Funcionalidades Principales (8 Servicios Web)
El sistema expone los siguientes endpoints (servicios) que se comunican mediante formato JSON:

1. `GET /health`: Verifica el estado del servidor.
2. `GET /productos`: Lista todos los productos registrados (serialización JSON).
3. `GET /productos/{id}`: Busca un producto específico por su ID.
4. `POST /productos`: Registra un nuevo producto validando los datos (Encapsulación).
5. `POST /carrito/calcular`: Calcula el subtotal del carrito aplicando descuentos.
6. `POST /pagos`: Simula el procesamiento de un pago usando la interfaz `ProcesadorPago`.
7. `POST /notificaciones`: Simula el envío de un correo al cliente usando la interfaz `Notificador`.
8. `GET /pedidos/validar`: Verifica si una transición de estado de pedido es válida.

## Tecnologías y Conceptos Aplicados
*   **Lenguaje:** Go 1.22
*   **Encapsulación:** Uso de campos privados (minúsculas) y constructores (`NewProducto`).
*   **Interfaces:** Implementación de interfaces implícitas para Pago, Notificación y Repositorio.
*   **Concurrencia:** Uso de `sync.Mutex` para proteger el acceso al repositorio en memoria.
*   **Manejo de Errores:** Errores centinela (`errors.Is`) y errores personalizados.

## Repositorio
Código fuente completo disponible en: [GitHub](https://github.com/Danny4044/makikuna-ecommerce-go)
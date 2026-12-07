package notificacion

import "fmt"

type NotificadorConsola struct{}

func (NotificadorConsola) Enviar(destino, mensaje string) error {
	fmt.Printf("[NOTIFICACIÓN] Para: %s | %s\n", destino, mensaje)
	return nil
}

var _ Notificador = (*NotificadorConsola)(nil)

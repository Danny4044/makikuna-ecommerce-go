package notificacion

type Notificador interface {
	Enviar(destino, mensaje string) error
}

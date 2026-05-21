package main

import (
	"log"
	"net"
	"os"
	"sd-broadcast/internal/registro"
	"sd-broadcast/pkg/protocolo"
)

const puertoPorDefecto = "4000"

func main() {

	puerto := os.Getenv("PUERTO")

	if puerto == "" {
		puerto = puertoPorDefecto
	}

	escuchador, err := net.Listen("tcp", ":"+puerto)

	if err != nil {
		log.Fatalf("No se pudo iniciar el escuchador: %v", err)
	}

	defer escuchador.Close()

	log.Printf("Servidor de broadcast escuchando en :%s", puerto)

	//TODO 8
	registroClientes := registro.NuevoRegistro()

	//TODO 9
	//go iniciarDescubrimientoUDP(puerto)

	for {

		conexion, err := escuchador.Accept()

		if err != nil {
			log.Printf("Error al aceptar conexión: %v", err)
			continue
		}

		//TODO 10
		go manejarCliente(conexion, registroClientes)
	}
}

func manejarCliente(
	conexion net.Conn,
	registroClientes *registro.RegistroClientes,
) {

	defer conexion.Close()

	//TODO 11
	mensajeIdentificacion, err := protocolo.Decodificar(conexion)

	if err != nil {
		log.Printf("Error leyendo identificación: %v", err)
		return
	}

	nombreCliente := mensajeIdentificacion.Emisor

	log.Printf(
		"Cliente conectado: %s desde %s",
		nombreCliente,
		conexion.RemoteAddr(),
	)

	//TODO 12
	registroClientes.Agregar(nombreCliente, conexion)

	//TODO 13
	difundirMensaje(
		registroClientes,
		protocolo.NuevoMensaje(
			"Sistema",
			nombreCliente+" se unió",
			"sistema",
		),
		nombreCliente,
	)

	//TODO 14
	defer registroClientes.Eliminar(nombreCliente)

	defer difundirMensaje(
		registroClientes,
		protocolo.NuevoMensaje(
			"Sistema",
			nombreCliente+" se desconectó",
			"sistema",
		),
		nombreCliente,
	)

	//TODO 15
	for {

		mensaje, err := protocolo.Decodificar(conexion)

		if err != nil {
			break
		}

		if mensaje.Tipo == "broadcast" {

			difundirMensaje(
				registroClientes,
				mensaje,
				nombreCliente,
			)
		}
	}

	log.Printf("Cliente desconectado: %s", nombreCliente)
}

//difundirMensaje envía un mensaje a todos los clientes menos  al emisor indicado
func difundirMensaje(
	registroClientes *registro.RegistroClientes,
	mensaje protocolo.Mensaje,
	exceptoEmisor string,
) {

	//TODO 16
	conexiones := registroClientes.ObtenerConexiones()

	//TODO 17
	for _, conexion := range conexiones {

		//TODO 18
		err := protocolo.Codificar(conexion, mensaje)

		//TODO 19
		if err != nil {
			continue
		}
	}
}
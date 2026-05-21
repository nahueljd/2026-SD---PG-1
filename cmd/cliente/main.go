package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"sd-broadcast/pkg/protocolo"
)

func main() {

	direccionServidor := os.Getenv("SERVIDOR")

	if direccionServidor == "" {
		direccionServidor = "localhost:4000"
	}

	nombre := os.Getenv("NOMBRE")

	if nombre == "" {

		fmt.Print("Ingrese su nombre: ")

		lector := bufio.NewReader(os.Stdin)

		nombreBytes, _, _ := lector.ReadLine()

		nombre = string(nombreBytes)
	}

	// TODO 20
	conexion, err := net.Dial("tcp", direccionServidor)

	if err != nil {
		log.Fatal("Error conectando:", err)
	}

	defer conexion.Close()

	log.Println("Conectado al servidor")

	// TODO 21
	mensajeIdentificacion := protocolo.NuevoMensaje(
		nombre,
		"",
		"identificacion",
	)

	err = protocolo.Codificar(conexion, mensajeIdentificacion)

	if err != nil {
		log.Println("Error enviando identificación:", err)
		return
	}

	// TODO 22
	go recibirMensajes(conexion)

	// TODO 23
	lector := bufio.NewReader(os.Stdin)

	for {

		texto, err := lector.ReadString('\n')

		if err != nil {
			log.Println("Error leyendo stdin:", err)
			return
		}

		texto = strings.TrimSpace(texto)

		if texto == "" {
			continue
		}

		mensaje := protocolo.NuevoMensaje(
			nombre,
			texto,
			"broadcast",
		)

		err = protocolo.Codificar(conexion, mensaje)

		if err != nil {
			log.Println("Error enviando mensaje:", err)
			return
		}
	}
}

// recibirMensajes lee continuamente desde la conexión e imprime en consola
func recibirMensajes(conexion net.Conn) {

	// TODO 24
	for {

		mensaje, err := protocolo.Decodificar(conexion)

		if err != nil {
			log.Println("Desconectado del servidor")
			return
		}

		fmt.Printf(
			"\n[%s] %s: %s\n",
			mensaje.Timestamp.Format("15:04:05"),
			mensaje.Emisor,
			mensaje.Contenido,
		)
	}
}
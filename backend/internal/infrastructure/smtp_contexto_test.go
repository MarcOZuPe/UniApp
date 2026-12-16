package infra

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	modelo "uniapp/internal/domain/acceso"
)

func servidorSMTPSimulado(t *testing.T) (string, <-chan string) {
	t.Helper()
	escucha, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = escucha.Close() })
	recibido := make(chan string, 1)
	go func() {
		conexion, err := escucha.Accept()
		if err != nil {
			return
		}
		defer conexion.Close()
		lector := bufio.NewReader(conexion)
		escribir := func(texto string) { _, _ = conexion.Write([]byte(texto)) }
		escribir("220 localhost ESMTP\r\n")
		var datos strings.Builder
		for {
			linea, err := lector.ReadString('\n')
			if err != nil {
				return
			}
			linea = strings.TrimRight(linea, "\r\n")
			switch {
			case strings.HasPrefix(linea, "EHLO"), strings.HasPrefix(linea, "HELO"):
				escribir("250 localhost\r\n")
			case strings.HasPrefix(linea, "MAIL FROM"), strings.HasPrefix(linea, "RCPT TO"):
				escribir("250 OK\r\n")
			case linea == "DATA":
				escribir("354 Continuar\r\n")
				for {
					dato, err := lector.ReadString('\n')
					if err != nil {
						return
					}
					if dato == ".\r\n" {
						break
					}
					datos.WriteString(dato)
				}
				escribir("250 OK\r\n")
			case linea == "QUIT":
				escribir("221 Adios\r\n")
				recibido <- datos.String()
				return
			default:
				escribir("250 OK\r\n")
			}
		}
	}()
	return escucha.Addr().String(), recibido
}

func TestEnviarSMTPConContexto(t *testing.T) {
	direccion, recibido := servidorSMTPSimulado(t)
	envio := EnvioSMTP{
		Servidor:      direccion,
		Host:          "localhost",
		Remitente:     "de@example.test",
		Destinatarios: []string{"a@example.test"},
		Contenido:     []byte("Subject: Hola\r\n\r\nCuerpo del correo"),
	}
	if err := enviarSMTPConContexto(context.Background(), envio); err != nil {
		t.Fatalf("envío SMTP falló: %v", err)
	}
	select {
	case datos := <-recibido:
		if !strings.Contains(datos, "Cuerpo del correo") {
			t.Fatalf("contenido no recibido: %q", datos)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("el servidor simulado no recibió el mensaje")
	}
}

func TestEnviarSMTPConContextoErrores(t *testing.T) {
	cancelado, cancelar := context.WithCancel(context.Background())
	cancelar()
	if err := enviarSMTPConContexto(cancelado, EnvioSMTP{Servidor: "127.0.0.1:1"}); err == nil {
		t.Fatal("un contexto cancelado debe fallar")
	}
	if err := enviarSMTPConContexto(context.Background(), EnvioSMTP{Servidor: "direccion-invalida"}); err == nil {
		t.Fatal("un servidor inválido debe fallar")
	}
	mailer := SMTPMailer{Host: "127.0.0.1", Puerto: "1", Remitente: "de@example.test"}
	if err := mailer.Enviar(context.Background(), mensajePruebaSMTP()); err == nil {
		t.Fatal("un puerto cerrado debe fallar")
	}
	transporte := transporteSMTPFalso{}
	mailerConTransporte := SMTPMailer{
		Host: "localhost", Puerto: "25", Remitente: "de@example.test", transporte: transporte,
	}
	if err := mailerConTransporte.Enviar(context.Background(), mensajePruebaSMTP()); err != nil {
		t.Fatalf("transporte inyectado falló: %v", err)
	}
}

type transporteSMTPFalso struct{}

func (transporteSMTPFalso) EnviarCorreo(envio EnvioSMTP) error {
	if envio.Servidor == "" || fmt.Sprint(envio.Destinatarios) == "[]" {
		return fmt.Errorf("envío incompleto")
	}
	return nil
}

func mensajePruebaSMTP() modelo.Mensaje {
	return modelo.Mensaje{Para: "a@example.test", Asunto: "Asunto", Cuerpo: "Cuerpo"}
}

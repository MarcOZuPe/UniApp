package infra

import (
	"context"
	"crypto/tls"
	"net"
	"net/smtp"
	"time"
)

func enviarSMTPConContexto(ctx context.Context, e EnvioSMTP) error {
	ctx, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()

	cliente, cerrar, err := abrirClienteSMTP(ctx, e.Servidor)
	if err != nil {
		return err
	}
	defer cerrar()

	if err := prepararClienteSMTP(cliente, e); err != nil {
		return err
	}
	if err := enviarCuerpoSMTP(cliente, e); err != nil {
		return err
	}
	return cliente.Quit()
}

func abrirClienteSMTP(ctx context.Context, servidor string) (*smtp.Client, func(), error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", servidor)
	if err != nil {
		return nil, nil, err
	}
	limite, _ := ctx.Deadline()
	if err := conn.SetDeadline(limite); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	detener := context.AfterFunc(ctx, func() { _ = conn.Close() })
	host, _, err := net.SplitHostPort(servidor)
	if err != nil {
		detener()
		_ = conn.Close()
		return nil, nil, err
	}
	cliente, err := smtp.NewClient(conn, host)
	if err != nil {
		detener()
		_ = conn.Close()
		return nil, nil, err
	}
	cerrar := func() {
		_ = cliente.Close()
		detener()
		_ = conn.Close()
	}
	return cliente, cerrar, nil
}

func prepararClienteSMTP(cliente *smtp.Client, e EnvioSMTP) error {
	host, _, err := net.SplitHostPort(e.Servidor)
	if err != nil {
		return err
	}
	if ok, _ := cliente.Extension("STARTTLS"); ok {
		if err := cliente.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	autenticacion := e.Autenticacion
	if autenticacion == nil && e.Usuario != "" {
		autenticacion = smtp.PlainAuth("", e.Usuario, e.Clave, e.Host)
	}
	if autenticacion != nil {
		if err := cliente.Auth(autenticacion); err != nil {
			return err
		}
	}
	return nil
}

func enviarCuerpoSMTP(cliente *smtp.Client, e EnvioSMTP) error {
	if err := cliente.Mail(e.Remitente); err != nil {
		return err
	}
	for _, destino := range e.Destinatarios {
		if err := cliente.Rcpt(destino); err != nil {
			return err
		}
	}
	writer, err := cliente.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(e.Contenido); err != nil {
		return err
	}
	return writer.Close()
}

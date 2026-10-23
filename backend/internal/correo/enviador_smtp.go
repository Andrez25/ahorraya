package correo

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"time"
)

const (
	tiempoMaximoEnvio = 30 * time.Second
	extensionTLS      = "STARTTLS"
)

type EnviadorSMTP struct {
	config    ConfigSMTP
	remitente *mail.Address
}

func (e *EnviadorSMTP) Enviar(ctx context.Context, mensaje Mensaje) error {
	destinatario, err := mail.ParseAddress(mensaje.Para)
	if err != nil {
		return fmt.Errorf("destinatario inválido: %w", err)
	}

	contenido, err := construirMensaje(e.remitente, destinatario, mensaje)
	if err != nil {
		return err
	}

	cliente, err := e.conectar(ctx)
	if err != nil {
		return err
	}
	defer cliente.Close()

	if err := e.asegurarSesion(cliente); err != nil {
		return err
	}
	if err := e.transmitir(cliente, destinatario, contenido); err != nil {
		return err
	}
	return cliente.Quit()
}

func (e *EnviadorSMTP) conectar(ctx context.Context) (*smtp.Client, error) {
	var marcador net.Dialer
	conexion, err := marcador.DialContext(ctx, "tcp", net.JoinHostPort(e.config.Host, strconv.Itoa(e.config.Puerto)))
	if err != nil {
		return nil, fmt.Errorf("conectar al servidor SMTP: %w", err)
	}
	if err := conexion.SetDeadline(limiteEnvio(ctx)); err != nil {
		conexion.Close()
		return nil, fmt.Errorf("fijar tiempo límite SMTP: %w", err)
	}

	cliente, err := smtp.NewClient(conexion, e.config.Host)
	if err != nil {
		conexion.Close()
		return nil, fmt.Errorf("iniciar sesión SMTP: %w", err)
	}
	return cliente, nil
}

func (e *EnviadorSMTP) asegurarSesion(cliente *smtp.Client) error {
	if soportaTLS, _ := cliente.Extension(extensionTLS); soportaTLS {
		configTLS := &tls.Config{ServerName: e.config.Host, MinVersion: tls.VersionTLS12}
		if err := cliente.StartTLS(configTLS); err != nil {
			return fmt.Errorf("activar TLS: %w", err)
		}
	}

	if e.config.Usuario == "" {
		return nil
	}
	if err := cliente.Auth(smtp.PlainAuth("", e.config.Usuario, e.config.Contrasena, e.config.Host)); err != nil {
		return fmt.Errorf("autenticación SMTP: %w", err)
	}
	return nil
}

func (e *EnviadorSMTP) transmitir(cliente *smtp.Client, destinatario *mail.Address, contenido []byte) error {
	if err := cliente.Mail(e.remitente.Address); err != nil {
		return fmt.Errorf("remitente rechazado: %w", err)
	}
	if err := cliente.Rcpt(destinatario.Address); err != nil {
		return fmt.Errorf("destinatario rechazado: %w", err)
	}

	escritor, err := cliente.Data()
	if err != nil {
		return fmt.Errorf("iniciar envío: %w", err)
	}
	if _, err := escritor.Write(contenido); err != nil {
		return fmt.Errorf("escribir mensaje: %w", err)
	}
	if err := escritor.Close(); err != nil {
		return fmt.Errorf("finalizar mensaje: %w", err)
	}
	return nil
}

func limiteEnvio(ctx context.Context) time.Time {
	limite := time.Now().Add(tiempoMaximoEnvio)
	if fin, existe := ctx.Deadline(); existe && fin.Before(limite) {
		return fin
	}
	return limite
}

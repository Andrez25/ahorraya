package correo

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

const tiempoMaximoEnvio = 30 * time.Second

type Mensaje struct {
	Para   string
	Asunto string
	Texto  string
	HTML   string
}

type Enviador interface {
	Enviar(ctx context.Context, mensaje Mensaje) error
}

type ConfigSMTP struct {
	Host       string
	Puerto     int
	Usuario    string
	Contrasena string
	Remitente  string
}

func NuevoEnviador(config ConfigSMTP, registro *slog.Logger) (Enviador, error) {
	if config.Host == "" {
		registro.Warn("SMTP_HOST no está configurado: los correos solo se registrarán en el log")
		return &EnviadorRegistro{registro: registro}, nil
	}

	remitente, err := mail.ParseAddress(config.Remitente)
	if err != nil {
		return nil, fmt.Errorf("SMTP_REMITENTE no es un correo válido: %w", err)
	}

	return &EnviadorSMTP{config: config, remitente: remitente}, nil
}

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

	limite := time.Now().Add(tiempoMaximoEnvio)
	if fin, existe := ctx.Deadline(); existe && fin.Before(limite) {
		limite = fin
	}

	var marcador net.Dialer
	conexion, err := marcador.DialContext(ctx, "tcp", net.JoinHostPort(e.config.Host, strconv.Itoa(e.config.Puerto)))
	if err != nil {
		return fmt.Errorf("conectar al servidor SMTP: %w", err)
	}
	_ = conexion.SetDeadline(limite)

	cliente, err := smtp.NewClient(conexion, e.config.Host)
	if err != nil {
		conexion.Close()
		return fmt.Errorf("iniciar sesión SMTP: %w", err)
	}
	defer cliente.Close()

	if soportaTLS, _ := cliente.Extension("STARTTLS"); soportaTLS {
		if err := cliente.StartTLS(&tls.Config{ServerName: e.config.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("activar TLS: %w", err)
		}
	}

	if e.config.Usuario != "" {
		if err := cliente.Auth(smtp.PlainAuth("", e.config.Usuario, e.config.Contrasena, e.config.Host)); err != nil {
			return fmt.Errorf("autenticación SMTP: %w", err)
		}
	}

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

	return cliente.Quit()
}

type EnviadorRegistro struct {
	registro *slog.Logger
}

func (e *EnviadorRegistro) Enviar(_ context.Context, mensaje Mensaje) error {
	e.registro.Info("correo no enviado (SMTP sin configurar)", "para", mensaje.Para, "asunto", mensaje.Asunto)
	return nil
}

func construirMensaje(remitente, destinatario *mail.Address, mensaje Mensaje) ([]byte, error) {
	if strings.ContainsAny(mensaje.Asunto, "\r\n") {
		return nil, errors.New("el asunto no puede contener saltos de línea")
	}

	var cuerpo bytes.Buffer
	partes := multipart.NewWriter(&cuerpo)

	for _, parte := range []struct{ tipo, contenido string }{
		{"text/plain; charset=UTF-8", mensaje.Texto},
		{"text/html; charset=UTF-8", mensaje.HTML},
	} {
		if parte.contenido == "" {
			continue
		}

		cabecera := textproto.MIMEHeader{}
		cabecera.Set("Content-Type", parte.tipo)
		cabecera.Set("Content-Transfer-Encoding", "quoted-printable")

		escritor, err := partes.CreatePart(cabecera)
		if err != nil {
			return nil, err
		}
		codificador := quotedprintable.NewWriter(escritor)
		if _, err := codificador.Write([]byte(parte.contenido)); err != nil {
			return nil, err
		}
		if err := codificador.Close(); err != nil {
			return nil, err
		}
	}
	if err := partes.Close(); err != nil {
		return nil, err
	}

	identificador := make([]byte, 12)
	if _, err := rand.Read(identificador); err != nil {
		return nil, err
	}
	dominio := remitente.Address[strings.LastIndex(remitente.Address, "@")+1:]

	var salida bytes.Buffer
	for _, linea := range []string{
		"From: " + remitente.String(),
		"To: " + destinatario.String(),
		"Subject: " + mime.QEncoding.Encode("utf-8", mensaje.Asunto),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"Message-ID: <" + hex.EncodeToString(identificador) + "@" + dominio + ">",
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=" + partes.Boundary(),
	} {
		salida.WriteString(linea + "\r\n")
	}
	salida.WriteString("\r\n")
	salida.Write(cuerpo.Bytes())

	return salida.Bytes(), nil
}

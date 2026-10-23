package correo

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
)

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

type EnviadorRegistro struct {
	registro *slog.Logger
}

func (e *EnviadorRegistro) Enviar(_ context.Context, mensaje Mensaje) error {
	e.registro.Info("correo no enviado (SMTP sin configurar)", "para", mensaje.Para, "asunto", mensaje.Asunto)
	return nil
}

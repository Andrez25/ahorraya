package correo

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
	"time"
)

const (
	tipoTextoPlano       = "text/plain; charset=UTF-8"
	tipoHTML             = "text/html; charset=UTF-8"
	longitudIDMensaje    = 12
	finDeLinea           = "\r\n"
	codificacionCabecera = "utf-8"
)

var errAsuntoConSaltos = errors.New("el asunto no puede contener saltos de línea")

type parteMensaje struct {
	tipo      string
	contenido string
}

func construirMensaje(remitente, destinatario *mail.Address, mensaje Mensaje) ([]byte, error) {
	if strings.ContainsAny(mensaje.Asunto, finDeLinea) {
		return nil, errAsuntoConSaltos
	}

	cuerpo, separador, err := construirCuerpo(mensaje)
	if err != nil {
		return nil, err
	}
	idMensaje, err := generarIDMensaje(remitente)
	if err != nil {
		return nil, err
	}

	var salida bytes.Buffer
	for _, linea := range []string{
		"From: " + remitente.String(),
		"To: " + destinatario.String(),
		"Subject: " + mime.QEncoding.Encode(codificacionCabecera, mensaje.Asunto),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"Message-ID: " + idMensaje,
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=" + separador,
	} {
		salida.WriteString(linea + finDeLinea)
	}
	salida.WriteString(finDeLinea)
	salida.Write(cuerpo)

	return salida.Bytes(), nil
}

func construirCuerpo(mensaje Mensaje) ([]byte, string, error) {
	var cuerpo bytes.Buffer
	partes := multipart.NewWriter(&cuerpo)

	for _, parte := range []parteMensaje{{tipoTextoPlano, mensaje.Texto}, {tipoHTML, mensaje.HTML}} {
		if parte.contenido == "" {
			continue
		}
		if err := escribirParte(partes, parte); err != nil {
			return nil, "", err
		}
	}
	if err := partes.Close(); err != nil {
		return nil, "", err
	}
	return cuerpo.Bytes(), partes.Boundary(), nil
}

func escribirParte(partes *multipart.Writer, parte parteMensaje) error {
	cabecera := textproto.MIMEHeader{}
	cabecera.Set("Content-Type", parte.tipo)
	cabecera.Set("Content-Transfer-Encoding", "quoted-printable")

	escritor, err := partes.CreatePart(cabecera)
	if err != nil {
		return err
	}
	codificador := quotedprintable.NewWriter(escritor)
	if _, err := codificador.Write([]byte(parte.contenido)); err != nil {
		return err
	}
	return codificador.Close()
}

func generarIDMensaje(remitente *mail.Address) (string, error) {
	identificador := make([]byte, longitudIDMensaje)
	if _, err := rand.Read(identificador); err != nil {
		return "", err
	}
	dominio := remitente.Address[strings.LastIndex(remitente.Address, "@")+1:]
	return "<" + hex.EncodeToString(identificador) + "@" + dominio + ">", nil
}

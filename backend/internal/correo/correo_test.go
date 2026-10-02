package correo

import (
	"net/mail"
	"strings"
	"testing"
)

func TestFormatearPesos(t *testing.T) {
	casos := map[int64]string{0: "$0", 950: "$950", 15888: "$15.888", 1000000: "$1.000.000", -7762: "-$7.762"}
	for valor, esperado := range casos {
		if obtenido := FormatearPesos(valor); obtenido != esperado {
			t.Errorf("%d: se esperaba %s, se obtuvo %s", valor, esperado, obtenido)
		}
	}
}

func TestConstruirMensaje(t *testing.T) {
	remitente, _ := mail.ParseAddress("AhorraYa <no-responder@ahorraya.local>")
	destinatario, _ := mail.ParseAddress("andrez@correo.com")

	contenido, err := construirMensaje(remitente, destinatario, Mensaje{Asunto: "Contraseña olvidada", Texto: "hola", HTML: "<p>hola</p>"})
	if err != nil {
		t.Fatal(err)
	}

	texto := string(contenido)
	for _, esperado := range []string{"From: \"AhorraYa\" <no-responder@ahorraya.local>", "To: <andrez@correo.com>", "Subject: =?utf-8?q?", "multipart/alternative", "text/plain", "text/html"} {
		if !strings.Contains(texto, esperado) {
			t.Errorf("falta %q en el mensaje", esperado)
		}
	}

	if _, err := construirMensaje(remitente, destinatario, Mensaje{Asunto: "hola\r\nBcc: victima@correo.com"}); err == nil {
		t.Fatal("un asunto con salto de línea debe rechazarse (inyección de cabeceras)")
	}
}

func TestPlantillasEscapanHTML(t *testing.T) {
	mensaje, err := RecuperacionContrasena("<script>alert(1)</script>", "http://localhost:5173/restablecer?token=abc", 30)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(mensaje.HTML, "<script>") {
		t.Fatal("el nombre del usuario debe escaparse en el HTML")
	}
	if !strings.Contains(mensaje.HTML, "token=abc") {
		t.Fatal("el enlace debe aparecer en el correo")
	}

	alerta, err := AlertaPrecios("Andrez", []ProductoAlerta{{Nombre: "Arroz", Tienda: "Éxito", URL: "javascript:alert(1)", PrecioAnterior: 23650, PrecioActual: 15888}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(alerta.HTML, "javascript:alert") {
		t.Fatal("una URL peligrosa debe neutralizarse")
	}
	if !strings.Contains(alerta.HTML, "$7.762") || !strings.Contains(alerta.Texto, "$15.888") {
		t.Fatal("el correo debe mostrar el ahorro y el precio formateados")
	}
}

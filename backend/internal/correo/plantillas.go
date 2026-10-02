package correo

import (
	"bytes"
	"fmt"
	"html/template"
	"strconv"
	"strings"
)

const plantillaBase = `<!DOCTYPE html>
<html lang="es">
<body style="margin:0;padding:0;background:#f3f4f6;font-family:Arial,Helvetica,sans-serif;color:#1f2937">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0">
<tr><td align="center" style="padding:24px 12px">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border-radius:12px;overflow:hidden">
<tr><td style="background:#16a34a;color:#ffffff;padding:20px 28px;font-size:22px;font-weight:bold">AhorraYa</td></tr>
<tr><td style="padding:28px;font-size:15px;line-height:1.6">{{template "contenido" .}}</td></tr>
<tr><td style="padding:16px 28px;font-size:12px;color:#6b7280;border-top:1px solid #e5e7eb">Recibes este correo porque tienes una cuenta en AhorraYa.</td></tr>
</table>
</td></tr>
</table>
</body>
</html>`

const contenidoRecuperacion = `{{define "contenido"}}
<p>Hola {{.Nombre}},</p>
<p>Recibimos una solicitud para restablecer la contraseña de tu cuenta.</p>
<p style="text-align:center;margin:28px 0">
<a href="{{.Enlace}}" style="background:#16a34a;color:#ffffff;padding:12px 24px;border-radius:8px;text-decoration:none;font-weight:bold">Restablecer contraseña</a>
</p>
<p>El enlace vence en {{.Minutos}} minutos y solo se puede usar una vez.</p>
<p style="color:#6b7280;font-size:13px">Si no fuiste tú, ignora este correo: tu contraseña no cambiará.</p>
{{end}}`

const contenidoAlerta = `{{define "contenido"}}
<p>Hola {{.Nombre}},</p>
<p>¡Buenas noticias! Estos productos que sigues bajaron de precio:</p>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;margin:16px 0">
{{range .Productos}}
<tr><td style="padding:12px 0;border-bottom:1px solid #e5e7eb">
<a href="{{.URL}}" style="color:#1f2937;font-weight:bold;text-decoration:none">{{.Nombre}}</a><br>
<span style="color:#6b7280;font-size:13px">{{.Tienda}}</span><br>
<span style="text-decoration:line-through;color:#9ca3af">{{pesos .PrecioAnterior}}</span>
<span style="color:#16a34a;font-weight:bold;font-size:17px">{{pesos .PrecioActual}}</span>
<span style="color:#16a34a;font-size:13px">(ahorras {{pesos .Ahorro}})</span>
</td></tr>
{{end}}
</table>
<p style="color:#6b7280;font-size:13px">Los precios pueden cambiar en cualquier momento según cada tienda.</p>
{{end}}`

var (
	funciones          = template.FuncMap{"pesos": FormatearPesos}
	plantillaRecuperar = template.Must(template.Must(template.New("base").Funcs(funciones).Parse(plantillaBase)).Parse(contenidoRecuperacion))
	plantillaAlerta    = template.Must(template.Must(template.New("base").Funcs(funciones).Parse(plantillaBase)).Parse(contenidoAlerta))
)

type ProductoAlerta struct {
	Nombre         string
	Tienda         string
	URL            string
	PrecioAnterior int64
	PrecioActual   int64
	Ahorro         int64
}

func RecuperacionContrasena(nombre, enlace string, minutos int) (Mensaje, error) {
	html, err := ejecutar(plantillaRecuperar, map[string]any{"Nombre": nombre, "Enlace": template.URL(enlace), "Minutos": minutos})
	if err != nil {
		return Mensaje{}, err
	}

	texto := fmt.Sprintf("Hola %s,\n\nRecibimos una solicitud para restablecer la contraseña de tu cuenta en AhorraYa.\n\n"+
		"Abre este enlace para crear una nueva (vence en %d minutos y solo se puede usar una vez):\n%s\n\n"+
		"Si no fuiste tú, ignora este correo: tu contraseña no cambiará.\n", nombre, minutos, enlace)

	return Mensaje{Asunto: "Restablece tu contraseña de AhorraYa", Texto: texto, HTML: html}, nil
}

func AlertaPrecios(nombre string, productos []ProductoAlerta) (Mensaje, error) {
	for i := range productos {
		productos[i].Ahorro = productos[i].PrecioAnterior - productos[i].PrecioActual
	}

	html, err := ejecutar(plantillaAlerta, map[string]any{"Nombre": nombre, "Productos": productos})
	if err != nil {
		return Mensaje{}, err
	}

	var texto strings.Builder
	fmt.Fprintf(&texto, "Hola %s,\n\n¡Buenas noticias! Estos productos que sigues bajaron de precio:\n\n", nombre)
	for _, producto := range productos {
		fmt.Fprintf(&texto, "- %s (%s): antes %s, ahora %s\n  %s\n",
			producto.Nombre, producto.Tienda, FormatearPesos(producto.PrecioAnterior), FormatearPesos(producto.PrecioActual), producto.URL)
	}

	asunto := "Bajó de precio un producto que sigues"
	if len(productos) > 1 {
		asunto = fmt.Sprintf("Bajaron de precio %d productos que sigues", len(productos))
	}

	return Mensaje{Asunto: asunto, Texto: texto.String(), HTML: html}, nil
}

func FormatearPesos(valor int64) string {
	signo := ""
	if valor < 0 {
		signo, valor = "-", -valor
	}

	digitos := strconv.FormatInt(valor, 10)
	var resultado strings.Builder
	for i, digito := range digitos {
		if i > 0 && (len(digitos)-i)%3 == 0 {
			resultado.WriteByte('.')
		}
		resultado.WriteRune(digito)
	}
	return signo + "$" + resultado.String()
}

func ejecutar(plantilla *template.Template, datos any) (string, error) {
	var salida bytes.Buffer
	if err := plantilla.Execute(&salida, datos); err != nil {
		return "", fmt.Errorf("generar correo: %w", err)
	}
	return salida.String(), nil
}

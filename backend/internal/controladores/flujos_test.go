package controladores_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/pruebasbd"
	"github.com/Andrez25/ahorraya/internal/repositorios"
)

func catalogo(t *testing.T) (arrozJumbo, leche int64) {
	t.Helper()
	arrozJumbo = base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "J1", EAN: "7701", Nombre: "Arroz Diana 1 kg", Precio: 4500}, 0, 2)
	base.CrearProducto(t, pruebasbd.Producto{Tienda: "d1", Sku: "D1", EAN: "7701", Nombre: "Arroz Diana 1 kg", Precio: 3900})
	leche = base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "J2", EAN: "7702", Nombre: "Leche Alquería 1 L", Precio: 4200})
	return
}

func TestAPISaludYCatalogo(t *testing.T) {
	a := nuevaAPI(t)
	arroz, _ := catalogo(t)
	textoArroz := id(float64(arroz))

	salud := a.esperar(a.pedir(http.MethodGet, "/salud", nil, ""), http.StatusOK, "salud")
	if salud.cuerpo["base_datos"] != "ok" {
		t.Fatalf("salud: %v", salud.cuerpo)
	}

	if tiendas := a.esperar(a.pedir(http.MethodGet, "/tiendas", nil, ""), http.StatusOK, "tiendas"); len(tiendas.lista()) == 0 {
		t.Fatal("debe listar las tiendas activas")
	}

	busqueda := a.esperar(a.pedir(http.MethodGet, "/productos?q=arroz&orden=precio_asc&pagina=1&tamano=10", nil, ""), http.StatusOK, "buscar")
	if len(busqueda.lista()) != 2 {
		t.Fatalf("buscar arroz debe dar 2 productos: %v", busqueda.cuerpo)
	}
	a.esperar(a.pedir(http.MethodGet, "/productos?q=a", nil, ""), http.StatusBadRequest, "término muy corto")

	comparacion := a.esperar(a.pedir(http.MethodGet, "/comparar?q=arroz&minimo_tiendas=2", nil, ""), http.StatusOK, "comparar")
	if len(comparacion.lista()) != 1 {
		t.Fatalf("debe haber un grupo comparado: %v", comparacion.cuerpo)
	}
	a.esperar(a.pedir(http.MethodGet, "/comparar?q=", nil, ""), http.StatusBadRequest, "comparar sin término")

	historial := a.esperar(a.pedir(http.MethodGet, "/productos/"+textoArroz+"/historial?dias=30", nil, ""), http.StatusOK, "historial")
	if len(historial.lista()) != 2 {
		t.Fatalf("el historial debe tener 2 precios: %v", historial.cuerpo)
	}
	a.esperar(a.pedir(http.MethodGet, "/productos/abc/historial", nil, ""), http.StatusBadRequest, "historial con id no numérico")
	a.esperar(a.pedir(http.MethodGet, "/productos/999999/historial", nil, ""), http.StatusNotFound, "historial de un producto inexistente")
	a.esperar(a.pedir(http.MethodGet, "/no-existe", nil, ""), http.StatusNotFound, "ruta inexistente")
}

func TestAPIAutenticacionYCuenta(t *testing.T) {
	a := nuevaAPI(t)
	acceso, renovacion := a.registrar("ana@correo.com")

	a.esperar(a.pedir(http.MethodPost, "/auth/registro", map[string]any{
		"nombre": "Ana", "correo": "ana@correo.com", "contrasena": "ClavePrueba123", "acepta_politica": true, "version_politica": "2026-10",
	}, ""), http.StatusConflict, "registro duplicado")
	a.esperar(a.pedir(http.MethodPost, "/auth/registro", map[string]any{
		"nombre": "Ana", "correo": "otra@correo.com", "contrasena": "ClavePrueba123", "acepta_politica": false,
	}, ""), http.StatusBadRequest, "registro sin aceptar la política")
	a.esperar(a.pedir(http.MethodPost, "/auth/registro", `{"nombre":`, ""), http.StatusBadRequest, "JSON inválido")
	a.esperar(a.pedir(http.MethodPost, "/auth/registro", `{"nombre":"`+strings.Repeat("a", 2<<20)+`"}`, ""), http.StatusRequestEntityTooLarge, "cuerpo de 2 MiB")

	a.esperar(a.pedir(http.MethodPost, "/auth/iniciar-sesion", map[string]any{"correo": "ana@correo.com", "contrasena": "Incorrecta1"}, ""), http.StatusUnauthorized, "contraseña incorrecta")
	a.esperar(a.pedir(http.MethodPost, "/auth/iniciar-sesion", map[string]any{"correo": "ana@correo.com", "contrasena": "ClavePrueba123"}, ""), http.StatusOK, "iniciar sesión")

	renovada := a.esperar(a.pedir(http.MethodPost, "/auth/renovar", map[string]any{"token_renovacion": renovacion}, ""), http.StatusOK, "renovar")
	a.esperar(a.pedir(http.MethodPost, "/auth/renovar", map[string]any{"token_renovacion": renovacion}, ""), http.StatusUnauthorized, "reusar el token de renovación")
	nuevaRenovacion := renovada.datos()["token_renovacion"].(string)

	a.esperar(a.pedir(http.MethodGet, "", nil, ""), http.StatusNotFound, "ruta base sin recurso")
	a.esperar(a.pedir(http.MethodGet, "/usuarios/yo", nil, ""), http.StatusUnauthorized, "perfil sin token")
	a.esperar(a.pedir(http.MethodGet, "/usuarios/yo", nil, "token-manipulado"), http.StatusUnauthorized, "perfil con token manipulado")
	perfil := a.esperar(a.pedir(http.MethodGet, "/usuarios/yo", nil, acceso), http.StatusOK, "perfil")
	if perfil.datos()["correo"] != "ana@correo.com" {
		t.Fatalf("perfil: %v", perfil.cuerpo)
	}
	if r := a.esperar(a.pedir(http.MethodPatch, "/usuarios/yo", map[string]any{"nombre": "Ana María"}, acceso), http.StatusOK, "actualizar perfil"); r.datos()["nombre"] != "Ana María" {
		t.Fatalf("actualizar perfil: %v", r.cuerpo)
	}
	a.esperar(a.pedir(http.MethodPatch, "/usuarios/yo", map[string]any{"nombre": "A"}, acceso), http.StatusBadRequest, "nombre muy corto")

	a.esperar(a.pedir(http.MethodPut, "/usuarios/yo/contrasena", map[string]any{"contrasena_actual": "Mala1234", "contrasena_nueva": "NuevaClave456"}, acceso), http.StatusBadRequest, "contraseña actual incorrecta")
	cambio := a.esperar(a.pedir(http.MethodPut, "/usuarios/yo/contrasena", map[string]any{"contrasena_actual": "ClavePrueba123", "contrasena_nueva": "NuevaClave456"}, acceso), http.StatusOK, "cambiar contraseña")
	a.esperar(a.pedir(http.MethodPost, "/auth/renovar", map[string]any{"token_renovacion": nuevaRenovacion}, ""), http.StatusUnauthorized, "las sesiones anteriores se cierran al cambiar la contraseña")

	a.esperar(a.pedir(http.MethodPost, "/auth/cerrar-sesion", map[string]any{"token_renovacion": cambio.datos()["token_renovacion"]}, ""), http.StatusNoContent, "cerrar sesión")
	a.esperar(a.pedir(http.MethodPost, "/auth/cerrar-sesion", `{`, ""), http.StatusBadRequest, "cerrar sesión con JSON inválido")
}

func TestAPIRecuperacionDeContrasena(t *testing.T) {
	a := nuevaAPI(t)
	a.registrar("olvido@correo.com")

	a.esperar(a.pedir(http.MethodPost, "/auth/recuperar-contrasena", map[string]any{"correo": "noexiste@correo.com"}, ""), http.StatusAccepted, "correo no registrado")
	a.esperar(a.pedir(http.MethodPost, "/auth/recuperar-contrasena", map[string]any{"correo": "olvido@correo.com"}, ""), http.StatusAccepted, "solicitar enlace")
	token := a.tokenDeRecuperacion()

	a.esperar(a.pedir(http.MethodPost, "/auth/restablecer-contrasena", map[string]any{"token": "falso", "contrasena_nueva": "OtraClave789"}, ""), http.StatusBadRequest, "enlace falso")
	a.esperar(a.pedir(http.MethodPost, "/auth/restablecer-contrasena", map[string]any{"token": token, "contrasena_nueva": "OtraClave789"}, ""), http.StatusOK, "restablecer")
	a.esperar(a.pedir(http.MethodPost, "/auth/restablecer-contrasena", map[string]any{"token": token, "contrasena_nueva": "OtraClave789"}, ""), http.StatusBadRequest, "reusar el enlace")
	a.esperar(a.pedir(http.MethodPost, "/auth/iniciar-sesion", map[string]any{"correo": "olvido@correo.com", "contrasena": "OtraClave789"}, ""), http.StatusOK, "ingresar con la nueva contraseña")
	a.esperar(a.pedir(http.MethodPost, "/auth/recuperar-contrasena", `{`, ""), http.StatusBadRequest, "solicitar con JSON inválido")
	a.esperar(a.pedir(http.MethodPost, "/auth/restablecer-contrasena", `{`, ""), http.StatusBadRequest, "restablecer con JSON inválido")
}

func TestAPIFavoritosListasYAlertas(t *testing.T) {
	a := nuevaAPI(t)
	arroz, leche := catalogo(t)
	acceso, _ := a.registrar("mercado@correo.com")
	otro, _ := a.registrar("otro@correo.com")
	textoArroz, textoLeche := id(float64(arroz)), id(float64(leche))

	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/favoritos", map[string]any{"producto_id": arroz}, acceso), http.StatusCreated, "agregar favorito")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/favoritos", map[string]any{"producto_id": arroz}, acceso), http.StatusOK, "agregar favorito repetido")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/favoritos", map[string]any{"producto_id": 999999}, acceso), http.StatusNotFound, "favorito inexistente")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/favoritos", `{`, acceso), http.StatusBadRequest, "favorito con JSON inválido")
	favoritos := a.esperar(a.pedir(http.MethodGet, "/usuarios/yo/favoritos", nil, acceso), http.StatusOK, "listar favoritos")
	if len(favoritos.lista()) != 1 {
		t.Fatalf("debe haber un favorito: %v", favoritos.cuerpo)
	}
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo/favoritos/abc", nil, acceso), http.StatusBadRequest, "quitar favorito con id inválido")
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo/favoritos/"+textoArroz, nil, acceso), http.StatusNoContent, "quitar favorito")

	lista := a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/listas", map[string]any{"nombre": "Mercado del mes"}, acceso), http.StatusCreated, "crear lista")
	ruta := "/usuarios/yo/listas/" + id(lista.datos()["id"])
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/listas", map[string]any{"nombre": ""}, acceso), http.StatusBadRequest, "lista sin nombre")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/listas", `{`, acceso), http.StatusBadRequest, "lista con JSON inválido")
	if listas := a.esperar(a.pedir(http.MethodGet, "/usuarios/yo/listas", nil, acceso), http.StatusOK, "listar listas"); len(listas.lista()) != 1 {
		t.Fatalf("debe haber una lista: %v", listas.cuerpo)
	}

	a.esperar(a.pedir(http.MethodPost, ruta+"/items", map[string]any{"producto_id": arroz}, acceso), http.StatusCreated, "agregar arroz")
	a.esperar(a.pedir(http.MethodPost, ruta+"/items", map[string]any{"producto_id": arroz, "cantidad": 2}, acceso), http.StatusOK, "actualizar cantidad del arroz")
	a.esperar(a.pedir(http.MethodPatch, ruta+"/items/"+textoLeche, map[string]any{"cantidad": 1}, acceso), http.StatusCreated, "agregar leche")
	a.esperar(a.pedir(http.MethodPatch, ruta+"/items/"+textoLeche, map[string]any{"cantidad": 3}, acceso), http.StatusOK, "actualizar leche")
	a.esperar(a.pedir(http.MethodPatch, ruta+"/items/"+textoLeche, map[string]any{"cantidad": 0}, acceso), http.StatusBadRequest, "cantidad 0")
	a.esperar(a.pedir(http.MethodPatch, ruta+"/items/abc", map[string]any{"cantidad": 1}, acceso), http.StatusBadRequest, "ítem con id inválido")
	a.esperar(a.pedir(http.MethodPatch, ruta+"/items/"+textoLeche, `{`, acceso), http.StatusBadRequest, "ítem con JSON inválido")
	a.esperar(a.pedir(http.MethodPost, ruta+"/items", `{`, acceso), http.StatusBadRequest, "agregar ítem con JSON inválido")

	detalle := a.esperar(a.pedir(http.MethodGet, ruta, nil, acceso), http.StatusOK, "detalle de la lista")
	if items, _ := detalle.datos()["items"].([]any); len(items) != 2 {
		t.Fatalf("la lista debe tener 2 productos: %v", detalle.cuerpo)
	}
	comparacion := a.esperar(a.pedir(http.MethodGet, ruta+"/comparar", nil, acceso), http.StatusOK, "comparar lista")
	if comparacion.datos()["mejor_tienda"] == nil {
		t.Fatalf("la comparación debe tener mejor tienda: %v", comparacion.cuerpo)
	}
	a.esperar(a.pedir(http.MethodGet, ruta, nil, otro), http.StatusNotFound, "ver la lista de otro usuario")
	a.esperar(a.pedir(http.MethodGet, "/usuarios/yo/listas/abc", nil, acceso), http.StatusBadRequest, "lista con id inválido")
	a.esperar(a.pedir(http.MethodGet, "/usuarios/yo/listas/abc/comparar", nil, acceso), http.StatusBadRequest, "comparar con id inválido")

	if r := a.esperar(a.pedir(http.MethodPatch, ruta, map[string]any{"nombre": "Mercado semanal"}, acceso), http.StatusOK, "renombrar"); r.datos()["nombre"] != "Mercado semanal" {
		t.Fatalf("renombrar: %v", r.cuerpo)
	}
	a.esperar(a.pedir(http.MethodPatch, "/usuarios/yo/listas/abc", map[string]any{"nombre": "x"}, acceso), http.StatusBadRequest, "renombrar con id inválido")
	a.esperar(a.pedir(http.MethodPatch, ruta, `{`, acceso), http.StatusBadRequest, "renombrar con JSON inválido")
	a.esperar(a.pedir(http.MethodDelete, ruta+"/items/"+textoLeche, nil, acceso), http.StatusNoContent, "quitar leche")
	a.esperar(a.pedir(http.MethodDelete, ruta+"/items/abc", nil, acceso), http.StatusBadRequest, "quitar ítem con id inválido")
	a.esperar(a.pedir(http.MethodDelete, ruta, nil, otro), http.StatusNotFound, "eliminar la lista de otro usuario")
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo/listas/0", nil, acceso), http.StatusBadRequest, "eliminar con id inválido")
	a.esperar(a.pedir(http.MethodDelete, ruta, nil, acceso), http.StatusNoContent, "eliminar lista")

	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/alertas", map[string]any{"producto_id": arroz}, acceso), http.StatusCreated, "crear alerta")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/alertas", map[string]any{"producto_id": arroz, "precio_objetivo": 4000}, acceso), http.StatusOK, "actualizar alerta")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/alertas", map[string]any{"producto_id": arroz, "precio_objetivo": 9000}, acceso), http.StatusBadRequest, "objetivo mayor al precio actual")
	a.esperar(a.pedir(http.MethodPost, "/usuarios/yo/alertas", `{`, acceso), http.StatusBadRequest, "alerta con JSON inválido")
	if alertas := a.esperar(a.pedir(http.MethodGet, "/usuarios/yo/alertas", nil, acceso), http.StatusOK, "listar alertas"); len(alertas.lista()) != 1 {
		t.Fatalf("debe haber una alerta: %v", alertas.cuerpo)
	}
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo/alertas/abc", nil, acceso), http.StatusBadRequest, "quitar alerta con id inválido")
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo/alertas/"+textoArroz, nil, acceso), http.StatusNoContent, "quitar alerta")
}

func TestAPIAdministracion(t *testing.T) {
	a := nuevaAPI(t)
	catalogo(t)
	acceso, _ := a.registrar("admin@correo.com")
	clienteAcceso, _ := a.registrar("cliente@correo.com")

	a.esperar(a.pedir(http.MethodGet, "/admin/estadisticas", nil, acceso), http.StatusForbidden, "panel como usuario normal")
	repositorio := repositorios.NuevoRepositorioAdmin(base.Pool)
	administrador, err := repositorio.CambiarRolPorCorreo(context.Background(), "admin@correo.com", modelos.RolAdministrador)
	if err != nil {
		t.Fatal(err)
	}
	cliente, _ := repositorios.NuevoRepositorioUsuarios(base.Pool).BuscarPorCorreo(context.Background(), "cliente@correo.com")

	estadisticas := a.esperar(a.pedir(http.MethodGet, "/admin/estadisticas", nil, acceso), http.StatusOK, "estadísticas")
	if estadisticas.datos()["usuarios"] != float64(2) {
		t.Fatalf("estadísticas: %v", estadisticas.cuerpo)
	}
	a.esperar(a.pedir(http.MethodGet, "/admin/tiendas", nil, acceso), http.StatusOK, "tiendas")
	a.esperar(a.pedir(http.MethodPatch, "/admin/tiendas/jumbo", map[string]any{"pausa_ms": 2000}, acceso), http.StatusOK, "actualizar tienda")
	a.esperar(a.pedir(http.MethodPatch, "/admin/tiendas/no-existe", map[string]any{"activa": true}, acceso), http.StatusNotFound, "tienda inexistente")
	a.esperar(a.pedir(http.MethodPatch, "/admin/tiendas/jumbo", `{`, acceso), http.StatusBadRequest, "tienda con JSON inválido")
	a.esperar(a.pedir(http.MethodGet, "/admin/ejecuciones?tienda=jumbo", nil, acceso), http.StatusOK, "ejecuciones")

	termino := a.esperar(a.pedir(http.MethodPost, "/admin/terminos", map[string]any{"termino": "Arroz"}, acceso), http.StatusCreated, "crear término")
	rutaTermino := "/admin/terminos/" + id(termino.datos()["id"])
	a.esperar(a.pedir(http.MethodPost, "/admin/terminos", map[string]any{"termino": "arroz"}, acceso), http.StatusConflict, "término repetido")
	a.esperar(a.pedir(http.MethodPost, "/admin/terminos", `{`, acceso), http.StatusBadRequest, "término con JSON inválido")
	a.esperar(a.pedir(http.MethodGet, "/admin/terminos", nil, acceso), http.StatusOK, "listar términos")
	a.esperar(a.pedir(http.MethodPatch, rutaTermino, map[string]any{"activo": false}, acceso), http.StatusOK, "desactivar término")
	a.esperar(a.pedir(http.MethodPatch, rutaTermino, map[string]any{}, acceso), http.StatusBadRequest, "cambiar término sin el campo activo")
	a.esperar(a.pedir(http.MethodPatch, rutaTermino, `{`, acceso), http.StatusBadRequest, "cambiar término con JSON inválido")
	a.esperar(a.pedir(http.MethodPatch, "/admin/terminos/abc", map[string]any{"activo": true}, acceso), http.StatusBadRequest, "término con id inválido")
	a.esperar(a.pedir(http.MethodDelete, rutaTermino, nil, acceso), http.StatusNoContent, "eliminar término")
	a.esperar(a.pedir(http.MethodDelete, rutaTermino, nil, acceso), http.StatusNotFound, "eliminar término inexistente")
	a.esperar(a.pedir(http.MethodDelete, "/admin/terminos/0", nil, acceso), http.StatusBadRequest, "eliminar término con id inválido")

	a.esperar(a.pedir(http.MethodPost, "/admin/scraping", nil, acceso), http.StatusAccepted, "solicitar actualización de precios")
	a.esperar(a.pedir(http.MethodPost, "/admin/scraping", nil, acceso), http.StatusConflict, "solicitud ya pendiente")
	a.esperar(a.pedir(http.MethodGet, "/admin/scraping", nil, acceso), http.StatusOK, "listar solicitudes")

	if usuarios := a.esperar(a.pedir(http.MethodGet, "/admin/usuarios?q=cliente", nil, acceso), http.StatusOK, "buscar usuarios"); len(usuarios.lista()) != 1 {
		t.Fatalf("debe encontrar al cliente: %v", usuarios.cuerpo)
	}
	rutaCliente := "/admin/usuarios/" + id(float64(cliente.ID))
	a.esperar(a.pedir(http.MethodPatch, rutaCliente+"/rol", map[string]any{"rol": "superusuario"}, acceso), http.StatusBadRequest, "rol inválido")
	a.esperar(a.pedir(http.MethodPatch, "/admin/usuarios/"+id(float64(administrador.ID))+"/rol", map[string]any{"rol": "usuario"}, acceso), http.StatusConflict, "quitarse su propio rol")
	a.esperar(a.pedir(http.MethodPatch, "/admin/usuarios/999999/rol", map[string]any{"rol": "usuario"}, acceso), http.StatusNotFound, "rol de usuario inexistente")
	a.esperar(a.pedir(http.MethodPatch, "/admin/usuarios/abc/rol", map[string]any{"rol": "usuario"}, acceso), http.StatusBadRequest, "rol con id inválido")
	a.esperar(a.pedir(http.MethodPatch, rutaCliente+"/rol", `{`, acceso), http.StatusBadRequest, "rol con JSON inválido")
	a.esperar(a.pedir(http.MethodPatch, rutaCliente+"/rol", map[string]any{"rol": "administrador"}, acceso), http.StatusOK, "promover al cliente")
	a.esperar(a.pedir(http.MethodGet, "/admin/estadisticas", nil, clienteAcceso), http.StatusOK, "el rol nuevo aplica sin volver a ingresar")
	a.esperar(a.pedir(http.MethodPost, rutaCliente+"/desbloquear", nil, acceso), http.StatusOK, "desbloquear")
	a.esperar(a.pedir(http.MethodPost, "/admin/usuarios/abc/desbloquear", nil, acceso), http.StatusBadRequest, "desbloquear con id inválido")
	a.esperar(a.pedir(http.MethodPost, "/admin/usuarios/999999/desbloquear", nil, acceso), http.StatusNotFound, "desbloquear usuario inexistente")
}

func TestAPIEliminarCuenta(t *testing.T) {
	a := nuevaAPI(t)
	arroz, _ := catalogo(t)
	acceso, _ := a.registrar("borrar@correo.com")
	a.pedir(http.MethodPost, "/usuarios/yo/favoritos", map[string]any{"producto_id": arroz}, acceso)

	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo", map[string]any{"contrasena": "Incorrecta1"}, acceso), http.StatusBadRequest, "contraseña incorrecta")
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo", `{`, acceso), http.StatusBadRequest, "JSON inválido")
	a.esperar(a.pedir(http.MethodDelete, "/usuarios/yo", map[string]any{"contrasena": "ClavePrueba123"}, acceso), http.StatusNoContent, "eliminar cuenta")
	a.esperar(a.pedir(http.MethodGet, "/usuarios/yo/favoritos", nil, acceso), http.StatusUnauthorized, "token de una cuenta eliminada")
}

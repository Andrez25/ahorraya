package controladores_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/internal/controladores"
	"github.com/Andrez25/ahorraya/internal/correo"
	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/pruebasbd"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/Andrez25/ahorraya/internal/rutas"
	"github.com/Andrez25/ahorraya/internal/seguridad"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

var base *pruebasbd.BaseDePrueba

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(pruebasbd.Ejecutar(m, "controladores", &base))
}

type enviadorCapturador struct {
	mensajes chan correo.Mensaje
}

func (e *enviadorCapturador) Enviar(_ context.Context, mensaje correo.Mensaje) error {
	e.mensajes <- mensaje
	return nil
}

type api struct {
	t         *testing.T
	enrutador *gin.Engine
	correos   *enviadorCapturador
}

type respuesta struct {
	codigo int
	cuerpo map[string]any
}

func (r respuesta) datos() map[string]any {
	datos, _ := r.cuerpo["datos"].(map[string]any)
	return datos
}

func (r respuesta) lista() []any {
	lista, _ := r.cuerpo["datos"].([]any)
	return lista
}

func nuevaAPI(t *testing.T) *api {
	t.Helper()
	pool := pruebasbd.Requerir(t, base)
	base.Vaciar(t)

	registro := slog.New(slog.NewTextHandler(io.Discard, nil))
	tokens, err := seguridad.NuevoGestorTokens("secreto-de-pruebas-con-mas-de-32-caracteres", 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	correos := &enviadorCapturador{mensajes: make(chan correo.Mensaje, 10)}
	usuarios := repositorios.NuevoRepositorioUsuarios(pool)
	admin := repositorios.NuevoRepositorioAdmin(pool)
	autenticacion, err := servicios.NuevoServicioAutenticacion(usuarios, tokens, registro)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancelar := context.WithCancel(context.Background())
	t.Cleanup(cancelar)

	enrutador, err := rutas.Configurar(rutas.Dependencias{
		Registro:      registro,
		OrigenesCORS:  []string{"http://localhost:5173"},
		Limitador:     middleware.NuevoLimitadorPeticiones(ctx, pool, registro, "general", 6000, 1000),
		LimitadorAuth: middleware.NuevoLimitadorPeticiones(ctx, pool, registro, "auth", 6000, 1000),
		Tokens:        tokens,
		Salud:         controladores.NuevoControladorSalud(pool),
		Catalogo:      controladores.NuevoControladorCatalogo(servicios.NuevoServicioCatalogo(repositorios.NuevoRepositorioCatalogo(pool)), registro),
		Autenticacion: controladores.NuevoControladorAutenticacion(autenticacion, registro),
		Favoritos: controladores.NuevoControladorFavoritos(
			servicios.NuevoServicioFavoritos(repositorios.NuevoRepositorioFavoritos(pool)), registro),
		Listas: controladores.NuevoControladorListas(
			servicios.NuevoServicioListas(repositorios.NuevoRepositorioListas(pool)), registro),
		Recuperacion: controladores.NuevoControladorRecuperacion(
			servicios.NuevoServicioRecuperacion(usuarios, correos, "http://localhost:5173", registro), registro),
		Alertas: controladores.NuevoControladorAlertas(
			servicios.NuevoServicioAlertas(repositorios.NuevoRepositorioAlertas(pool), correos, registro), registro),
		Admin: controladores.NuevoControladorAdmin(servicios.NuevoServicioAdmin(admin), registro),
		Roles: admin,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &api{t: t, enrutador: enrutador, correos: correos}
}

func (a *api) pedir(metodo, ruta string, cuerpo any, token string) respuesta {
	a.t.Helper()
	var lector io.Reader
	switch valor := cuerpo.(type) {
	case nil:
	case string:
		lector = bytes.NewBufferString(valor)
	default:
		datos, _ := json.Marshal(valor)
		lector = bytes.NewReader(datos)
	}

	peticion := httptest.NewRequest(metodo, "/api/v1"+ruta, lector)
	peticion.Header.Set("Content-Type", "application/json")
	if token != "" {
		peticion.Header.Set("Authorization", "Bearer "+token)
	}
	grabadora := httptest.NewRecorder()
	a.enrutador.ServeHTTP(grabadora, peticion)

	resultado := respuesta{codigo: grabadora.Code, cuerpo: map[string]any{}}
	_ = json.Unmarshal(grabadora.Body.Bytes(), &resultado.cuerpo)
	return resultado
}

func (a *api) esperar(r respuesta, codigo int, contexto string) respuesta {
	a.t.Helper()
	if r.codigo != codigo {
		a.t.Fatalf("%s: estado %d, se esperaba %d (%v)", contexto, r.codigo, codigo, r.cuerpo)
	}
	return r
}

func (a *api) registrar(correoUsuario string) (acceso, renovacion string) {
	a.t.Helper()
	r := a.esperar(a.pedir(http.MethodPost, "/auth/registro", map[string]any{
		"nombre": "Usuario Prueba", "correo": correoUsuario, "contrasena": "ClavePrueba123",
		"acepta_politica": true, "version_politica": "2026-10",
	}, ""), http.StatusCreated, "registro")
	return r.datos()["token_acceso"].(string), r.datos()["token_renovacion"].(string)
}

func (a *api) tokenDeRecuperacion() string {
	a.t.Helper()
	select {
	case mensaje := <-a.correos.mensajes:
		coincidencia := regexp.MustCompile(`token=([A-Za-z0-9_%-]+)`).FindStringSubmatch(mensaje.Texto)
		if coincidencia == nil {
			a.t.Fatalf("el correo no trae el enlace: %s", mensaje.Texto)
		}
		return coincidencia[1]
	case <-time.After(5 * time.Second):
		a.t.Fatal("no se envió el correo de recuperación")
		return ""
	}
}

func id(valor any) string {
	numero, _ := valor.(float64)
	return strconv.FormatInt(int64(numero), 10)
}

package middleware

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/pruebasbd"
	"github.com/gin-gonic/gin"
)

var base *pruebasbd.BaseDePrueba

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(pruebasbd.Ejecutar(m, "middleware", &base))
}

func servir(enrutador *gin.Engine, peticion *http.Request) *httptest.ResponseRecorder {
	respuesta := httptest.NewRecorder()
	enrutador.ServeHTTP(respuesta, peticion)
	return respuesta
}

func registroSilencioso() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type validadorFalso struct{}

func (validadorFalso) ValidarAcceso(token string) (int64, string, error) {
	if token == "valido" {
		return 7, modelos.RolUsuario, nil
	}
	return 0, "", errors.New("token inválido")
}

func TestRequiereAutenticacion(t *testing.T) {
	enrutador := gin.New()
	enrutador.GET("/", RequiereAutenticacion(validadorFalso{}), func(c *gin.Context) {
		c.String(http.StatusOK, "%d %s", UsuarioID(c), c.GetString(ClaveRol))
	})

	casos := []struct {
		nombre, cabecera string
		esperado         int
	}{
		{"sin cabecera", "", http.StatusUnauthorized},
		{"esquema distinto", "Basic abc", http.StatusUnauthorized},
		{"bearer vacío", "Bearer   ", http.StatusUnauthorized},
		{"token inválido", "Bearer manipulado", http.StatusUnauthorized},
		{"token válido", "Bearer valido", http.StatusOK},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodGet, "/", nil)
			if c.cabecera != "" {
				peticion.Header.Set("Authorization", c.cabecera)
			}
			respuesta := servir(enrutador, peticion)
			if respuesta.Code != c.esperado {
				t.Fatalf("estado %d, se esperaba %d", respuesta.Code, c.esperado)
			}
			if c.esperado == http.StatusUnauthorized && respuesta.Header().Get("WWW-Authenticate") == "" {
				t.Fatal("un 401 debe indicar WWW-Authenticate")
			}
			if c.esperado == http.StatusOK && respuesta.Body.String() != "7 usuario" {
				t.Fatalf("debe guardar el usuario y el rol del token: %q", respuesta.Body.String())
			}
		})
	}
}

func TestRequiereRolYAdministrador(t *testing.T) {
	conRol := func(rol string) gin.HandlerFunc {
		return func(c *gin.Context) { c.Set(ClaveRol, rol); c.Set(ClaveUsuarioID, int64(1)) }
	}
	ok := func(c *gin.Context) { c.Status(http.StatusNoContent) }

	enrutador := gin.New()
	enrutador.GET("/rol-usuario", conRol(modelos.RolUsuario), RequiereRol(modelos.RolAdministrador), ok)
	enrutador.GET("/rol-admin", conRol(modelos.RolAdministrador), RequiereRol(modelos.RolAdministrador), ok)
	enrutador.GET("/admin-vigente", RequiereAdministrador(verificadorFalso{rol: modelos.RolAdministrador}), ok)
	enrutador.GET("/admin-revocado", RequiereAdministrador(verificadorFalso{rol: modelos.RolUsuario}), ok)
	enrutador.GET("/admin-eliminado", RequiereAdministrador(verificadorFalso{err: modelos.ErrRegistroNoEncontrado}), ok)
	enrutador.GET("/admin-base-caida", RequiereAdministrador(verificadorFalso{err: errors.New("base caída")}), ok)

	esperados := map[string]int{
		"/rol-usuario":      http.StatusForbidden,
		"/rol-admin":        http.StatusNoContent,
		"/admin-vigente":    http.StatusNoContent,
		"/admin-revocado":   http.StatusForbidden,
		"/admin-eliminado":  http.StatusForbidden,
		"/admin-base-caida": http.StatusInternalServerError,
	}
	for ruta, esperado := range esperados {
		if codigo := servir(enrutador, httptest.NewRequest(http.MethodGet, ruta, nil)).Code; codigo != esperado {
			t.Errorf("%s: estado %d, se esperaba %d", ruta, codigo, esperado)
		}
	}
}

func TestCORS(t *testing.T) {
	enrutador := gin.New()
	enrutador.Use(CORS([]string{"http://localhost:5173"}))
	enrutador.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })

	permitida := httptest.NewRequest(http.MethodGet, "/", nil)
	permitida.Header.Set("Origin", "http://localhost:5173")
	respuesta := servir(enrutador, permitida)
	if respuesta.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatal("un origen permitido debe recibir las cabeceras CORS")
	}

	ajena := httptest.NewRequest(http.MethodGet, "/", nil)
	ajena.Header.Set("Origin", "https://sitio-malicioso.com")
	if servir(enrutador, ajena).Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("un origen no permitido no debe recibir Access-Control-Allow-Origin")
	}

	previa := httptest.NewRequest(http.MethodOptions, "/", nil)
	previa.Header.Set("Origin", "http://localhost:5173")
	if codigo := servir(enrutador, previa).Code; codigo != http.StatusNoContent {
		t.Fatalf("la petición previa OPTIONS debe responder 204, dio %d", codigo)
	}
}

func TestCabecerasSeguridad(t *testing.T) {
	for _, produccion := range []bool{false, true} {
		enrutador := gin.New()
		enrutador.Use(CabecerasSeguridad(produccion))
		enrutador.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
		cabeceras := servir(enrutador, httptest.NewRequest(http.MethodGet, "/", nil)).Header()

		for _, nombre := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy"} {
			if cabeceras.Get(nombre) == "" {
				t.Errorf("falta la cabecera %s", nombre)
			}
		}
		if tieneHSTS := cabeceras.Get("Strict-Transport-Security") != ""; tieneHSTS != produccion {
			t.Errorf("HSTS solo debe enviarse en producción (producción=%v, enviada=%v)", produccion, tieneHSTS)
		}
	}
}

func TestIDPeticion(t *testing.T) {
	enrutador := gin.New()
	enrutador.Use(IDPeticion())
	enrutador.GET("/", func(c *gin.Context) { c.String(http.StatusOK, c.GetString(ClaveIDPeticion)) })

	generado := servir(enrutador, httptest.NewRequest(http.MethodGet, "/", nil))
	if len(generado.Body.String()) != 32 || generado.Header().Get(CabeceraIDPeticion) != generado.Body.String() {
		t.Fatalf("debe generar un id de 32 caracteres: %q", generado.Body.String())
	}

	propio := httptest.NewRequest(http.MethodGet, "/", nil)
	propio.Header.Set(CabeceraIDPeticion, "mi-id")
	if cuerpo := servir(enrutador, propio).Body.String(); cuerpo != "mi-id" {
		t.Fatalf("debe respetar el id enviado por el cliente: %q", cuerpo)
	}

	largo := httptest.NewRequest(http.MethodGet, "/", nil)
	largo.Header.Set(CabeceraIDPeticion, strings.Repeat("a", 100))
	if cuerpo := servir(enrutador, largo).Body.String(); len(cuerpo) != 32 {
		t.Fatalf("un id demasiado largo debe reemplazarse: %d", len(cuerpo))
	}
}

func TestRegistroPeticionesUsaElNivelSegunElEstado(t *testing.T) {
	var salida bytes.Buffer
	registro := slog.New(slog.NewTextHandler(&salida, nil))
	enrutador := gin.New()
	enrutador.Use(RegistroPeticiones(registro))
	enrutador.GET("/:estado", func(c *gin.Context) {
		switch c.Param("estado") {
		case "error":
			c.Status(http.StatusInternalServerError)
		case "aviso":
			c.Status(http.StatusNotFound)
		default:
			c.Status(http.StatusOK)
		}
	})

	for ruta, nivel := range map[string]string{"/ok": "level=INFO", "/aviso": "level=WARN", "/error": "level=ERROR"} {
		salida.Reset()
		servir(enrutador, httptest.NewRequest(http.MethodGet, ruta, nil))
		if !strings.Contains(salida.String(), nivel) {
			t.Errorf("%s debe registrarse con %s: %s", ruta, nivel, salida.String())
		}
	}
}

func TestTiempoLimiteYLimiteCuerpo(t *testing.T) {
	enrutador := gin.New()
	enrutador.GET("/lento", TiempoLimite(20*time.Millisecond), func(c *gin.Context) {
		select {
		case <-c.Request.Context().Done():
			c.Status(http.StatusGatewayTimeout)
		case <-time.After(time.Second):
			c.Status(http.StatusOK)
		}
	})
	enrutador.POST("/cuerpo", LimiteCuerpo(10), func(c *gin.Context) {
		if _, err := io.ReadAll(c.Request.Body); err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusOK)
	})

	if codigo := servir(enrutador, httptest.NewRequest(http.MethodGet, "/lento", nil)).Code; codigo != http.StatusGatewayTimeout {
		t.Fatalf("el contexto debe cancelarse al vencer el tiempo límite, dio %d", codigo)
	}
	if codigo := servir(enrutador, httptest.NewRequest(http.MethodPost, "/cuerpo", strings.NewReader("corto"))).Code; codigo != http.StatusOK {
		t.Fatalf("un cuerpo pequeño debe pasar, dio %d", codigo)
	}
	if codigo := servir(enrutador, httptest.NewRequest(http.MethodPost, "/cuerpo", strings.NewReader(strings.Repeat("x", 50)))).Code; codigo != http.StatusRequestEntityTooLarge {
		t.Fatalf("un cuerpo grande debe cortarse, dio %d", codigo)
	}
}

func TestLimitadorPeticionesCompartidoEnPostgres(t *testing.T) {
	pool := pruebasbd.Requerir(t, base)
	base.Vaciar(t)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	limitador := NuevoLimitadorPeticiones(ctx, pool, registroSilencioso(), "prueba", 60, 3)
	enrutador := gin.New()
	enrutador.GET("/", limitador.Middleware(), func(c *gin.Context) { c.Status(http.StatusOK) })

	codigos := make([]int, 0, 5)
	var ultima *httptest.ResponseRecorder
	for range 5 {
		ultima = servir(enrutador, httptest.NewRequest(http.MethodGet, "/", nil))
		codigos = append(codigos, ultima.Code)
	}
	esperados := []int{200, 200, 200, 429, 429}
	for i := range esperados {
		if codigos[i] != esperados[i] {
			t.Fatalf("con ráfaga 3 se esperaba %v, se obtuvo %v", esperados, codigos)
		}
	}
	if ultima.Header().Get("Retry-After") != "1" {
		t.Fatalf("un 429 debe indicar Retry-After: %q", ultima.Header().Get("Retry-After"))
	}

	otraInstancia := NuevoLimitadorPeticiones(ctx, pool, registroSilencioso(), "prueba", 60, 3)
	enrutador2 := gin.New()
	enrutador2.GET("/", otraInstancia.Middleware(), func(c *gin.Context) { c.Status(http.StatusOK) })
	if codigo := servir(enrutador2, httptest.NewRequest(http.MethodGet, "/", nil)).Code; codigo != http.StatusTooManyRequests {
		t.Fatalf("otra réplica de la API debe compartir el mismo límite, dio %d", codigo)
	}

	ctxCerrado, cerrar := context.WithCancel(context.Background())
	cerrar()
	peticion := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctxCerrado)
	if codigo := servir(enrutador, peticion).Code; codigo != http.StatusOK {
		t.Fatalf("si Postgres no responde, el limitador debe dejar pasar, dio %d", codigo)
	}
}

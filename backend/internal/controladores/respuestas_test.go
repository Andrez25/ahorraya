package controladores

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

func TestResponderErrorTraduceErroresDeDominio(t *testing.T) {
	gin.SetMode(gin.TestMode)
	registro := slog.New(slog.NewTextHandler(io.Discard, nil))

	casos := []struct {
		err      error
		esperado int
	}{
		{fmt.Errorf("%w: dato malo", servicios.ErrParametroInvalido), http.StatusBadRequest},
		{servicios.ErrCredencialesInvalidas, http.StatusUnauthorized},
		{servicios.ErrSesionInvalida, http.StatusUnauthorized},
		{fmt.Errorf("%w: no está", servicios.ErrNoEncontrado), http.StatusNotFound},
		{servicios.ErrCorreoRegistrado, http.StatusConflict},
		{fmt.Errorf("%w: choque", servicios.ErrConflicto), http.StatusConflict},
		{servicios.ErrCuentaBloqueada, http.StatusTooManyRequests},
		{errors.New("fallo inesperado"), http.StatusInternalServerError},
	}
	for _, c := range casos {
		respuesta := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(respuesta)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		responderError(ctx, registro, c.err)
		if respuesta.Code != c.esperado {
			t.Errorf("%v: estado %d, se esperaba %d", c.err, respuesta.Code, c.esperado)
		}
	}
}

type baseCaida struct{}

func (baseCaida) Ping(context.Context) error { return errors.New("sin conexión") }

func TestSaludDegradadaSinBaseDeDatos(t *testing.T) {
	gin.SetMode(gin.TestMode)
	enrutador := gin.New()
	enrutador.GET("/salud", NuevoControladorSalud(baseCaida{}).Verificar)

	respuesta := httptest.NewRecorder()
	enrutador.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/salud", nil))
	if respuesta.Code != http.StatusServiceUnavailable {
		t.Fatalf("sin base de datos la salud debe responder 503, dio %d", respuesta.Code)
	}
}

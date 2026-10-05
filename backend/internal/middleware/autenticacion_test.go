package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/gin-gonic/gin"
)

type verificadorFalso struct {
	rol string
	err error
}

func (v verificadorFalso) RolDe(_ context.Context, _ int64) (string, error) {
	return v.rol, v.err
}

func peticionConCuentaVigente(verificador VerificadorRol) (*httptest.ResponseRecorder, string) {
	gin.SetMode(gin.TestMode)
	enrutador := gin.New()
	rolVisto := ""
	enrutador.GET("/prueba", func(c *gin.Context) {
		c.Set(ClaveUsuarioID, int64(7))
		c.Next()
	}, RequiereCuentaVigente(verificador), func(c *gin.Context) {
		rolVisto = c.GetString(ClaveRol)
		c.Status(http.StatusNoContent)
	})

	respuesta := httptest.NewRecorder()
	enrutador.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/prueba", nil))
	return respuesta, rolVisto
}

func TestCuentaVigenteDejaPasarYUsaElRolActual(t *testing.T) {
	respuesta, rol := peticionConCuentaVigente(verificadorFalso{rol: modelos.RolAdministrador})
	if respuesta.Code != http.StatusNoContent || rol != modelos.RolAdministrador {
		t.Fatalf("debe dejar pasar con el rol de la base de datos: %d %q", respuesta.Code, rol)
	}
}

func TestCuentaVigenteRechazaUnaCuentaEliminada(t *testing.T) {
	respuesta, _ := peticionConCuentaVigente(verificadorFalso{err: modelos.ErrRegistroNoEncontrado})
	if respuesta.Code != http.StatusUnauthorized {
		t.Fatalf("una cuenta eliminada debe dar 401, dio %d", respuesta.Code)
	}
	if respuesta.Header().Get("WWW-Authenticate") == "" {
		t.Fatal("debe indicar que el token es inválido")
	}
}

func TestCuentaVigenteNoOcultaLosErroresDeLaBase(t *testing.T) {
	respuesta, _ := peticionConCuentaVigente(verificadorFalso{err: errors.New("base caída")})
	if respuesta.Code != http.StatusInternalServerError {
		t.Fatalf("un fallo de la base de datos debe dar 500, dio %d", respuesta.Code)
	}
}

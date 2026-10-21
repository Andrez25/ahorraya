package controladores

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/gin-gonic/gin"
)

func TestLeerJSONDistingueCuerpoGrandeDeJSONInvalido(t *testing.T) {
	gin.SetMode(gin.TestMode)
	enrutador := gin.New()
	enrutador.POST("/", middleware.LimiteCuerpo(64), func(ctx *gin.Context) {
		var destino struct {
			Correo string `json:"correo"`
		}
		if leerJSON(ctx, &destino) {
			ctx.Status(http.StatusNoContent)
		}
	})

	casos := []struct {
		nombre   string
		cuerpo   string
		esperado int
	}{
		{"válido", `{"correo":"a@b.co"}`, http.StatusNoContent},
		{"json inválido", `{correo`, http.StatusBadRequest},
		{"demasiado grande", `{"correo":"` + strings.Repeat("a", 200) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			respuesta := httptest.NewRecorder()
			peticion := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.cuerpo))
			peticion.Header.Set("Content-Type", "application/json")
			enrutador.ServeHTTP(respuesta, peticion)
			if respuesta.Code != c.esperado {
				t.Fatalf("estado %d, se esperaba %d", respuesta.Code, c.esperado)
			}
		})
	}
}

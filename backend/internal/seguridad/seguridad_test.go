package seguridad

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestContrasena(t *testing.T) {
	hash, err := GenerarHash("MiClave123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("formato inesperado: %s", hash)
	}

	if valida, _ := VerificarContrasena("MiClave123", hash); !valida {
		t.Fatal("la contraseña correcta fue rechazada")
	}
	if valida, _ := VerificarContrasena("OtraClave123", hash); valida {
		t.Fatal("una contraseña incorrecta fue aceptada")
	}

	otroHash, _ := GenerarHash("MiClave123")
	if otroHash == hash {
		t.Fatal("dos hashes de la misma contraseña deben ser distintos por la sal")
	}

	if _, err := VerificarContrasena("x", "hash-corrupto"); err == nil {
		t.Fatal("un hash corrupto debe producir error")
	}
}

func TestTokensAcceso(t *testing.T) {
	gestor, err := NuevoGestorTokens(strings.Repeat("s", 40), time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	token, _, err := gestor.GenerarAcceso(42, "usuario")
	if err != nil {
		t.Fatal(err)
	}

	id, rol, err := gestor.ValidarAcceso(token)
	if err != nil || id != 42 || rol != "usuario" {
		t.Fatalf("token válido rechazado: id=%d rol=%s err=%v", id, rol, err)
	}

	otroGestor, _ := NuevoGestorTokens(strings.Repeat("x", 40), time.Minute, time.Hour)
	if _, _, err := otroGestor.ValidarAcceso(token); err == nil {
		t.Fatal("un token firmado con otro secreto fue aceptado")
	}

	vencido, _ := NuevoGestorTokens(strings.Repeat("s", 40), -time.Hour, time.Hour)
	tokenVencido, _, _ := vencido.GenerarAcceso(42, "usuario")
	if _, _, err := gestor.ValidarAcceso(tokenVencido); err == nil {
		t.Fatal("un token vencido fue aceptado")
	}

	sinFirma, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"sub": "1", "iss": emisorTokens}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, _, err := gestor.ValidarAcceso(sinFirma); err == nil {
		t.Fatal("un token sin firma (alg none) fue aceptado")
	}

	if _, err := NuevoGestorTokens("corto", time.Minute, time.Hour); err == nil {
		t.Fatal("se aceptó un secreto demasiado corto")
	}
}

func TestTokenAleatorio(t *testing.T) {
	a, _ := GenerarTokenAleatorio()
	b, _ := GenerarTokenAleatorio()
	if a == b || len(a) < 40 {
		t.Fatal("los tokens aleatorios deben ser largos y únicos")
	}
	if HashToken(a) == HashToken(b) || len(HashToken(a)) != 64 {
		t.Fatal("hash de token inesperado")
	}
}

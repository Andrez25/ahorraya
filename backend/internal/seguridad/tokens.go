package seguridad

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	emisorTokens          = "ahorraya-api"
	longitudMinimaSecreto = 32
)

var ErrTokenInvalido = errors.New("token inválido o vencido")

type reclamos struct {
	Rol string `json:"rol"`
	jwt.RegisteredClaims
}

type GestorTokens struct {
	secreto            []byte
	duracionAcceso     time.Duration
	duracionRenovacion time.Duration
}

func NuevoGestorTokens(secreto string, duracionAcceso, duracionRenovacion time.Duration) (*GestorTokens, error) {
	if len(secreto) < longitudMinimaSecreto {
		return nil, fmt.Errorf("JWT_SECRETO debe tener al menos %d caracteres", longitudMinimaSecreto)
	}
	return &GestorTokens{
		secreto:            []byte(secreto),
		duracionAcceso:     duracionAcceso,
		duracionRenovacion: duracionRenovacion,
	}, nil
}

func (g *GestorTokens) DuracionRenovacion() time.Duration {
	return g.duracionRenovacion
}

func (g *GestorTokens) GenerarAcceso(usuarioID int64, rol string) (string, time.Time, error) {
	ahora := time.Now()
	expira := ahora.Add(g.duracionAcceso)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, reclamos{
		Rol: rol,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(usuarioID, 10),
			Issuer:    emisorTokens,
			IssuedAt:  jwt.NewNumericDate(ahora),
			NotBefore: jwt.NewNumericDate(ahora),
			ExpiresAt: jwt.NewNumericDate(expira),
		},
	})

	firmado, err := token.SignedString(g.secreto)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("firmar token: %w", err)
	}
	return firmado, expira, nil
}

func (g *GestorTokens) ValidarAcceso(texto string) (int64, string, error) {
	datos := &reclamos{}

	_, err := jwt.ParseWithClaims(texto, datos,
		func(*jwt.Token) (any, error) { return g.secreto, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(emisorTokens),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil {
		return 0, "", ErrTokenInvalido
	}

	id, err := strconv.ParseInt(datos.Subject, 10, 64)
	if err != nil || id < 1 {
		return 0, "", ErrTokenInvalido
	}

	return id, datos.Rol, nil
}

func GenerarTokenAleatorio() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generar token aleatorio: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func HashToken(token string) string {
	suma := sha256.Sum256([]byte(token))
	return hex.EncodeToString(suma[:])
}

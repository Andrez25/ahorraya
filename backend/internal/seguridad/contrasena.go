package seguridad

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type parametrosArgon2 struct {
	memoria       uint32
	iteraciones   uint32
	paralelismo   uint8
	longitudSal   uint32
	longitudClave uint32
}

var parametrosPorDefecto = parametrosArgon2{
	memoria:       19 * 1024,
	iteraciones:   2,
	paralelismo:   1,
	longitudSal:   16,
	longitudClave: 32,
}

var ErrHashInvalido = errors.New("formato de hash de contraseña inválido")

func GenerarHash(contrasena string) (string, error) {
	p := parametrosPorDefecto

	sal := make([]byte, p.longitudSal)
	if _, err := rand.Read(sal); err != nil {
		return "", fmt.Errorf("generar sal: %w", err)
	}

	clave := argon2.IDKey([]byte(contrasena), sal, p.iteraciones, p.memoria, p.paralelismo, p.longitudClave)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memoria, p.iteraciones, p.paralelismo,
		base64.RawStdEncoding.EncodeToString(sal),
		base64.RawStdEncoding.EncodeToString(clave),
	), nil
}

func VerificarContrasena(contrasena, hash string) (bool, error) {
	p, sal, clave, err := decodificarHash(hash)
	if err != nil {
		return false, err
	}

	calculada := argon2.IDKey([]byte(contrasena), sal, p.iteraciones, p.memoria, p.paralelismo, uint32(len(clave)))
	return subtle.ConstantTimeCompare(clave, calculada) == 1, nil
}

func decodificarHash(hash string) (parametrosArgon2, []byte, []byte, error) {
	var p parametrosArgon2

	partes := strings.Split(hash, "$")
	if len(partes) != 6 || partes[1] != "argon2id" {
		return p, nil, nil, ErrHashInvalido
	}

	var version int
	if _, err := fmt.Sscanf(partes[2], "v=%d", &version); err != nil || version != argon2.Version {
		return p, nil, nil, ErrHashInvalido
	}

	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &p.memoria, &p.iteraciones, &p.paralelismo); err != nil {
		return p, nil, nil, ErrHashInvalido
	}

	sal, err := base64.RawStdEncoding.DecodeString(partes[4])
	if err != nil {
		return p, nil, nil, ErrHashInvalido
	}

	clave, err := base64.RawStdEncoding.DecodeString(partes[5])
	if err != nil || len(clave) == 0 {
		return p, nil, nil, ErrHashInvalido
	}

	return p, sal, clave, nil
}

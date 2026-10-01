package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

const (
	CabeceraIDPeticion = "X-Request-ID"
	ClaveIDPeticion    = "id_peticion"
)

func IDPeticion() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(CabeceraIDPeticion)
		if id == "" || len(id) > 64 {
			id = generarID()
		}
		c.Set(ClaveIDPeticion, id)
		c.Header(CabeceraIDPeticion, id)
		c.Next()
	}
}

func generarID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

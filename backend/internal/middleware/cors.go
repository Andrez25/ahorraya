package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CORS(origenesPermitidos []string) gin.HandlerFunc {
	permitidos := make(map[string]struct{}, len(origenesPermitidos))
	for _, origen := range origenesPermitidos {
		permitidos[origen] = struct{}{}
	}

	return func(c *gin.Context) {
		c.Header("Vary", "Origin")

		if origen := c.GetHeader("Origin"); origen != "" {
			if _, existe := permitidos[origen]; existe {
				c.Header("Access-Control-Allow-Origin", origen)
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
				c.Header("Access-Control-Expose-Headers", "X-Request-ID")
				c.Header("Access-Control-Max-Age", "600")
			}
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Entorno         string
	Puerto          string
	URLBaseDatos    string
	MaxConexiones   int32
	OrigenesCORS    []string
	TiempoLectura   time.Duration
	TiempoEscritura time.Duration
}

func Cargar() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Entorno:         obtener("ENTORNO", "desarrollo"),
		Puerto:          obtener("PUERTO", "8080"),
		URLBaseDatos:    os.Getenv("URL_BASE_DATOS"),
		MaxConexiones:   int32(obtenerEntero("BD_MAX_CONEXIONES", 10)),
		OrigenesCORS:    obtenerLista("ORIGENES_CORS", "http://localhost:5173"),
		TiempoLectura:   obtenerDuracion("SERVIDOR_TIEMPO_LECTURA", 10*time.Second),
		TiempoEscritura: obtenerDuracion("SERVIDOR_TIEMPO_ESCRITURA", 15*time.Second),
	}

	if cfg.URLBaseDatos == "" {
		return nil, errors.New("la variable URL_BASE_DATOS es obligatoria")
	}

	return cfg, nil
}

func (c *Config) EsProduccion() bool {
	return c.Entorno == "produccion"
}

func obtener(clave, porDefecto string) string {
	if valor, existe := os.LookupEnv(clave); existe && valor != "" {
		return valor
	}
	return porDefecto
}

func obtenerEntero(clave string, porDefecto int) int {
	valor, err := strconv.Atoi(os.Getenv(clave))
	if err != nil || valor <= 0 {
		return porDefecto
	}
	return valor
}

func obtenerDuracion(clave string, porDefecto time.Duration) time.Duration {
	valor, err := time.ParseDuration(os.Getenv(clave))
	if err != nil || valor <= 0 {
		return porDefecto
	}
	return valor
}

func obtenerLista(clave, porDefecto string) []string {
	partes := strings.Split(obtener(clave, porDefecto), ",")
	lista := make([]string, 0, len(partes))
	for _, parte := range partes {
		if limpio := strings.TrimSpace(parte); limpio != "" {
			lista = append(lista, limpio)
		}
	}
	return lista
}

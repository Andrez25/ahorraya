package config

import (
	"errors"
	"fmt"
	"io/fs"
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
	Proxies         []string
	LimitePorMinuto int
	LimiteRafaga    int
	LimiteAuth      int
	RafagaAuth      int
	JWTSecreto      string
	DuracionAcceso  time.Duration
	DuracionSesion  time.Duration
	URLFrontend     string
	SMTP            ConfigSMTP
	TiempoLectura   time.Duration
	TiempoEscritura time.Duration
	Scraping        ConfigScraping
}

type ConfigSMTP struct {
	Host       string
	Puerto     int
	Usuario    string
	Contrasena string
	Remitente  string
}

type ConfigScraping struct {
	Horario          string
	Zona             string
	Agente           string
	Pausa            time.Duration
	TiempoMaximo     time.Duration
	LimitePorTermino int
	TamanoLote       int
	UmbralCorte      int
	DiasRetencion    int
}

func Cargar() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("leer el archivo .env: %w", err)
	}

	cfg := &Config{
		Entorno:         obtener("ENTORNO", "desarrollo"),
		Puerto:          obtener("PUERTO", "8080"),
		URLBaseDatos:    os.Getenv("URL_BASE_DATOS"),
		MaxConexiones:   int32(obtenerEntero("BD_MAX_CONEXIONES", 10)),
		OrigenesCORS:    obtenerLista("ORIGENES_CORS", "http://localhost:5173"),
		Proxies:         obtenerLista("PROXIES_CONFIABLES", ""),
		LimitePorMinuto: obtenerEntero("LIMITE_PETICIONES_POR_MINUTO", 60),
		LimiteRafaga:    obtenerEntero("LIMITE_RAFAGA", 20),
		LimiteAuth:      obtenerEntero("LIMITE_AUTH_POR_MINUTO", 10),
		RafagaAuth:      obtenerEntero("LIMITE_AUTH_RAFAGA", 5),
		JWTSecreto:      os.Getenv("JWT_SECRETO"),
		DuracionAcceso:  obtenerDuracion("JWT_DURACION_ACCESO", 15*time.Minute),
		DuracionSesion:  obtenerDuracion("JWT_DURACION_SESION", 7*24*time.Hour),
		URLFrontend:     obtener("URL_FRONTEND", "http://localhost:5173"),
		SMTP: ConfigSMTP{
			Host:       os.Getenv("SMTP_HOST"),
			Puerto:     obtenerEntero("SMTP_PUERTO", 587),
			Usuario:    os.Getenv("SMTP_USUARIO"),
			Contrasena: os.Getenv("SMTP_CONTRASENA"),
			Remitente:  obtener("SMTP_REMITENTE", "AhorraYa <no-responder@ahorraya.local>"),
		},
		TiempoLectura:   obtenerDuracion("SERVIDOR_TIEMPO_LECTURA", 10*time.Second),
		TiempoEscritura: obtenerDuracion("SERVIDOR_TIEMPO_ESCRITURA", 15*time.Second),
		Scraping: ConfigScraping{
			Horario:          obtener("SCRAPING_HORARIO", "0 9 * * *"),
			Zona:             obtener("SCRAPING_ZONA", "America/Bogota"),
			Agente:           obtener("SCRAPING_AGENTE", "AhorraYaBot/1.0 (+https://github.com/Andrez25/ahorraya)"),
			Pausa:            obtenerDuracion("SCRAPING_PAUSA", 1500*time.Millisecond),
			TiempoMaximo:     obtenerDuracion("SCRAPING_TIEMPO_MAXIMO", 2*time.Hour),
			LimitePorTermino: obtenerEntero("SCRAPING_LIMITE_POR_TERMINO", 100),
			TamanoLote:       obtenerEntero("SCRAPING_TAMANO_LOTE", 200),
			UmbralCorte:      obtenerEntero("SCRAPING_UMBRAL_CORTE", 3),
			DiasRetencion:    obtenerEntero("SCRAPING_DIAS_RETENCION", 60),
		},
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

package scraping

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	tamanoMaximoRespuesta = 20 << 20
	esperaMaximaServidor  = 2 * time.Minute
)

var (
	ErrRespuestaInesperada = errors.New("respuesta inesperada del servidor")
	ErrLimiteExcedido      = fmt.Errorf("%w: la tienda limitó las peticiones (código 429)", ErrRespuestaInesperada)
)

type ClienteHTTP struct {
	cliente    *http.Client
	agente     string
	pausa      time.Duration
	reintentos int
	mutex      sync.Mutex
	ultima     time.Time
}

type resultadoIntento struct {
	reintentable bool
	espera       time.Duration
	err          error
}

func NuevoClienteHTTP(agente string, pausa time.Duration) *ClienteHTTP {
	return &ClienteHTTP{
		cliente:    &http.Client{Timeout: 20 * time.Second},
		agente:     agente,
		pausa:      pausa,
		reintentos: 3,
	}
}

func (c *ClienteHTTP) ObtenerJSON(ctx context.Context, direccion string, destino any) error {
	var ultimoError error
	var espera time.Duration

	for intento := 0; intento <= c.reintentos; intento++ {
		if espera > 0 {
			if err := dormir(ctx, espera); err != nil {
				return err
			}
		}

		if err := c.respetarPausa(ctx); err != nil {
			return err
		}

		resultado := c.intentar(ctx, direccion, destino)
		if resultado.err == nil {
			return nil
		}

		ultimoError = resultado.err
		if !resultado.reintentable {
			return resultado.err
		}
		if errors.Is(resultado.err, ErrLimiteExcedido) && intento >= 1 {
			return resultado.err
		}

		espera = resultado.espera
		if espera <= 0 {
			espera = time.Duration(1<<intento) * 2 * time.Second
		}
	}

	return fmt.Errorf("se agotaron los reintentos: %w", ultimoError)
}

func (c *ClienteHTTP) intentar(ctx context.Context, direccion string, destino any) resultadoIntento {
	peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return resultadoIntento{err: err}
	}
	peticion.Header.Set("User-Agent", c.agente)
	peticion.Header.Set("Accept", "application/json")

	respuesta, err := c.cliente.Do(peticion)
	if err != nil {
		return resultadoIntento{reintentable: ctx.Err() == nil, err: err}
	}
	defer respuesta.Body.Close()

	codigo := respuesta.StatusCode
	errCodigo := fmt.Errorf("%w: código %d", ErrRespuestaInesperada, codigo)

	switch {
	case codigo == http.StatusTooManyRequests:
		descartarCuerpo(respuesta)
		return resultadoIntento{reintentable: true, espera: esperaPorLimite(respuesta), err: ErrLimiteExcedido}
	case codigo >= http.StatusInternalServerError:
		descartarCuerpo(respuesta)
		return resultadoIntento{reintentable: true, err: errCodigo}
	case codigo != http.StatusOK && codigo != http.StatusPartialContent:
		return resultadoIntento{err: errCodigo}
	}

	if err := json.NewDecoder(io.LimitReader(respuesta.Body, tamanoMaximoRespuesta)).Decode(destino); err != nil {
		return resultadoIntento{err: fmt.Errorf("no se pudo leer la respuesta JSON: %w", err)}
	}

	return resultadoIntento{}
}

func esperaPorLimite(respuesta *http.Response) time.Duration {
	if segundos, err := strconv.Atoi(respuesta.Header.Get("Retry-After")); err == nil && segundos > 0 {
		return min(time.Duration(segundos)*time.Second, esperaMaximaServidor)
	}
	return 20 * time.Second
}

func descartarCuerpo(respuesta *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(respuesta.Body, 1<<16))
}

func (c *ClienteHTTP) respetarPausa(ctx context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if espera := c.pausa - time.Since(c.ultima); espera > 0 {
		if err := dormir(ctx, espera); err != nil {
			return err
		}
	}
	c.ultima = time.Now()
	return nil
}

func dormir(ctx context.Context, duracion time.Duration) error {
	temporizador := time.NewTimer(duracion)
	defer temporizador.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-temporizador.C:
		return nil
	}
}

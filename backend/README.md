# AhorraYa - Backend

API en Go (Gin + PostgreSQL) y scraper automático de precios.

## Requisitos

- Go 1.25 o superior
- PostgreSQL 16 (Docker o instalación local)

## Puesta en marcha

    cp .env.ejemplo .env
    docker compose up -d
    go mod tidy
    go run ./cmd/migrar
    go run ./cmd/api

Verificación: GET http://localhost:8080/api/v1/salud

## Estructura

    cmd/api          punto de entrada de la API
    cmd/migrar       aplica las migraciones de base de datos
    internal/        código de la aplicación (no importable desde fuera)
    migraciones/     esquema SQL versionado

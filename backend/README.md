# AhorraYa - Backend

API en Go (Gin + PostgreSQL) y scraper automático de precios.

## Requisitos

- Docker Desktop

## Puesta en marcha

    cp .env.ejemplo .env
    docker compose up -d --build
    docker compose run --rm --entrypoint /app/migrar api

Verificación: GET http://localhost:8080/api/v1/salud

## Scraper

    docker compose run --rm --entrypoint /app/scraper api

Con el parámetro -modo=programado queda corriendo y ejecuta todos los días a las 9:00 (hora de Bogotá).

## Estructura

    cmd/api               punto de entrada de la API
    cmd/migrar            aplica las migraciones de base de datos
    cmd/scraper           extracción automática de precios
    internal/scraping     cliente HTTP y adaptadores por tienda
    internal/servicios    lógica de negocio
    internal/repositorios acceso a PostgreSQL
    migraciones/          esquema SQL versionado

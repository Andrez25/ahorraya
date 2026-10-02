FROM golang:1.27-alpine AS compilacion
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN mkdir /salida && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /salida/ ./cmd/...

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=compilacion /salida/ /app/
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/api"]

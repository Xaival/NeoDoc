# Fase 1: compila el programa
FROM golang:1.27 AS build
WORKDIR /src
# Solo el código Go, para que las claves no entren en la imagen
COPY go.* *.go ./
RUN CGO_ENABLED=0 go build -o /app .

# Fase 2: imagen final, solo con el programa
FROM alpine:3.24
COPY --from=build /app /app
ENV NEODOC_PAGINA=/neodoc/pagina NEODOC_CLAVES=/neodoc/claves
EXPOSE 8080
CMD ["/app"]

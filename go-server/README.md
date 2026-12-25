# NeoDoc con Go

Hace lo mismo que `NeoDoc.php`, sin Apache ni PHP: muestra el documento, permite editarlo con usuario y contraseña, guarda los cambios y admite subir imágenes, audio y vídeo.

## Qué es cada cosa

```
go-server/
├── pagina/                    # Lo que se ve en la web
│   └── documento.html         # El documento con su editor
└── servidor/                  # El programa que la muestra y la guarda
    ├── claves/                # Usuario y contraseña (privado)
    ├── main.go                # Arranque y peticiones
    ├── acceso.go              # Usuario, sesiones y bloqueo por fallos
    ├── documento.go           # Leer, comprobar y guardar el documento
    ├── multimedia.go          # Subir y mostrar archivos
    ├── limpieza.go            # Borrar los archivos que ya no se usan
    ├── descargas.go           # Archivos de otras webs, al exportar un chat
    ├── huellas.go             # Botones del editor permitidos
    ├── go.mod y go.sum        # Librerías que usa
    ├── Dockerfile             # Cómo se crea la imagen
    └── docker-compose.yml     # Puerto, carpetas y usuario
```

Al usarlo se crean solos `multimedia/` e `historial.json` en `pagina`, y el usuario, la clave de las sesiones y los bloqueos en `servidor/claves`. Lo que hay en `servidor` nunca se puede abrir desde la web.

Cómo se relacionan:

- El navegador recibe `pagina/documento.html`, que contiene el editor. `main.go` atiende las peticiones de ese editor y se las pasa a los demás archivos.
- Al pulsar **Editar**, `acceso.go` comprueba el usuario guardado en `servidor/claves/`.
- Al pulsar **Guardar**, `documento.go` revisa el contenido, usa `huellas.go` para rechazar botones desconocidos y escribe en `pagina/`.
- Al subir un archivo, `multimedia.go` lo guarda en `pagina/multimedia/`. Si subes dos veces el mismo, solo ocupa uno. Después de guardar, `limpieza.go` borra los que lleven 30 días sin usarse. Al exportar un chat, `descargas.go` trae los que están en otras webs.
- `Dockerfile` crea el programa y `docker-compose.yml` lo pone en marcha con las carpetas `pagina` y `claves`. Tu documento y tu contraseña están ahí: haz copia de las dos.

Para cambiar de sitio las carpetas sin Docker, usa las variables `NEODOC_PAGINA` y `NEODOC_CLAVES`.

El editor es el mismo que el de [NeoDoc.php](../php/NeoDoc.php).

## Ponerlo en marcha

Todas las órdenes se escriben dentro de la carpeta `servidor`.

**1. Permisos.** `pagina` y `claves` tienen que ser del usuario que aparece en `docker-compose.yml`:

```bash
chown -R 1001:1001 ../pagina claves
```

**2. Arrancar:**

```bash
docker compose up -d --build
```

**3. Cambiar la contraseña.** Al principio se entra con `admin` / `admin`. Cámbialo antes de publicarlo; no hace falta reiniciar:

```bash
docker exec -it neodoc /app clave USUARIO
```

**4. Abrir** `http://IP-DEL-SERVIDOR:8080`.

Sin Docker, con Go instalado: `go run .`

## Detrás de un proxy inverso

Activa `NEODOC_PROXY` en `docker-compose.yml` con la red del proxy. Sin eso, todas las visitas parecen venir de la misma dirección, y tres contraseñas mal puestas bloquearían la entrada a todos durante una hora.

El proxy tiene que enviar la cabecera `X-Real-IP`, como hace Nginx Proxy Manager, y permitir envíos de 64 MB.

## Límites

Documento de 64 MiB, historial de 8 MiB y 20 MiB por cada archivo multimedia. Al exportar un chat, el servidor descarga las imágenes enlazadas a otras webs, así que necesita salida a internet. Nunca descarga de direcciones de tu red.

## Si te quedas bloqueado

Borra `servidor/claves/accesos.json`.

## Si vienes de la versión con la carpeta `datos`

Para el servidor y mueve tus archivos antes de arrancar el nuevo:

- `datos/documento.html`, `datos/historial.json` y `datos/multimedia/` van a `pagina/`.
- `claves/` y `datos/accesos.json` van a `servidor/claves/`.

## Actualizar el editor

Exporta el documento, cambia `pagina/documento.html` por el nuevo e importa el documento. El `documento.html` es lo que hay en `NeoDoc.php` después de `__halt_compiler();`. Si la versión nueva cambia `NEODOC_HASHES_EVENTOS`, copia esas huellas en `huellas.go`.

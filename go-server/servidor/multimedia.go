package main

// Archivos de la carpeta multimedia: subirlos y mostrarlos

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxArchivo = 20 << 20 // 20 MiB

func subirArchivo(w http.ResponseWriter, r *http.Request) {
	const exceso = "El archivo debe ocupar como máximo 20 MiB."
	r.Body = http.MaxBytesReader(w, r.Body, maxArchivo+1<<20) // Un poco más, por los datos del formulario
	partes, err := r.MultipartReader()
	if err != nil {
		responderError(w, http.StatusBadRequest, "No se recibió un archivo válido.")
		return
	}
	for {
		parte, err := partes.NextPart()
		if err != nil {
			responderError(w, http.StatusBadRequest, "No se recibió un archivo válido.")
			return
		}
		if parte.FormName() != "archivo" {
			continue
		}
		datos, err := io.ReadAll(io.LimitReader(parte, maxArchivo+1))
		var grande *http.MaxBytesError
		if len(datos) > maxArchivo || errors.As(err, &grande) {
			responderError(w, http.StatusRequestEntityTooLarge, exceso)
			return
		}
		if err != nil || len(datos) == 0 {
			responderError(w, http.StatusBadRequest, "No se recibió un archivo válido.")
			return
		}
		extension := tipoArchivo(datos)
		if extension == "" {
			responderError(w, http.StatusUnsupportedMediaType, "Tipo de archivo no admitido.")
			return
		}
		// El nombre sale del contenido: subir dos veces el mismo archivo no lo duplica
		nombre := huella(datos)[:32] + "." + extension
		destino := filepath.Join(carpetaMedios, nombre)
		cerrojoDatos.Lock()
		ahora := time.Now()
		if err = os.Chtimes(destino, ahora, ahora); err != nil { // Si ya estaba, basta con renovar la fecha
			err = escribirArchivo(destino, datos)
		}
		cerrojoDatos.Unlock()
		if err != nil {
			errorInterno(w, err)
			return
		}
		respuesta, _ := json.Marshal(map[string]string{"ruta": "./multimedia/" + nombre})
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(respuesta)
		return
	}
}

// tipoArchivo reconoce el archivo por su contenido, no por el nombre que traiga
func tipoArchivo(datos []byte) string {
	empieza := func(texto string) bool { return bytes.HasPrefix(datos, []byte(texto)) }
	tramo := func(desde int, texto string) bool {
		return len(datos) >= desde+len(texto) && string(datos[desde:desde+len(texto)]) == texto
	}
	switch {
	case empieza("\x89PNG\r\n\x1a\n"):
		return "png"
	case empieza("\xff\xd8\xff"):
		return "jpg"
	case empieza("GIF87a"), empieza("GIF89a"):
		return "gif"
	case empieza("RIFF") && tramo(8, "WEBP"):
		return "webp"
	case empieza("RIFF") && tramo(8, "WAVE"):
		return "wav"
	case empieza("OggS"):
		return "ogg"
	case empieza("\x1a\x45\xdf\xa3"):
		return "webm"
	case tramo(4, "ftypavi"):
		return "avif"
	case tramo(4, "ftypM4A"):
		return "m4a"
	case tramo(4, "ftyp"):
		return "mp4"
	case empieza("ID3"), len(datos) >= 2 && datos[0] == 0xff && datos[1]&0xe0 == 0xe0:
		return "mp3"
	}
	return ""
}

// Tipos fijos: no dependen de lo que tenga instalado el sistema
var tiposMultimedia = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".svg":  "image/svg+xml",
	".wav":  "audio/wav",
	".ogg":  "audio/ogg",
	".opus": "audio/ogg",
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".webm": "video/webm",
	".mp4":  "video/mp4",
	".vtt":  "text/vtt; charset=utf-8",
	".pdf":  "application/pdf",
}

// verMultimedia entrega solo archivos multimedia, sin listar la carpeta
func verMultimedia(w http.ResponseWriter, r *http.Request) {
	nombre := strings.TrimPrefix(r.URL.Path, "/multimedia/")
	tipo, admitido := tiposMultimedia[strings.ToLower(filepath.Ext(nombre))]
	raiz, err := os.OpenRoot(carpetaMedios) // Impide salir de la carpeta
	if err != nil {
		errorInterno(w, err)
		return
	}
	defer raiz.Close()
	if !admitido || strings.HasPrefix(nombre, ".") || strings.Contains(nombre, "/.") {
		http.NotFound(w, r)
		return
	}
	archivo, err := raiz.Open(filepath.FromSlash(nombre))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer archivo.Close()
	info, err := archivo.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	cabecerasSeguridad(w)
	w.Header().Set("Cache-Control", "no-cache") // Se guarda, pero preguntando si ha cambiado
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	w.Header().Set("Content-Type", tipo)
	http.ServeContent(w, r, "", info.ModTime(), archivo)
}

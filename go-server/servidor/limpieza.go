package main

// Retira de multimedia los archivos que ya no usa nadie

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	plazoSinUso    = 30 * 24 * time.Hour // Lo que se conserva un archivo que ya no usa nadie
	maxListaLimpia = 8 << 20
)

var (
	nombreSubido     = regexp.MustCompile(`\A([a-f0-9]{32})\.(?:png|jpg|gif|webp|avif|wav|ogg|webm|mp4|mp3|m4a)\z`)
	soloNombre       = regexp.MustCompile(`\A[a-f0-9]{32}\z`)
	archivosConTexto = regexp.MustCompile(`(?i)\.(?:php|x?html?|json|js|css|md|txt|xml|svg|bak|old)\z`)
)

// Los nombres de los archivos subidos son 32 cifras hexadecimales. Las plantillas y el
// código personalizado van en Base64 dentro del documento.
var codificados = regexp.MustCompile(`(?i)application/x-neodoc-(?:templates|script)[^>]*>([a-z0-9+/=\s]*)<`)

// anotarNombres apunta en enUso todos los nombres de archivo que aparecen en un texto
func anotarNombres(texto []byte, enUso map[string]bool) {
	desde := 0
	for i := 0; i <= len(texto); i++ {
		if i < len(texto) && strings.IndexByte("0123456789abcdefABCDEF", texto[i]) >= 0 {
			continue
		}
		for ; desde+32 <= i; desde++ {
			enUso[strings.ToLower(string(texto[desde:desde+32]))] = true
		}
		desde = i + 1
	}
	for _, partes := range codificados.FindAllSubmatch(texto, -1) {
		// Lo que no sea Base64 es texto que solo se parece: el propio documento ya se ha mirado
		if codigo, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(partes[1])), "")); err == nil {
			anotarNombres(codigo, enUso)
		}
	}
}

// limpiarArchivos lo pide el editor después de guardar. Envía los nombres que aparecen en
// las copias recuperables y las plantillas del navegador, que desde aquí no se ven.
func limpiarArchivos(w http.ResponseWriter, r *http.Request) {
	datos, ok := leerCuerpo(w, r, "application/json", maxListaLimpia, "La lista de archivos es demasiado grande.")
	if !ok {
		return
	}
	var lista []string
	err := json.Unmarshal(datos, &lista)
	enUso := map[string]bool{}
	for _, nombre := range lista {
		if !soloNombre.MatchString(nombre) {
			err = fmt.Errorf("nombre no válido")
		}
		enUso[nombre] = true
	}
	if err != nil || lista == nil {
		responderError(w, http.StatusBadRequest, "La lista de archivos no es válida.")
		return
	}
	cerrojoDatos.Lock()
	defer cerrojoDatos.Unlock()
	if err := borrarSinUso(enUso, time.Now()); err != nil {
		errorInterno(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// borrarSinUso apunta desde cuándo no se usa cada archivo y borra los que han cumplido el
// plazo. Si algún documento no se puede leer, no borra nada.
func borrarSinUso(enUso map[string]bool, ahora time.Time) error {
	entradas, err := os.ReadDir(carpetaPagina)
	if err != nil {
		return err
	}
	for _, entrada := range entradas {
		if entrada.IsDir() || !archivosConTexto.MatchString(entrada.Name()) {
			continue
		}
		texto, err := os.ReadFile(filepath.Join(carpetaPagina, entrada.Name()))
		if err != nil {
			return err
		}
		anotarNombres(texto, enUso)
	}

	anteriores, sinUso := map[string]int64{}, map[string]int64{}
	if datos, err := os.ReadFile(rutaSinUso); err == nil && json.Unmarshal(datos, &anteriores) != nil {
		anteriores = map[string]int64{} // Dañado: se empieza a contar de nuevo
	}
	medios, err := os.ReadDir(carpetaMedios)
	if err != nil {
		return err
	}
	limite := ahora.Add(-plazoSinUso)
	for _, medio := range medios {
		// Solo los que subió NeoDoc: lo que se copie a mano en la carpeta no se toca
		partes := nombreSubido.FindStringSubmatch(medio.Name())
		if partes == nil || enUso[partes[1]] || !medio.Type().IsRegular() {
			continue
		}
		desde, apuntado := anteriores[medio.Name()]
		if !apuntado {
			desde = ahora.Unix()
		}
		info, err := medio.Info()
		if err != nil || desde > limite.Unix() || info.ModTime().After(limite) || os.Remove(filepath.Join(carpetaMedios, medio.Name())) != nil {
			sinUso[medio.Name()] = desde
		}
	}
	if maps.Equal(anteriores, sinUso) {
		return nil
	}
	datos, err := json.Marshal(sinUso)
	if err != nil {
		return err
	}
	return escribirArchivo(rutaSinUso, datos)
}

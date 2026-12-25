package main

// Lectura, comprobación y guardado del documento y de su historial

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const (
	maxDocumento = 64 << 20 // 64 MiB
	maxHistorial = 8 << 20  // 8 MiB
	maxScript    = 1398104  // JavaScript personalizado, en Base64
	metaRevision = "neodoc-revision"
)

var (
	inicioHTML = regexp.MustCompile(`(?i)\A<!doctype html>\s*<html\b[^>]*>\s*<head>`)
	finHTML    = regexp.MustCompile(`(?i)</html>\s*\z`)
	versionOK  = regexp.MustCompile(`\A"[a-f0-9]{64}"\z`)
	huellaOK   = regexp.MustCompile(`\A[a-f0-9]{64}\z`)

	cerrojoDatos sync.Mutex // Un solo guardado a la vez
)

// ── Archivos ────────────────────────────────────────────────────────────────

func leerDocumento() ([]byte, error) {
	datos, err := os.ReadFile(rutaDocumento)
	if err != nil {
		return nil, err
	}
	if len(datos) > maxDocumento || !inicioHTML.Match(datos) {
		return nil, fmt.Errorf("%s no es un documento de NeoDoc", rutaDocumento)
	}
	return datos, nil
}

// escribirArchivo escribe primero en un archivo temporal y luego lo cambia por el
// definitivo: si se corta la luz, queda entero el anterior o el nuevo.
func escribirArchivo(destino string, datos []byte) error {
	temporal, err := os.CreateTemp(filepath.Dir(destino), ".neodoc-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temporal.Name())
	_, err = temporal.Write(datos)
	if err == nil {
		err = temporal.Sync()
	}
	if errCierre := temporal.Close(); err == nil {
		err = errCierre
	}
	if err != nil {
		return err
	}
	return os.Rename(temporal.Name(), destino)
}

func huella(datos []byte) string {
	suma := sha256.Sum256(datos)
	return hex.EncodeToString(suma[:])
}

func version(datos []byte) string { return `"` + huella(datos) + `"` }

// separarCabecera corta el documento justo después de <head>
func separarCabecera(documento []byte) (inicio, resto []byte) {
	corte := inicioHTML.FindIndex(documento)[1]
	return documento[:corte], documento[corte:]
}

// leerCuerpo lee lo que envía el editor. Si no vale, responde con el error.
func leerCuerpo(w http.ResponseWriter, r *http.Request, tipo string, limite int64, exceso string) ([]byte, bool) {
	if r.Header.Get("Content-Type") != tipo {
		responderError(w, http.StatusUnsupportedMediaType, "Formato de envío no permitido.")
		return nil, false
	}
	datos, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limite))
	var grande *http.MaxBytesError
	if errors.As(err, &grande) {
		responderError(w, http.StatusRequestEntityTooLarge, exceso)
		return nil, false
	}
	if err != nil {
		responderError(w, http.StatusBadRequest, "No se pudo leer lo enviado.")
		return nil, false
	}
	return datos, true
}

// ── Guardar ─────────────────────────────────────────────────────────────────

func guardarDocumento(w http.ResponseWriter, r *http.Request) {
	anterior := r.Header.Get("If-Match")
	if !versionOK.MatchString(anterior) {
		responderError(w, http.StatusPreconditionRequired, "Falta la versión del documento. Vuelve a abrir NeoDoc.")
		return
	}
	nuevo, ok := leerCuerpo(w, r, "application/octet-stream", maxDocumento, "El documento supera el límite de 64 MiB.")
	if !ok {
		return
	}

	cerrojoDatos.Lock()
	defer cerrojoDatos.Unlock()
	actual, err := leerDocumento()
	if err != nil {
		errorInterno(w, err)
		return
	}
	huellas, err := huellasScripts(actual)
	if err != nil {
		errorInterno(w, err)
		return
	}
	if !documentoPermitido(nuevo, huellas) {
		responderError(w, http.StatusUnprocessableEntity, "El documento contiene código activo o controles que NeoDoc no admite.")
		return
	}
	if version(actual) != anterior {
		responderError(w, http.StatusPreconditionFailed, "El archivo cambió desde que lo abriste. Exporta tus cambios antes de recargar.")
		return
	}
	if err := escribirArchivo(rutaDocumento, nuevo); err != nil {
		errorInterno(w, err)
		return
	}
	w.Header().Set("ETag", version(nuevo))
	w.WriteHeader(http.StatusNoContent)
}

// ── Historial ───────────────────────────────────────────────────────────────

func leerHistorial() ([]byte, error) {
	datos, err := os.ReadFile(rutaHistorial)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return datos, err
}

func versionHistorial(datos []byte) string {
	if datos == nil {
		return `"0"`
	}
	return version(datos)
}

func guardarHistorial(w http.ResponseWriter, r *http.Request) {
	anterior, revision := r.Header.Get("If-Match"), r.Header.Get("X-NeoDoc-Revision")
	if (anterior != `"0"` && !versionOK.MatchString(anterior)) || !huellaOK.MatchString(revision) {
		responderError(w, http.StatusPreconditionRequired, "Falta la versión del historial.")
		return
	}
	const exceso = "El historial supera el límite de almacenamiento."
	contenido, ok := leerCuerpo(w, r, "application/json", maxHistorial, exceso)
	if !ok {
		return
	}
	if !historialValido(contenido) {
		responderError(w, http.StatusBadRequest, "El historial no es válido.")
		return
	}
	nuevo := slices.Concat([]byte(`{"revision":"`+revision+`","datos":`), contenido, []byte("}"))
	if len(nuevo) > maxHistorial {
		responderError(w, http.StatusRequestEntityTooLarge, exceso)
		return
	}

	cerrojoDatos.Lock()
	defer cerrojoDatos.Unlock()
	actual, err := leerHistorial()
	if err != nil {
		errorInterno(w, err)
		return
	}
	documento, err := leerDocumento()
	if err != nil {
		errorInterno(w, err)
		return
	}
	if versionHistorial(actual) != anterior || huella(documento) != revision {
		responderError(w, http.StatusPreconditionFailed, "El historial o el documento cambió en otra pestaña.")
		return
	}
	if err := escribirArchivo(rutaHistorial, nuevo); err != nil {
		errorInterno(w, err)
		return
	}
	w.Header().Set("ETag", version(nuevo))
	w.WriteHeader(http.StatusNoContent)
}

func historialValido(contenido []byte) bool {
	var datos map[string]json.RawMessage
	if json.Unmarshal(contenido, &datos) != nil || string(datos["version"]) != "1" {
		return false
	}
	for _, campo := range []string{"contenidos", "estructura", "acciones", "estadoActual"} {
		if valor := datos[campo]; len(valor) == 0 || (valor[0] != '{' && valor[0] != '[') {
			return false
		}
	}
	return true
}

func enviarEstado(w http.ResponseWriter, modo string) {
	estado := struct {
		Automatico       bool            `json:"automatico"`
		Recordado        bool            `json:"recordado"`
		Autorizado       bool            `json:"autorizado"`
		ClaveInicial     bool            `json:"claveInicial"`
		VersionHistorial string          `json:"versionHistorial"`
		Historial        json.RawMessage `json:"historial"`
	}{
		Automatico:       modo == sesionAutomatica,
		Recordado:        modo == sesionAutomatica || modo == sesionRecordada,
		Autorizado:       modo != sinSesion,
		VersionHistorial: `"0"`,
	}
	if estado.Autorizado {
		usuario, err := leerUsuario()
		if err != nil {
			errorInterno(w, err)
			return
		}
		historial, err := leerHistorial()
		if err != nil {
			errorInterno(w, err)
			return
		}
		estado.ClaveInicial = usuario.deFabrica()
		estado.VersionHistorial = versionHistorial(historial)
		estado.Historial = historial
	}
	datos, err := json.Marshal(estado)
	if err != nil {
		errorInterno(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(datos)
}

// ── Comprobaciones de seguridad ─────────────────────────────────────────────

// huellaCodigo calcula la huella de un código como lo hace el navegador
func huellaCodigo(codigo string) string {
	codigo = strings.ReplaceAll(strings.ReplaceAll(codigo, "\r\n", "\n"), "\r", "\n")
	suma := sha256.Sum256([]byte(codigo))
	return base64.StdEncoding.EncodeToString(suma[:])
}

// politica dice al navegador qué código puede ejecutar: el del editor y ningún otro
func politica(huellas []string) string {
	fuentes := func(lista []string) string { return "'sha256-" + strings.Join(lista, "' 'sha256-") + "'" }
	return "frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'none'; frame-src https: http:; " +
		"script-src blob: " + fuentes(huellas) + "; script-src-attr 'unsafe-hashes' " + fuentes(huellasEventos)
}

var scriptsConocidos struct {
	sync.Mutex
	documento string
	huellas   []string
}

// huellasScripts devuelve las huellas del código del editor que lleva el documento del disco.
// Al guardar nunca se admite otro, así que para actualizar NeoDoc basta con cambiar ese archivo.
func huellasScripts(documento []byte) ([]string, error) {
	scriptsConocidos.Lock()
	defer scriptsConocidos.Unlock()
	clave := huella(documento)
	if scriptsConocidos.documento == clave {
		return scriptsConocidos.huellas, nil
	}
	raiz, err := html.Parse(bytes.NewReader(documento))
	if err != nil {
		return nil, err
	}
	var huellas []string
	for nodo := range raiz.Descendants() {
		if nodo.Type == html.ElementNode && nodo.Data == "script" && len(nodo.Attr) == 0 {
			huellas = append(huellas, huellaCodigo(textoDe(nodo)))
		}
	}
	if len(huellas) == 0 {
		return nil, fmt.Errorf("%s no contiene el editor", rutaDocumento)
	}
	scriptsConocidos.documento, scriptsConocidos.huellas = clave, huellas
	return huellas, nil
}

var (
	etiquetasProhibidas = []string{"object", "embed", "applet", "base", "noscript", "foreignobject",
		"animate", "animatemotion", "animatetransform", "set", "portal"}
	atributosProhibidos = []string{"srcdoc", "action", "formaction", "ping", "codebase"}
	atributosURL        = []string{"href", "src", "xlink:href", "poster", "background"}
	permisosIframe      = []string{"allow-scripts", "allow-presentation"}

	base64OK    = regexp.MustCompile(`(?i)\A[a-z0-9+/=]+\z`)
	protocolo   = regexp.MustCompile(`(?i)\A([a-z][a-z0-9+.-]*):`)
	datosMedios = regexp.MustCompile(`(?i)\Adata:(?:image/|audio/|video/|text/vtt[;,])`)
)

// documentoPermitido rechaza lo que no pueda crear el editor, para que nadie cuele código
func documentoPermitido(documento []byte, huellas []string) bool {
	if !inicioHTML.Match(documento) || !finHTML.Match(documento[max(0, len(documento)-1024):]) || !utf8.Valid(documento) {
		return false
	}
	raiz, err := html.Parse(bytes.NewReader(documento))
	if err != nil {
		return false
	}
	var scripts []string
	plantillas, personalizado := false, false
	for nodo := range raiz.Descendants() {
		if nodo.Type != html.ElementNode {
			continue
		}
		etiqueta := strings.ToLower(nodo.Data)
		if slices.Contains(etiquetasProhibidas, etiqueta) || !atributosPermitidos(etiqueta, nodo) {
			return false
		}
		tipo, _ := atributo(nodo, "type")
		switch etiqueta {
		case "script":
			id, _ := atributo(nodo, "id")
			codigo := textoDe(nodo)
			switch {
			case len(nodo.Attr) == 0:
				scripts = append(scripts, huellaCodigo(codigo))
			case len(nodo.Attr) == 2 && id == "NeoDocCustomTemplates" && tipo == "application/x-neodoc-templates" &&
				!plantillas && base64OK.MatchString(strings.TrimSpace(codigo)):
				plantillas = true
			case len(nodo.Attr) == 2 && id == "NeoDocCustomScript" && tipo == "application/x-neodoc-script" &&
				!personalizado && len(codigo) <= maxScript && esBase64(strings.TrimSpace(codigo)):
				personalizado = true
			default:
				return false
			}
		case "link":
			if rel, _ := atributo(nodo, "rel"); !strings.EqualFold(rel, "icon") {
				return false
			}
		case "meta":
			_, equivalente := atributo(nodo, "http-equiv")
			if nombre, _ := atributo(nodo, "name"); equivalente || strings.EqualFold(nombre, metaRevision) {
				return false
			}
		case "input":
			if strings.EqualFold(tipo, "password") {
				return false
			}
		case "iframe":
			permisos, existe := atributo(nodo, "sandbox")
			if !existe || slices.ContainsFunc(strings.Fields(permisos), func(p string) bool {
				return !slices.Contains(permisosIframe, strings.ToLower(p))
			}) {
				return false
			}
		}
	}
	return plantillas && slices.Equal(scripts, huellas)
}

func atributosPermitidos(etiqueta string, nodo *html.Node) bool {
	for _, a := range nodo.Attr {
		nombre := nombreAtributo(a)
		if strings.HasPrefix(nombre, "on") && !slices.Contains(huellasEventos, huellaCodigo(a.Val)) ||
			slices.Contains(atributosProhibidos, nombre) ||
			slices.Contains(atributosURL, nombre) && !urlPermitida(etiqueta, nombre, a.Val) {
			return false
		}
	}
	return true
}

func urlPermitida(etiqueta, atributo, valor string) bool {
	valor = strings.Map(func(c rune) rune {
		if c <= 0x20 || c == 0x7f {
			return -1
		}
		return c
	}, valor)
	partes := protocolo.FindStringSubmatch(valor)
	if partes == nil {
		return true // Ruta relativa
	}
	switch strings.ToLower(partes[1]) {
	case "http", "https":
		return true
	case "mailto", "tel":
		return atributo == "href" && etiqueta == "a"
	case "data":
		return slices.Contains([]string{"img", "audio", "video", "source", "track", "link"}, etiqueta) && datosMedios.MatchString(valor)
	}
	return false
}

func nombreAtributo(a html.Attribute) string {
	if a.Namespace != "" {
		return strings.ToLower(a.Namespace + ":" + a.Key)
	}
	return strings.ToLower(a.Key)
}

// atributo devuelve el primero con ese nombre, que es el que usa el navegador
func atributo(nodo *html.Node, nombre string) (string, bool) {
	for _, a := range nodo.Attr {
		if nombreAtributo(a) == nombre {
			return a.Val, true
		}
	}
	return "", false
}

func textoDe(nodo *html.Node) string {
	var texto strings.Builder
	for hijo := range nodo.Descendants() {
		if hijo.Type == html.TextNode {
			texto.WriteString(hijo.Data)
		}
	}
	return texto.String()
}

func esBase64(texto string) bool {
	_, err := base64.StdEncoding.DecodeString(texto)
	return err == nil
}

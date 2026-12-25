package main

// Servidor de NeoDoc: enseña el documento, permite editarlo con usuario y
// contraseña y guarda los cambios. Hace lo mismo que NeoDoc.php, sin Apache ni PHP.

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	carpetaPagina   = valorEntorno("NEODOC_PAGINA", filepath.Join("..", "pagina")) // Lo que se ve en la web
	carpetaClaves   = valorEntorno("NEODOC_CLAVES", "claves")                      // Privada: no se sirve nunca
	carpetaMedios   = filepath.Join(carpetaPagina, "multimedia")
	rutaDocumento   = filepath.Join(carpetaPagina, "documento.html")
	rutaHistorial   = filepath.Join(carpetaPagina, "historial.json")
	rutaAccesos     = filepath.Join(carpetaClaves, "accesos.json")
	rutaUsuario     = filepath.Join(carpetaClaves, "usuario.json")
	rutaClaveSesion = filepath.Join(carpetaClaves, "sesion.key")
	rutaSinUso      = filepath.Join(carpetaClaves, "sin-uso.json")
)

func valorEntorno(nombre, porDefecto string) string {
	if valor := os.Getenv(nombre); valor != "" {
		return valor
	}
	return porDefecto
}

func main() {
	// Con una orden detrás del programa no se arranca la web
	if len(os.Args) > 1 {
		os.Exit(ejecutarOrden(os.Args[1:]))
	}
	if err := preparar(); err != nil {
		log.Fatal("No se pudo arrancar: ", err)
	}

	web := http.NewServeMux()
	web.HandleFunc("GET /{$}", verDocumento)          // Leer el documento
	web.HandleFunc("POST /{$}", recibirAccion)        // Entrar, guardar, subir archivos…
	web.HandleFunc("GET /multimedia/", verMultimedia) // Imágenes, audio y vídeo

	puerto := valorEntorno("NEODOC_PUERTO", "8080")
	servidor := &http.Server{
		Addr:              ":" + puerto,
		Handler:           web,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	log.Printf("NeoDoc en marcha: http://localhost:%s", puerto)
	log.Fatal(servidor.ListenAndServe())
}

// preparar comprueba al arrancar que todo está en su sitio
func preparar() error {
	for _, ruta := range []string{carpetaPagina, carpetaClaves, carpetaMedios} {
		if err := os.MkdirAll(ruta, 0o750); err != nil {
			return err
		}
	}
	html, err := leerDocumento()
	if err != nil {
		return err
	}
	if _, err := huellasScripts(html); err != nil {
		return err
	}
	if err := cargarClaveSesion(); err != nil {
		return err
	}
	usuario, err := leerUsuario()
	if err != nil {
		return err
	}
	if usuario.deFabrica() {
		log.Print("AVISO: se entra con admin / admin. Cámbialo antes de publicar NeoDoc (orden: clave USUARIO).")
	}
	return nil
}

func ejecutarOrden(args []string) int {
	if len(args) != 2 || args[0] != "clave" {
		fmt.Fprintln(os.Stderr, "Orden disponible:\n  clave USUARIO   Crea o cambia el usuario de edición. La contraseña se escribe después.")
		return 2
	}
	if err := cambiarClave(strings.TrimSpace(args[1])); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	fmt.Println("Usuario guardado.")
	return 0
}

// ── Peticiones ──────────────────────────────────────────────────────────────

const maxCopiaComprimida = 8 << 20 // Los documentos mayores se comprimen en cada visita, para no ocupar memoria

// La última página comprimida. Sirve hasta que cambia el documento.
var copiaComprimida struct {
	sync.Mutex
	version string
	datos   []byte
}

func paginaComprimida(version string, partes [][]byte) ([]byte, error) {
	copiaComprimida.Lock()
	defer copiaComprimida.Unlock()
	if copiaComprimida.version == version {
		return copiaComprimida.datos, nil
	}
	var destino bytes.Buffer
	compresor := gzip.NewWriter(&destino)
	for _, parte := range partes {
		if _, err := compresor.Write(parte); err != nil {
			return nil, err
		}
	}
	if err := compresor.Close(); err != nil {
		return nil, err
	}
	copiaComprimida.version, copiaComprimida.datos = version, destino.Bytes()
	return copiaComprimida.datos, nil
}

func verDocumento(w http.ResponseWriter, r *http.Request) {
	html, err := leerDocumento()
	if err != nil {
		errorInterno(w, err)
		return
	}
	huellas, err := huellasScripts(html)
	if err != nil {
		errorInterno(w, err)
		return
	}
	cabecerasSeguridad(w)
	w.Header().Set("Content-Security-Policy", politica(huellas))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "Accept-Encoding")

	// La página lleva dentro la versión que se está viendo, para detectar cambios de otra pestaña
	inicio, resto := separarCabecera(html)
	revision := huella(html)
	marca := `<meta name="` + metaRevision + `" content="` + revision + `">`
	partes := [][]byte{inicio, []byte(marca), resto}

	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		for _, parte := range partes {
			w.Write(parte)
		}
		return
	}
	if len(html) <= maxCopiaComprimida {
		datos, err := paginaComprimida(revision, partes)
		if err != nil {
			errorInterno(w, err)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(datos)
		return
	}
	w.Header().Set("Content-Encoding", "gzip")
	compresor, _ := gzip.NewWriterLevel(w, gzip.BestSpeed)
	defer compresor.Close()
	for _, parte := range partes {
		compresor.Write(parte)
	}
}

// recibirAccion atiende lo que pide el editor. La acción viene en la cabecera X-NeoDoc-Accion.
func recibirAccion(w http.ResponseWriter, r *http.Request) {
	cabecerasSeguridad(w)
	https, permitido := origenPropio(r)
	if !permitido {
		responderError(w, http.StatusForbidden, "Origen no autorizado.")
		return
	}
	modo := leerSesion(r)
	accion := r.Header.Get("X-NeoDoc-Accion")
	if accion == "" {
		accion = "guardar"
	}

	switch accion {
	case "estado":
		enviarEstado(w, modo)
	case "editar":
		if autenticar(w, r, accion, modo != sinSesion) {
			if modo == sinSesion {
				emitirSesion(w, sesionTemporal, https)
			}
			w.WriteHeader(http.StatusNoContent)
		}
	case "activar":
		if autenticar(w, r, accion, modo == sesionAutomatica || modo == sesionRecordada) {
			emitirSesion(w, sesionAutomatica, https)
			w.WriteHeader(http.StatusNoContent)
		}
	case "desactivar":
		if modo == sesionAutomatica {
			emitirSesion(w, sesionRecordada, https)
		}
		w.WriteHeader(http.StatusNoContent)
	case "cerrar":
		emitirSesion(w, sinSesion, https)
		w.WriteHeader(http.StatusNoContent)
	case "subir-archivo", "traer-archivo", "limpiar-archivos", "historial", "guardar", "automatico":
		if modo == sinSesion || (accion == "automatico" && modo != sesionAutomatica) {
			responderError(w, http.StatusUnauthorized, "Inicia sesión para guardar los cambios.")
			return
		}
		if !autenticar(w, r, accion, true) {
			return
		}
		switch accion {
		case "subir-archivo":
			subirArchivo(w, r)
		case "traer-archivo":
			traerArchivo(w, r)
		case "limpiar-archivos":
			limpiarArchivos(w, r)
		case "historial":
			guardarHistorial(w, r)
		default:
			guardarDocumento(w, r)
		}
	default:
		responderError(w, http.StatusBadRequest, "Acción no disponible.")
	}
}

// origenPropio comprueba que la petición sale de la propia página de NeoDoc.
// También dice si el navegador usa HTTPS, aunque el HTTPS lo ponga un proxy.
func origenPropio(r *http.Request) (https, permitido bool) {
	if sitio := r.Header.Get("Sec-Fetch-Site"); sitio != "" && sitio != "same-origin" {
		return false, false
	}
	host := strings.ToLower(r.Host)
	switch r.Header.Get("Origin") {
	case "https://" + strings.TrimSuffix(host, ":443"):
		return true, true
	case "http://" + strings.TrimSuffix(host, ":80"):
		return false, r.TLS == nil
	}
	return false, false
}

// ── Respuestas ──────────────────────────────────────────────────────────────

func cabecerasSeguridad(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

func responderError(w http.ResponseWriter, estado int, mensaje string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(estado)
	fmt.Fprint(w, mensaje)
}

func errorInterno(w http.ResponseWriter, err error) {
	log.Print("Error: ", err)
	responderError(w, http.StatusInternalServerError, "No se pudo acceder a los archivos de NeoDoc. Comprueba que se puede escribir en las carpetas pagina y claves.")
}

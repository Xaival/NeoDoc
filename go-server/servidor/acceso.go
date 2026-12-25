package main

// Usuario, contraseña, sesiones y bloqueo por intentos fallidos

import (
	"bufio"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxFallos       = 3           // Fallos seguidos que bloquean una dirección
	ventanaFallos   = time.Minute // Tiempo en el que se cuentan esos fallos
	duracionBloqueo = time.Hour   // Lo que dura el bloqueo
)

// ── Usuario ─────────────────────────────────────────────────────────────────

type usuarioEdicion struct {
	Usuario string `json:"usuario"`
	Hash    string `json:"hash"`
}

// Se usa mientras no se cree otro, igual que en NeoDoc.php
func (u usuarioEdicion) deFabrica() bool { return u.Hash == "" }

func leerUsuario() (usuarioEdicion, error) {
	datos, err := os.ReadFile(rutaUsuario)
	if errors.Is(err, fs.ErrNotExist) {
		return usuarioEdicion{Usuario: "admin"}, nil
	}
	if err != nil {
		return usuarioEdicion{}, err
	}
	var u usuarioEdicion
	if err := json.Unmarshal(datos, &u); err != nil {
		return u, fmt.Errorf("%s no es válido: %w", rutaUsuario, err)
	}
	if u.Usuario == "" || u.Hash == "" {
		return u, fmt.Errorf("%s está incompleto", rutaUsuario)
	}
	return u, nil
}

func (u usuarioEdicion) coincide(usuario, clave string) bool {
	mismoUsuario := subtle.ConstantTimeCompare([]byte(u.Usuario), []byte(usuario)) == 1
	if u.deFabrica() {
		return mismoUsuario && clave == "admin"
	}
	// La contraseña se comprueba siempre, para no revelar si el usuario existe
	mismaClave := bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(clave)) == nil
	return mismoUsuario && mismaClave
}

func cambiarClave(usuario string) error {
	if usuario == "" || strings.Contains(usuario, ":") {
		return errors.New("el usuario no puede estar vacío ni llevar dos puntos")
	}
	fmt.Fprint(os.Stderr, "Contraseña (de 12 a 72 caracteres): ")
	clave, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	clave = strings.TrimRight(clave, "\r\n")
	if len(clave) < 12 || len(clave) > 72 {
		return errors.New("la contraseña debe tener de 12 a 72 caracteres")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	datos, err := json.MarshalIndent(usuarioEdicion{usuario, string(hash)}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(carpetaClaves, 0o750); err != nil {
		return err
	}
	return escribirArchivo(rutaUsuario, append(datos, '\n'))
}

// autenticar comprueba la contraseña o la sesión. Si no vale, responde con el error.
func autenticar(w http.ResponseWriter, r *http.Request, accion string, sesionValida bool) bool {
	ip, err := ipCliente(r)
	if err != nil {
		responderError(w, http.StatusBadRequest, "No se pudo identificar la conexión.")
		return false
	}
	espera, err := anotarAcceso(ip, nil)
	if err != nil {
		errorInterno(w, err)
		return false
	}
	if espera > 0 {
		responderBloqueo(w, espera)
		return false
	}

	cabecera := r.Header.Get("X-NeoDoc-Authorization")
	if cabecera == "" {
		cabecera = r.Header.Get("Authorization")
	}
	if cabecera == "" {
		if !sesionValida {
			responderError(w, http.StatusUnauthorized, "Usuario o contraseña incorrectos.")
		}
		return sesionValida
	}

	datos, err := leerUsuario()
	if err != nil {
		errorInterno(w, err)
		return false
	}
	usuario, clave, _ := (&http.Request{Header: http.Header{"Authorization": {cabecera}}}).BasicAuth()
	if datos.coincide(usuario, clave) {
		return true
	}

	espera, err = anotarAcceso(ip, &falloAcceso{Accion: accion, Navegador: limpiarTexto(r.UserAgent(), 240)})
	if err != nil {
		errorInterno(w, err)
		return false
	}
	if espera > 0 {
		responderBloqueo(w, espera)
		return false
	}
	responderError(w, http.StatusUnauthorized, "Usuario o contraseña incorrectos.")
	return false
}

func responderBloqueo(w http.ResponseWriter, espera time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(espera.Seconds())+1))
	responderError(w, http.StatusTooManyRequests, "Acceso bloqueado temporalmente por intentos fallidos.")
}

func limpiarTexto(s string, limite int) string {
	s = strings.Map(func(c rune) rune {
		if c < 0x20 || c == 0x7f {
			return -1
		}
		return c
	}, s)
	return strings.ToValidUTF8(s[:min(len(s), limite)], "")
}

// ipCliente devuelve la dirección de quien se conecta. Detrás de un proxy sería siempre
// la del proxy: con NEODOC_PROXY se confía en la dirección real que ese proxy envía.
func ipCliente(r *http.Request) (string, error) {
	texto, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", err
	}
	ip, err := netip.ParseAddr(texto)
	if err != nil {
		return "", err
	}
	ip = ip.Unmap()
	if red, err := netip.ParsePrefix(os.Getenv("NEODOC_PROXY")); err == nil && red.Contains(ip) {
		if real, err := netip.ParseAddr(r.Header.Get("X-Real-IP")); err == nil {
			ip = real.Unmap()
		}
	}
	return ip.WithZone("").String(), nil
}

// ── Intentos fallidos ───────────────────────────────────────────────────────

type falloAcceso struct {
	Hora      time.Time `json:"hora"`
	Accion    string    `json:"accion"`
	Navegador string    `json:"navegador"`
}

type registroAcceso struct {
	Fallos         []falloAcceso `json:"fallos"`
	BloqueadoHasta time.Time     `json:"bloqueadoHasta,omitzero"`
}

var cerrojoAccesos sync.Mutex

// anotarAcceso guarda el fallo, si lo hay, y devuelve cuánto queda de bloqueo.
// Para quitar todos los bloqueos basta con borrar claves/accesos.json.
func anotarAcceso(ip string, fallo *falloAcceso) (time.Duration, error) {
	cerrojoAccesos.Lock()
	defer cerrojoAccesos.Unlock()

	registro := map[string]registroAcceso{}
	datos, err := os.ReadFile(rutaAccesos)
	if err == nil {
		err = json.Unmarshal(datos, &registro)
	} else if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if err != nil {
		return 0, fmt.Errorf("no se pudo leer %s: %w", rutaAccesos, err)
	}

	ahora := time.Now().UTC().Truncate(time.Second)
	if fallo == nil {
		return max(0, registro[ip].BloqueadoHasta.Sub(ahora)), nil
	}

	// Lo que tiene más de una hora ya no cuenta
	for direccion, datos := range registro {
		if len(datos.Fallos) == 0 || (ahora.Sub(datos.Fallos[len(datos.Fallos)-1].Hora) > duracionBloqueo && !datos.BloqueadoHasta.After(ahora)) {
			delete(registro, direccion)
		}
	}

	entrada := registro[ip]
	fallo.Hora = ahora
	entrada.Fallos = append(entrada.Fallos, *fallo)
	entrada.Fallos = entrada.Fallos[max(0, len(entrada.Fallos)-maxFallos):]
	espera := max(0, entrada.BloqueadoHasta.Sub(ahora))
	if espera == 0 && len(entrada.Fallos) == maxFallos && ahora.Sub(entrada.Fallos[0].Hora) <= ventanaFallos {
		espera = duracionBloqueo
		entrada.BloqueadoHasta = ahora.Add(espera)
	}
	registro[ip] = entrada

	datos, err = json.MarshalIndent(registro, "", "  ")
	if err != nil {
		return 0, err
	}
	return espera, escribirArchivo(rutaAccesos, append(datos, '\n'))
}

// ── Sesiones ────────────────────────────────────────────────────────────────

// Tipos de sesión. La letra viaja en la cookie.
const (
	sinSesion        = ""
	sesionTemporal   = "h" // Hasta cerrar el navegador, 12 horas como máximo
	sesionAutomatica = "a" // 30 días, con guardado automático
	sesionRecordada  = "r" // 30 días, sin guardado automático
)

var (
	claveSesion  []byte // Firma las cookies
	nombreCookie string
)

func cargarClaveSesion() error {
	texto, err := os.ReadFile(rutaClaveSesion)
	if errors.Is(err, fs.ErrNotExist) {
		nueva := make([]byte, 32)
		rand.Read(nueva)
		texto = []byte(hex.EncodeToString(nueva) + "\n")
		err = escribirArchivo(rutaClaveSesion, texto)
	}
	if err != nil {
		return err
	}
	claveSesion, err = hex.DecodeString(strings.TrimSpace(string(texto)))
	if err != nil || len(claveSesion) != 32 {
		return fmt.Errorf("%s no es válido: bórralo y se creará otro", rutaClaveSesion)
	}
	// Nombre propio, para que dos NeoDoc en el mismo equipo no se mezclen
	resumen := sha256.Sum256(claveSesion)
	nombreCookie = "neodoc_" + hex.EncodeToString(resumen[:6])
	return nil
}

// firmar incluye el usuario y su contraseña: al cambiarlos se cierran las sesiones abiertas
func firmar(datos string, u usuarioEdicion) string {
	firma := hmac.New(sha256.New, claveSesion)
	fmt.Fprintf(firma, "%s\n%s\n%s", datos, u.Usuario, u.Hash)
	return hex.EncodeToString(firma.Sum(nil))
}

func leerSesion(r *http.Request) string {
	cookie, err := r.Cookie(nombreCookie)
	if err != nil {
		return sinSesion
	}
	partes := strings.Split(cookie.Value, ".")
	if len(partes) != 3 {
		return sinSesion
	}
	usuario, err := leerUsuario()
	if err != nil || !hmac.Equal([]byte(firmar(partes[0]+"."+partes[1], usuario)), []byte(partes[2])) {
		return sinSesion
	}
	caduca, err := strconv.ParseInt(partes[1], 10, 64)
	if err != nil || caduca <= time.Now().Unix() {
		return sinSesion
	}
	return partes[0]
}

func emitirSesion(w http.ResponseWriter, modo string, https bool) {
	cookie := &http.Cookie{
		Name:     nombreCookie,
		Path:     "/",
		Secure:   https,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	duracion := 30 * 24 * time.Hour
	switch modo {
	case sinSesion:
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		return
	case sesionTemporal:
		duracion = 12 * time.Hour
	default:
		cookie.MaxAge = int(duracion.Seconds())
	}
	usuario, err := leerUsuario()
	if err != nil {
		return
	}
	datos := modo + "." + strconv.FormatInt(time.Now().Add(duracion).Unix(), 10)
	cookie.Value = datos + "." + firmar(datos, usuario)
	http.SetCookie(w, cookie)
}

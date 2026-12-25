package main

// Al exportar, NeoDoc reúne en el .neodoc los archivos enlazados a otras webs. Muchas no dejan
// que el navegador los descargue desde otra página: entonces los descarga este programa.

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

var redesReservadas = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("2002::/16"),
}

// direccionPublica evita que un enlace sirva para llegar a otros equipos de la red
var direccionPublica = func(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, red := range redesReservadas {
		if red.Contains(ip) {
			return false
		}
	}
	return true
}

var descargador = &http.Client{
	Timeout: 2 * time.Minute,
	CheckRedirect: func(r *http.Request, anteriores []*http.Request) error {
		if len(anteriores) >= 5 {
			return errors.New("demasiadas redirecciones")
		}
		return nil
	},
	Transport: &http.Transport{
		// Se comprueba la dirección real de cada conexión, también tras una redirección
		DialContext: (&net.Dialer{
			Timeout: 15 * time.Second,
			ControlContext: func(_ context.Context, _, direccion string, _ syscall.RawConn) error {
				destino, err := netip.ParseAddrPort(direccion)
				if err != nil || !direccionPublica(destino.Addr()) {
					return errors.New("dirección no permitida")
				}
				return nil
			},
		}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       30 * time.Second,
	},
}

func traerArchivo(w http.ResponseWriter, r *http.Request) {
	peticion, err := http.NewRequestWithContext(r.Context(), "GET", r.Header.Get("X-NeoDoc-Url"), nil)
	if err != nil || (peticion.URL.Scheme != "http" && peticion.URL.Scheme != "https") || peticion.URL.Host == "" {
		responderError(w, http.StatusBadRequest, "Dirección no válida.")
		return
	}
	peticion.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NeoDoc)")
	peticion.Header.Set("Accept", "image/*,audio/*,video/*")
	respuesta, err := descargador.Do(peticion)
	if err != nil {
		responderError(w, http.StatusBadGateway, "No se pudo descargar el archivo.")
		return
	}
	defer respuesta.Body.Close()
	tipo := strings.ToLower(respuesta.Header.Get("Content-Type"))
	if respuesta.StatusCode != http.StatusOK || !esMultimedia(tipo) {
		responderError(w, http.StatusBadGateway, "La web no ha devuelto un archivo multimedia.")
		return
	}
	datos, err := io.ReadAll(io.LimitReader(respuesta.Body, maxDescarga+1))
	if err != nil {
		responderError(w, http.StatusBadGateway, "No se pudo descargar el archivo.")
		return
	}
	if len(datos) > maxDescarga {
		responderError(w, http.StatusRequestEntityTooLarge, "El archivo es demasiado grande.")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(datos)
}

const maxDescarga = 20 << 20 // 20 MiB

func esMultimedia(tipo string) bool {
	for _, inicio := range []string{"image/", "audio/", "video/", "application/octet-stream", "application/ogg"} {
		if strings.HasPrefix(tipo, inicio) {
			return true
		}
	}
	return false
}

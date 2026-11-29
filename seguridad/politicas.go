package seguridad

import (
	"net/http"
	"net/url"
	"strings"
)

// PoliticaCORS contiene los orígenes autorizados (CORS_ORIGENES).
type PoliticaCORS struct {
	origenes map[string]bool
}

// NuevaPoliticaCORS interpreta una lista separada por comas. Una lista
// vacía solo admite solicitudes del mismo origen.
func NuevaPoliticaCORS(lista string) *PoliticaCORS {
	politica := &PoliticaCORS{origenes: make(map[string]bool)}

	for _, origen := range strings.Split(lista, ",") {
		origen = strings.TrimRight(strings.TrimSpace(origen), "/")
		if origen != "" && origen != "*" {
			politica.origenes[strings.ToLower(origen)] = true
		}
	}

	return politica
}

// MismoOrigen indica si el origen tiene el mismo esquema y host que la solicitud.
func MismoOrigen(origen, host, esquema string) bool {
	u, err := url.Parse(origen)
	if err != nil || u.Host == "" {
		return false
	}

	return strings.EqualFold(u.Scheme, esquema) && strings.EqualFold(u.Host, host)
}

// EsquemaSolicitud devuelve "https" o "http". Detrás de nginx usa
// X-Forwarded-Proto, que el proxy sobrescribe; un navegador no puede fijar
// esa cabecera en un handshake WebSocket ni en una solicitud CORS simple.
func EsquemaSolicitud(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	if proto := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))); proto == "https" || proto == "http" {
		return proto
	}
	return "http"
}

// Permitido indica si un navegador en ese origen puede usar la API.
func (p *PoliticaCORS) Permitido(origen, host, esquema string) bool {
	if origen == "" {
		return true
	}

	if MismoOrigen(origen, host, esquema) {
		return true
	}

	return p != nil && p.origenes[strings.ToLower(strings.TrimRight(origen, "/"))]
}

// Middleware aplica la política CORS y responde las solicitudes previas.
func (p *PoliticaCORS) Middleware(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origen := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")

		esquema := EsquemaSolicitud(r)
		cruzado := origen != "" && !MismoOrigen(origen, r.Host, esquema)
		permitido := p.Permitido(origen, r.Host, esquema)

		if cruzado && permitido {
			w.Header().Set("Access-Control-Allow-Origin", origen)
		}

		esPrevia := r.Method == http.MethodOptions &&
			r.Header.Get("Access-Control-Request-Method") != ""

		if esPrevia {
			if !permitido {
				ResponderError(w, http.StatusForbidden, "Origen no autorizado")
				return
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		siguiente.ServeHTTP(w, r)
	})
}

// CSP de las respuestas JSON de la API: no se permite cargar nada.
const cspAPI = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'"

// CSP de la página Swagger UI, que carga sus recursos desde unpkg.
const cspDocs = "default-src 'none'; " +
	"script-src 'unsafe-inline' https://unpkg.com; " +
	"style-src 'unsafe-inline' https://unpkg.com; " +
	"img-src 'self' data: https://unpkg.com; " +
	"connect-src 'self'; frame-ancestors 'none'; base-uri 'none'"

// CabecerasSeguridad agrega cabeceras defensivas a todas las respuestas.
func CabecerasSeguridad(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")

		if r.URL.Path == "/docs" {
			h.Set("Content-Security-Policy", cspDocs)
		} else {
			h.Set("Content-Security-Policy", cspAPI)
			h.Set("Cache-Control", "no-store")
		}

		siguiente.ServeHTTP(w, r)
	})
}

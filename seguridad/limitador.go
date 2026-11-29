package seguridad

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Limitador aplica una ventana deslizante de intentos por clave (IP).
// Es seguro para uso concurrente.
type Limitador struct {
	mu       sync.Mutex
	maximo   int
	ventana  time.Duration
	intentos map[string][]time.Time
	ahora    func() time.Time
	llamadas int
}

// NuevoLimitador crea un limitador de maximo intentos por ventana.
func NuevoLimitador(maximo int, ventana time.Duration) *Limitador {
	return &Limitador{
		maximo:   maximo,
		ventana:  ventana,
		intentos: make(map[string][]time.Time),
		ahora:    time.Now,
	}
}

// Permitir registra un intento y devuelve false si se superó el límite.
func (l *Limitador) Permitir(clave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	ahora := l.ahora()
	limite := ahora.Add(-l.ventana)

	// Limpieza periódica de claves inactivas para acotar la memoria.
	l.llamadas++
	if l.llamadas%256 == 0 {
		for k, marcas := range l.intentos {
			if len(marcas) == 0 || !marcas[len(marcas)-1].After(limite) {
				delete(l.intentos, k)
			}
		}
	}

	marcas := l.intentos[clave]
	vigentes := marcas[:0]
	for _, marca := range marcas {
		if marca.After(limite) {
			vigentes = append(vigentes, marca)
		}
	}

	if len(vigentes) >= l.maximo {
		l.intentos[clave] = vigentes
		return false
	}

	l.intentos[clave] = append(vigentes, ahora)
	return true
}

// IPCliente obtiene la IP del cliente. Solo usa X-Real-IP (o el último salto
// de X-Forwarded-For) cuando la conexión viene del proxy confiable (nginx);
// así una conexión directa al puerto publicado no puede falsificar su IP.
func IPCliente(r *http.Request, proxy *ProxyConfiable) string {
	remota, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remota = r.RemoteAddr
	}

	if proxy.Confia(remota) {
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}

		if reenviado := r.Header.Get("X-Forwarded-For"); reenviado != "" {
			saltos := strings.Split(reenviado, ",")
			if ip := strings.TrimSpace(saltos[len(saltos)-1]); ip != "" {
				return ip
			}
		}
	}

	return remota
}

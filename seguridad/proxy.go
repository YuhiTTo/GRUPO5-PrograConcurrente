package seguridad

import (
	"net"
	"sync"
	"time"
)

// vigenciaResolucion es cada cuánto se vuelve a resolver el nombre del proxy;
// la IP de un contenedor puede cambiar si se recrea.
const vigenciaResolucion = 30 * time.Second

// ProxyConfiable identifica al proxy inverso propio por su nombre de host
// (por ejemplo el servicio "frontend" de Docker Compose).
type ProxyConfiable struct {
	host     string
	resolver func(string) ([]string, error)

	mu    sync.Mutex
	ips   map[string]bool
	vence time.Time
}

// NuevoProxyConfiable devuelve nil si host está vacío, lo que desactiva la
// confianza en cabeceras de proxy. resolver nil usa el DNS del sistema.
func NuevoProxyConfiable(host string, resolver func(string) ([]string, error)) *ProxyConfiable {
	if host == "" {
		return nil
	}
	if resolver == nil {
		resolver = net.LookupHost
	}
	return &ProxyConfiable{host: host, resolver: resolver}
}

// Confia indica si la IP remota pertenece al proxy confiable.
func (p *ProxyConfiable) Confia(ip string) bool {
	if p == nil || ip == "" {
		return false
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if time.Now().After(p.vence) {
		ips := make(map[string]bool)
		if direcciones, err := p.resolver(p.host); err == nil {
			for _, d := range direcciones {
				ips[d] = true
			}
		}
		p.ips = ips
		p.vence = time.Now().Add(vigenciaResolucion)
	}

	return p.ips[ip]
}

package main

import (
	"log"
	"net/http"
	"time"

	"grupo5-prograconcurrente/seguridad"
	"grupo5-prograconcurrente/tiemporeal"
)

// manejarWebSocket abre el canal de eventos en tiempo real. Los navegadores
// no pueden enviar cabeceras en el handshake, por eso el token llega en
// ?token=; también se acepta Authorization: Bearer.
func (s *Servidor) manejarWebSocket(w http.ResponseWriter, r *http.Request) {
	if !s.CORS.Permitido(r.Header.Get("Origin"), r.Host, seguridad.EsquemaSolicitud(r)) {
		responderError(w, http.StatusForbidden, "Origen no autorizado")
		return
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		token = seguridad.TokenBearer(r)
	}

	claims, err := s.Firmador.Verificar(token)
	if err != nil {
		responderError(w, http.StatusUnauthorized, "Token inválido o expirado")
		return
	}

	conn, err := tiemporeal.Aceptar(w, r)
	if err != nil {
		return
	}

	log.Printf("WebSocket abierto: %s (%s)", claims.Usuario, claims.Rol)
	s.hub.AtenderHasta(s.ctx, conn, claims.Rol, time.Unix(claims.Expira, 0))
	log.Printf("WebSocket cerrado: %s", claims.Usuario)
}

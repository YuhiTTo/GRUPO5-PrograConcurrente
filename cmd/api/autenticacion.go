package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"grupo5-prograconcurrente/seguridad"
)

type solicitudLogin struct {
	Usuario string `json:"usuario"`
	Clave   string `json:"clave"`
}

type respuestaLogin struct {
	Token   string `json:"token"`
	Usuario string `json:"usuario"`
	Rol     string `json:"rol"`
	Expira  string `json:"expira"`
}

// manejarLogin valida credenciales y emite un JWT. Se permiten 5 intentos
// por minuto e IP.
func (s *Servidor) manejarLogin(w http.ResponseWriter, r *http.Request) {
	ip := seguridad.IPCliente(r, s.ConfiarProxy)

	if !s.limitador.Permitir(ip) {
		log.Printf("Advertencia: límite de intentos de inicio de sesión superado para %s", ip)
		w.Header().Set("Retry-After", "60")
		responderError(w, http.StatusTooManyRequests, "Demasiados intentos. Espere un minuto e intente de nuevo")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)

	var entrada solicitudLogin
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&entrada); err != nil || entrada.Usuario == "" || entrada.Clave == "" {
		responderError(w, http.StatusBadRequest, "Se requieren usuario y clave")
		return
	}

	rol, ok := s.Credenciales.Autenticar(entrada.Usuario, entrada.Clave)
	if !ok {
		log.Printf("Advertencia: inicio de sesión rechazado desde %s", ip)
		responderError(w, http.StatusUnauthorized, "Usuario o clave incorrectos")
		return
	}

	token, expira, err := s.Firmador.Firmar(entrada.Usuario, rol)
	if err != nil {
		log.Printf("Error firmando token: %v", err)
		responderError(w, http.StatusInternalServerError, "No fue posible iniciar sesión")
		return
	}

	log.Printf("Inicio de sesión de %s (%s)", entrada.Usuario, rol)

	responderJSON(w, http.StatusOK, respuestaLogin{
		Token:   token,
		Usuario: entrada.Usuario,
		Rol:     rol,
		Expira:  expira.Format(time.RFC3339),
	})
}

// manejarYo devuelve los datos del token actual.
func (s *Servidor) manejarYo(w http.ResponseWriter, r *http.Request) {
	claims, _ := seguridad.ClaimsDesdeContexto(r.Context())

	responderJSON(w, http.StatusOK, map[string]string{
		"usuario": claims.Usuario,
		"rol":     claims.Rol,
		"expira":  time.Unix(claims.Expira, 0).UTC().Format(time.RFC3339),
	})
}

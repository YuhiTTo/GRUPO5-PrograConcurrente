// Package seguridad implementa la autenticación JWT (HS256), el control de
// roles, la limitación de intentos de inicio de sesión y las políticas
// CORS y de cabeceras de la API. Solo usa la biblioteca estándar.
package seguridad

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// LongitudMinimaSecreto es la longitud mínima del secreto HS256 en bytes.
const LongitudMinimaSecreto = 32

// Roles admitidos por la API.
const (
	RolAdmin    = "admin"
	RolAnalista = "analista"
)

var (
	ErrTokenInvalido = errors.New("token inválido")
	ErrTokenExpirado = errors.New("token expirado")
)

// Claims son los datos firmados dentro del token.
type Claims struct {
	Usuario string `json:"sub"`
	Rol     string `json:"rol"`
	Emitido int64  `json:"iat"`
	Expira  int64  `json:"exp"`
}

// Firmador emite y verifica tokens JWT HS256.
type Firmador struct {
	secreto  []byte
	duracion time.Duration
	ahora    func() time.Time
}

// cabeceraHS256 es la cabecera fija de todos los tokens emitidos.
var cabeceraHS256 = codificar([]byte(`{"alg":"HS256","typ":"JWT"}`))

func codificar(datos []byte) string {
	return base64.RawURLEncoding.EncodeToString(datos)
}

// NuevoFirmador valida el secreto y crea un firmador.
func NuevoFirmador(secreto string, duracion time.Duration) (*Firmador, error) {
	if len(secreto) < LongitudMinimaSecreto {
		return nil, fmt.Errorf(
			"JWT_SECRET debe tener al menos %d bytes",
			LongitudMinimaSecreto,
		)
	}

	if duracion <= 0 {
		return nil, fmt.Errorf("la duración del token debe ser positiva")
	}

	return &Firmador{
		secreto:  []byte(secreto),
		duracion: duracion,
		ahora:    time.Now,
	}, nil
}

func (f *Firmador) firma(contenido string) []byte {
	mac := hmac.New(sha256.New, f.secreto)
	mac.Write([]byte(contenido))
	return mac.Sum(nil)
}

// Firmar emite un token para el usuario y rol indicados.
func (f *Firmador) Firmar(usuario, rol string) (string, time.Time, error) {
	ahora := f.ahora()
	expira := ahora.Add(f.duracion)

	carga, err := json.Marshal(Claims{
		Usuario: usuario,
		Rol:     rol,
		Emitido: ahora.Unix(),
		Expira:  expira.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	contenido := cabeceraHS256 + "." + codificar(carga)
	token := contenido + "." + codificar(f.firma(contenido))

	return token, time.Unix(expira.Unix(), 0).UTC(), nil
}

// Verificar comprueba la firma, el algoritmo y la expiración del token.
func (f *Firmador) Verificar(token string) (Claims, error) {
	var claims Claims

	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		return claims, ErrTokenInvalido
	}

	// Solo se acepta la cabecera HS256 emitida por este servicio; así se
	// evita la confusión de algoritmos ("none", RS256, etc.).
	cabecera, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return claims, ErrTokenInvalido
	}

	var datosCabecera struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if json.Unmarshal(cabecera, &datosCabecera) != nil ||
		datosCabecera.Alg != "HS256" {
		return claims, ErrTokenInvalido
	}

	firmaRecibida, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil {
		return claims, ErrTokenInvalido
	}

	if !hmac.Equal(firmaRecibida, f.firma(partes[0]+"."+partes[1])) {
		return claims, ErrTokenInvalido
	}

	carga, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		return claims, ErrTokenInvalido
	}

	if err := json.Unmarshal(carga, &claims); err != nil {
		return Claims{}, ErrTokenInvalido
	}

	if claims.Usuario == "" || !RolValido(claims.Rol) || claims.Expira == 0 {
		return Claims{}, ErrTokenInvalido
	}

	if f.ahora().Unix() >= claims.Expira {
		return Claims{}, ErrTokenExpirado
	}

	return claims, nil
}

// RolValido indica si el rol es uno de los admitidos.
func RolValido(rol string) bool {
	return rol == RolAdmin || rol == RolAnalista
}

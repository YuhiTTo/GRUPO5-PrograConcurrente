package seguridad

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type claveContexto struct{}

// ResponderError escribe un error con el formato común {"error": "..."}.
func ResponderError(w http.ResponseWriter, estado int, mensaje string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
}

// ConClaims agrega los claims verificados al contexto.
func ConClaims(ctx context.Context, claims Claims) context.Context {
	return context.WithValue(ctx, claveContexto{}, claims)
}

// ClaimsDesdeContexto devuelve los claims guardados por RequerirToken.
func ClaimsDesdeContexto(ctx context.Context) (Claims, bool) {
	claims, ok := ctx.Value(claveContexto{}).(Claims)
	return claims, ok
}

// TokenBearer extrae el token de la cabecera Authorization.
func TokenBearer(r *http.Request) string {
	valor := r.Header.Get("Authorization")
	prefijo := "Bearer "

	if len(valor) <= len(prefijo) ||
		!strings.EqualFold(valor[:len(prefijo)], prefijo) {
		return ""
	}

	return strings.TrimSpace(valor[len(prefijo):])
}

// RequerirToken exige un token Bearer válido.
func RequerirToken(f *Firmador, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := TokenBearer(r)
		if token == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
			ResponderError(w, http.StatusUnauthorized, "Se requiere un token de acceso")
			return
		}

		claims, err := f.Verificar(token)
		if err != nil {
			mensaje := "Token inválido"
			if errors.Is(err, ErrTokenExpirado) {
				mensaje = "El token ha expirado"
			}

			w.Header().Set("WWW-Authenticate", `Bearer realm="api", error="invalid_token"`)
			ResponderError(w, http.StatusUnauthorized, mensaje)
			return
		}

		siguiente.ServeHTTP(w, r.WithContext(ConClaims(r.Context(), claims)))
	})
}

// RequerirRol exige que el token pertenezca al rol indicado. Debe
// ejecutarse después de RequerirToken.
func RequerirRol(rol string, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsDesdeContexto(r.Context())
		if !ok {
			ResponderError(w, http.StatusUnauthorized, "Se requiere un token de acceso")
			return
		}

		if claims.Rol != rol {
			ResponderError(w, http.StatusForbidden, "Permisos insuficientes para esta operación")
			return
		}

		siguiente.ServeHTTP(w, r)
	})
}

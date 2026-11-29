package seguridad

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strings"
)

type usuario struct {
	nombre [sha256.Size]byte
	clave  [sha256.Size]byte
	texto  string
	rol    string
}

// Credenciales contiene los usuarios configurados por variables de entorno.
type Credenciales struct {
	usuarios []usuario
}

// CargarCredenciales lee ADMIN_USUARIO/ADMIN_CLAVE y
// ANALISTA_USUARIO/ANALISTA_CLAVE. Cada par es opcional, pero debe estar
// completo y debe existir al menos uno.
func CargarCredenciales(obtener func(string) string) (*Credenciales, error) {
	pares := []struct {
		prefijo string
		rol     string
	}{
		{"ADMIN", RolAdmin},
		{"ANALISTA", RolAnalista},
	}

	credenciales := &Credenciales{}

	for _, par := range pares {
		nombre := strings.TrimSpace(obtener(par.prefijo + "_USUARIO"))
		clave := obtener(par.prefijo + "_CLAVE")

		if nombre == "" && clave == "" {
			continue
		}

		if nombre == "" || clave == "" {
			return nil, fmt.Errorf(
				"%s_USUARIO y %s_CLAVE deben definirse juntos",
				par.prefijo,
				par.prefijo,
			)
		}

		for _, existente := range credenciales.usuarios {
			if existente.texto == nombre {
				return nil, fmt.Errorf("usuario duplicado: %s", nombre)
			}
		}

		credenciales.usuarios = append(credenciales.usuarios, usuario{
			nombre: sha256.Sum256([]byte(nombre)),
			clave:  sha256.Sum256([]byte(clave)),
			texto:  nombre,
			rol:    par.rol,
		})
	}

	if len(credenciales.usuarios) == 0 {
		return nil, fmt.Errorf("no hay usuarios configurados")
	}

	return credenciales, nil
}

// Autenticar devuelve el rol del usuario si las credenciales coinciden.
// Compara resúmenes SHA-256 en tiempo constante y recorre todos los
// usuarios para no revelar cuál existe.
func (c *Credenciales) Autenticar(nombre, clave string) (string, bool) {
	if c == nil {
		return "", false
	}

	resumenNombre := sha256.Sum256([]byte(nombre))
	resumenClave := sha256.Sum256([]byte(clave))

	rol := ""
	coincide := 0

	for _, u := range c.usuarios {
		igualNombre := subtle.ConstantTimeCompare(resumenNombre[:], u.nombre[:])
		igualClave := subtle.ConstantTimeCompare(resumenClave[:], u.clave[:])

		if igualNombre&igualClave == 1 {
			rol = u.rol
			coincide = 1
		}
	}

	return rol, coincide == 1
}

package seguridad

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const secretoPrueba = "0123456789abcdef0123456789abcdef"

func nuevoFirmadorPrueba(t *testing.T, ahora time.Time) *Firmador {
	t.Helper()

	f, err := NuevoFirmador(secretoPrueba, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	f.ahora = func() time.Time { return ahora }
	return f
}

func TestNuevoFirmadorRechazaSecretoCorto(t *testing.T) {
	if _, err := NuevoFirmador("corto", time.Hour); err == nil {
		t.Fatal("se esperaba error con un secreto de menos de 32 bytes")
	}
	if _, err := NuevoFirmador(strings.Repeat("a", 31), time.Hour); err == nil {
		t.Fatal("31 bytes no debe aceptarse")
	}
	if _, err := NuevoFirmador(strings.Repeat("a", 32), time.Hour); err != nil {
		t.Fatalf("32 bytes debe aceptarse: %v", err)
	}
}

func TestFirmarYVerificar(t *testing.T) {
	ahora := time.Unix(1_800_000_000, 0)
	f := nuevoFirmadorPrueba(t, ahora)

	token, expira, err := f.Firmar("ana", RolAdmin)
	if err != nil {
		t.Fatal(err)
	}

	if !expira.Equal(ahora.Add(time.Hour)) {
		t.Fatalf("expiración incorrecta: %v", expira)
	}

	claims, err := f.Verificar(token)
	if err != nil {
		t.Fatal(err)
	}

	if claims.Usuario != "ana" || claims.Rol != RolAdmin ||
		claims.Emitido != ahora.Unix() || claims.Expira != expira.Unix() {
		t.Fatalf("claims incorrectos: %+v", claims)
	}
}

func TestVerificarRechazaTokenExpirado(t *testing.T) {
	ahora := time.Unix(1_800_000_000, 0)
	f := nuevoFirmadorPrueba(t, ahora)

	token, _, _ := f.Firmar("ana", RolAnalista)

	f.ahora = func() time.Time { return ahora.Add(time.Hour) }

	if _, err := f.Verificar(token); !errors.Is(err, ErrTokenExpirado) {
		t.Fatalf("se esperaba ErrTokenExpirado, se obtuvo %v", err)
	}
}

func TestVerificarRechazaManipulacion(t *testing.T) {
	ahora := time.Unix(1_800_000_000, 0)
	f := nuevoFirmadorPrueba(t, ahora)
	token, _, _ := f.Firmar("ana", RolAnalista)
	partes := strings.Split(token, ".")

	cargaAdmin := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"sub":"ana","rol":"admin","iat":1800000000,"exp":1800003600}`),
	)
	cabeceraNone := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"alg":"none","typ":"JWT"}`),
	)

	otro, _ := NuevoFirmador(strings.Repeat("z", 32), time.Hour)
	otro.ahora = f.ahora
	tokenOtro, _, _ := otro.Firmar("ana", RolAdmin)

	casos := map[string]string{
		"carga modificada":   partes[0] + "." + cargaAdmin + "." + partes[2],
		"algoritmo none":     cabeceraNone + "." + partes[1] + ".",
		"firma vacía":        partes[0] + "." + partes[1] + ".",
		"otro secreto":       tokenOtro,
		"formato incorrecto": "abc.def",
		"vacío":              "",
	}

	for nombre, manipulado := range casos {
		if _, err := f.Verificar(manipulado); !errors.Is(err, ErrTokenInvalido) {
			t.Errorf("%s: se esperaba ErrTokenInvalido, se obtuvo %v", nombre, err)
		}
	}
}

func TestCargarCredenciales(t *testing.T) {
	entorno := map[string]string{
		"ADMIN_USUARIO":    "admin",
		"ADMIN_CLAVE":      "clave-admin",
		"ANALISTA_USUARIO": "analista",
		"ANALISTA_CLAVE":   "clave-analista",
	}

	c, err := CargarCredenciales(func(k string) string { return entorno[k] })
	if err != nil {
		t.Fatal(err)
	}

	if rol, ok := c.Autenticar("admin", "clave-admin"); !ok || rol != RolAdmin {
		t.Fatalf("admin no autenticado: %q %v", rol, ok)
	}
	if rol, ok := c.Autenticar("analista", "clave-analista"); !ok || rol != RolAnalista {
		t.Fatalf("analista no autenticado: %q %v", rol, ok)
	}
	if _, ok := c.Autenticar("admin", "clave-analista"); ok {
		t.Fatal("clave cruzada aceptada")
	}
	if _, ok := c.Autenticar("nadie", ""); ok {
		t.Fatal("usuario inexistente aceptado")
	}

	if _, err := CargarCredenciales(func(string) string { return "" }); err == nil {
		t.Fatal("sin usuarios debe fallar")
	}

	incompleto := map[string]string{"ADMIN_USUARIO": "admin"}
	if _, err := CargarCredenciales(func(k string) string { return incompleto[k] }); err == nil {
		t.Fatal("par incompleto debe fallar")
	}
}

func TestMiddlewareTokenYRol(t *testing.T) {
	f := nuevoFirmadorPrueba(t, time.Now())
	tokenAdmin, _, _ := f.Firmar("a", RolAdmin)
	tokenAnalista, _, _ := f.Firmar("b", RolAnalista)

	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := ClaimsDesdeContexto(r.Context())
		w.Write([]byte(claims.Usuario))
	})

	soloAdmin := RequerirToken(f, RequerirRol(RolAdmin, final))

	casos := []struct {
		nombre   string
		cabecera string
		esperado int
	}{
		{"sin token", "", http.StatusUnauthorized},
		{"token basura", "Bearer x.y.z", http.StatusUnauthorized},
		{"analista", "Bearer " + tokenAnalista, http.StatusForbidden},
		{"admin", "Bearer " + tokenAdmin, http.StatusOK},
		{"admin minúsculas", "bearer " + tokenAdmin, http.StatusOK},
	}

	for _, caso := range casos {
		r := httptest.NewRequest(http.MethodGet, "/x", nil)
		if caso.cabecera != "" {
			r.Header.Set("Authorization", caso.cabecera)
		}
		w := httptest.NewRecorder()
		soloAdmin.ServeHTTP(w, r)

		if w.Code != caso.esperado {
			t.Errorf("%s: estado %d, esperado %d", caso.nombre, w.Code, caso.esperado)
		}
		if caso.esperado != http.StatusOK && !strings.Contains(w.Body.String(), `"error"`) {
			t.Errorf("%s: falta el cuerpo de error: %s", caso.nombre, w.Body.String())
		}
	}
}

func TestLimitadorVentanaDeslizante(t *testing.T) {
	ahora := time.Unix(0, 0)
	l := NuevoLimitador(5, time.Minute)
	l.ahora = func() time.Time { return ahora }

	for i := 0; i < 5; i++ {
		if !l.Permitir("1.1.1.1") {
			t.Fatalf("intento %d rechazado", i+1)
		}
	}

	if l.Permitir("1.1.1.1") {
		t.Fatal("el sexto intento debía rechazarse")
	}
	if !l.Permitir("2.2.2.2") {
		t.Fatal("otra IP no debe verse afectada")
	}

	ahora = ahora.Add(61 * time.Second)
	if !l.Permitir("1.1.1.1") {
		t.Fatal("tras la ventana se debe permitir de nuevo")
	}
}

func TestLimitadorConcurrente(t *testing.T) {
	l := NuevoLimitador(5, time.Minute)

	var wg sync.WaitGroup
	var mu sync.Mutex
	permitidos := 0

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Permitir("ip") {
				mu.Lock()
				permitidos++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if permitidos != 5 {
		t.Fatalf("se permitieron %d intentos, se esperaban 5", permitidos)
	}
}

func TestIPCliente(t *testing.T) {
	proxy := NuevoProxyConfiable("frontend", func(host string) ([]string, error) {
		return []string{"172.18.0.9"}, nil
	})

	desdeProxy := httptest.NewRequest(http.MethodGet, "/", nil)
	desdeProxy.RemoteAddr = "172.18.0.9:4321"
	desdeProxy.Header.Set("X-Real-IP", "8.8.8.8")

	if ip := IPCliente(desdeProxy, nil); ip != "172.18.0.9" {
		t.Fatalf("sin proxy configurado debe usar RemoteAddr: %s", ip)
	}
	if ip := IPCliente(desdeProxy, proxy); ip != "8.8.8.8" {
		t.Fatalf("desde el proxy confiable debe usar X-Real-IP: %s", ip)
	}

	// Una conexión directa (por ejemplo al puerto publicado 8080) no puede
	// falsificar su IP con la cabecera.
	directa := httptest.NewRequest(http.MethodGet, "/", nil)
	directa.RemoteAddr = "172.18.0.1:5555"
	directa.Header.Set("X-Real-IP", "10.9.9.1")
	if ip := IPCliente(directa, proxy); ip != "172.18.0.1" {
		t.Fatalf("una conexión que no viene del proxy no debe usar X-Real-IP: %s", ip)
	}
}

func TestProxyConfiableResuelveDeNuevoAlVencer(t *testing.T) {
	llamadas := 0
	proxy := NuevoProxyConfiable("frontend", func(string) ([]string, error) {
		llamadas++
		return []string{"172.18.0.9"}, nil
	})
	proxy.Confia("172.18.0.9")
	proxy.Confia("172.18.0.9")
	if llamadas != 1 {
		t.Fatalf("debe reutilizar la resolución vigente, llamadas=%d", llamadas)
	}
	proxy.vence = time.Time{}
	proxy.Confia("172.18.0.9")
	if llamadas != 2 {
		t.Fatalf("debe resolver de nuevo al vencer, llamadas=%d", llamadas)
	}
	if NuevoProxyConfiable("", nil) != nil {
		t.Fatal("sin host no debe existir proxy confiable")
	}
}

func TestMismoOrigenComparaEsquema(t *testing.T) {
	if !MismoOrigen("http://127.0.0.1:8081", "127.0.0.1:8081", "http") {
		t.Fatal("mismo esquema y host debe ser el mismo origen")
	}
	if MismoOrigen("https://127.0.0.1:8081", "127.0.0.1:8081", "http") {
		t.Fatal("un esquema distinto no es el mismo origen")
	}
}

func TestCORS(t *testing.T) {
	politica := NuevaPoliticaCORS("http://localhost:5173, https://app.ejemplo.pe/")
	siguiente := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := politica.Middleware(siguiente)

	casos := []struct {
		nombre      string
		metodo      string
		origen      string
		estado      int
		allowOrigin string
	}{
		{"origen permitido", http.MethodGet, "http://localhost:5173", 200, "http://localhost:5173"},
		{"origen con barra", http.MethodGet, "https://app.ejemplo.pe", 200, "https://app.ejemplo.pe"},
		{"origen no permitido", http.MethodGet, "http://malo.com", 200, ""},
		{"mismo origen", http.MethodGet, "http://api.local", 200, ""},
		{"previa permitida", http.MethodOptions, "http://localhost:5173", 204, "http://localhost:5173"},
		{"previa rechazada", http.MethodOptions, "http://malo.com", 403, ""},
	}

	for _, caso := range casos {
		r := httptest.NewRequest(caso.metodo, "http://api.local/api/v1/x", nil)
		r.Header.Set("Origin", caso.origen)
		if caso.metodo == http.MethodOptions {
			r.Header.Set("Access-Control-Request-Method", "POST")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		if w.Code != caso.estado {
			t.Errorf("%s: estado %d, esperado %d", caso.nombre, w.Code, caso.estado)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != caso.allowOrigin {
			t.Errorf("%s: Allow-Origin %q, esperado %q", caso.nombre, got, caso.allowOrigin)
		}
	}

	vacia := NuevaPoliticaCORS("")
	if vacia.Permitido("http://localhost:5173", "api.local", "http") {
		t.Fatal("una lista vacía solo admite el mismo origen")
	}
	if !vacia.Permitido("http://api.local", "api.local", "http") {
		t.Fatal("el mismo origen siempre se admite")
	}
}

func TestCabecerasSeguridad(t *testing.T) {
	h := CabecerasSeguridad(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	for _, ruta := range []string{"/health", "/docs"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, ruta, nil))

		if w.Header().Get("X-Content-Type-Options") != "nosniff" ||
			w.Header().Get("X-Frame-Options") != "DENY" ||
			w.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("%s: faltan cabeceras: %v", ruta, w.Header())
		}

		csp := w.Header().Get("Content-Security-Policy")
		if ruta == "/docs" && !strings.Contains(csp, "https://unpkg.com") {
			t.Fatalf("la CSP de /docs debe permitir Swagger UI: %s", csp)
		}
		if ruta == "/health" && !strings.HasPrefix(csp, "default-src 'none'") {
			t.Fatalf("CSP de API incorrecta: %s", csp)
		}
	}
}

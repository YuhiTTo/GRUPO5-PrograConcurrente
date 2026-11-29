package worker

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"grupo5-prograconcurrente/distribucion"
	"grupo5-prograconcurrente/modelocontrolado"
)

// En modo servicio el coordinador envía latidos entre trabajos y un
// JOB_START antes de cada trabajo. El worker debe ignorar los latidos y
// reiniciar el barajado para que dos trabajos iguales den el mismo
// gradiente.
func TestEjecutarTCPModoServicioLatidoYReinicioDeTrabajo(t *testing.T) {
	listener, err := distribucion.EscucharTCP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	resultado := make(chan error, 1)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			resultado <- err
			return
		}
		defer conn.Close()

		enviar := func(m distribucion.Mensaje) error {
			m.Version = distribucion.VersionProtocolo
			return distribucion.EnviarMensajeTCP(conn, m, 5*time.Second)
		}

		if _, err := distribucion.RecibirMensajeTCP(conn, 5*time.Second); err != nil {
			resultado <- err
			return
		}
		if err := enviar(distribucion.Mensaje{
			Tipo: distribucion.TipoRegistroOK, WorkerID: "worker-1", Aceptado: true,
		}); err != nil {
			resultado <- err
			return
		}

		trabajo := func(id string) ([]float64, error) {
			if err := enviar(distribucion.Mensaje{Tipo: distribucion.TipoLatido}); err != nil {
				return nil, err
			}
			if err := enviar(distribucion.Mensaje{Tipo: distribucion.TipoInicioTrabajo, JobID: id}); err != nil {
				return nil, err
			}
			for epoca := 1; epoca <= 2; epoca++ {
				if err := enviar(distribucion.Mensaje{
					Tipo:           distribucion.TipoEntrenar,
					JobID:          fmt.Sprintf("%s-e%d", id, epoca),
					Epoch:          epoca,
					Inicio:         0,
					Fin:            4,
					Pesos:          make([]float64, modelocontrolado.DimensionModelo),
					PesoPositivo:   2.0,
					UsaDescripcion: true,
				}); err != nil {
					return nil, err
				}
				if epoca == 2 {
					respuesta, err := distribucion.RecibirMensajeTCP(conn, 5*time.Second)
					if err != nil {
						return nil, err
					}
					if respuesta.Tipo != distribucion.TipoGradiente {
						return nil, fmt.Errorf("respuesta inesperada: %s %s", respuesta.Tipo, respuesta.Error)
					}
					return respuesta.Gradiente, nil
				}
				if _, err := distribucion.RecibirMensajeTCP(conn, 5*time.Second); err != nil {
					return nil, err
				}
			}
			return nil, nil
		}

		primero, err := trabajo("trabajo-1")
		if err != nil {
			resultado <- err
			return
		}
		segundo, err := trabajo("trabajo-2")
		if err != nil {
			resultado <- err
			return
		}
		if !reflect.DeepEqual(primero, segundo) {
			resultado <- fmt.Errorf("el segundo trabajo no reprodujo el barajado del primero")
			return
		}

		resultado <- enviar(distribucion.Mensaje{Tipo: distribucion.TipoDetener})
	}()

	// Datos con características distintas para que el orden importe.
	datosDistintos := make([]modelocontrolado.Ejemplo, 8)
	for i := range datosDistintos {
		datosDistintos[i] = modelocontrolado.Ejemplo{
			Metodo:    uint16(i + 1),
			Categoria: uint16(3 * i),
			Mes:       uint8(i % 12),
			Clase:     uint8(i % 3 % 2),
		}
	}

	procesador, err := NuevoProcesador("worker-1", datosDistintos)
	if err != nil {
		t.Fatal(err)
	}

	if err := EjecutarTCP(listener.Addr().String(), procesador); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-resultado:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("tiempo de espera agotado")
	}
}

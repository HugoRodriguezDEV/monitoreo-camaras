package dvr_test

import (
	"errors"
	"net"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/HugoRodriguezDEV/monitoreo-camaras/cmd/dvrfalso/simulador"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/config"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/dvr"
)

func TestEnvioConDVRFalso(t *testing.T) {
	for _, marca := range []string{"dahua", "hikvision"} {
		for _, caso := range []struct {
			nombre  string
			sinRTMP bool
		}{{"publica", false}, {"sin soporte", true}} {
			t.Run(marca+"/"+caso.nombre, func(t *testing.T) {
				configuradas := make(chan struct {
					canal int
					url   string
				}, 2)
				h := httptest.NewServer(simulador.Nuevo(simulador.Opciones{
					Marca: marca, Usuario: "admin", Password: "secreto", Canales: 4, SinRTMP: caso.sinRTMP,
					AlConfigurarRTMP: func(canal int, direccion string) {
						configuradas <- struct {
							canal int
							url   string
						}{canal, direccion}
					},
				}))
				defer h.Close()
				host, puerto, _ := net.SplitHostPort(strings.TrimPrefix(h.URL, "http://"))
				n, _ := strconv.Atoi(puerto)
				cliente, err := dvr.Nuevo(config.DVR{Marca: marca, Host: host, PuertoWeb: n, Usuario: "admin", Password: "secreto"})
				if err != nil {
					t.Fatal(err)
				}
				identidad, err := cliente.Identificar(t.Context())
				if err != nil || identidad.Nombre == "" || len(identidad.Canales) != 4 {
					t.Fatalf("identidad incompleta: %+v, %v", identidad, err)
				}
				direcciones := map[int]string{
					1: "rtmp://receptor:1935/centro/cam1?user=dvr&pass=clave",
					4: "rtmp://receptor:1935/centro/cam4?user=dvr&pass=clave",
				}
				err = dvr.ConfigurarEnvio(t.Context(), cliente, direcciones)
				if caso.sinRTMP {
					if err == nil || len(configuradas) != 0 || (marca == "hikvision" && !errors.Is(err, dvr.ErrNoSoportado)) {
						t.Fatal("el DVR sin RTMP aceptó el envío")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if len(configuradas) != len(direcciones) {
					t.Fatal("no se configuraron todos los canales")
				}
				for range direcciones {
					dato := <-configuradas
					if dato.url != direcciones[dato.canal] {
						t.Errorf("dirección incorrecta para el canal %d", dato.canal)
					}
				}
			})
		}
	}
}

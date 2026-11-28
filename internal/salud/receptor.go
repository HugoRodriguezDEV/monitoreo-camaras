package salud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/config"
)

var clienteReceptor = &http.Client{
	Timeout:       TiempoLimite,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// RutasRecibidas reúne las publicaciones listas de todas las páginas de MediaMTX.
func RutasRecibidas(ctx context.Context, r config.Receptor) (map[string]bool, error) {
	ctx, cancelar := context.WithTimeout(ctx, TiempoLimite)
	defer cancelar()
	rutas := make(map[string]bool)
	for pagina := 0; ; pagina++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			fmt.Sprintf("http://%s/v3/paths/list?page=%d", r.DireccionAPI(), pagina), nil)
		if err != nil {
			return nil, err
		}
		resp, err := clienteReceptor.Do(req)
		if err != nil {
			return nil, err
		}
		var datos struct {
			PageCount int
			Items     []struct {
				Name   string
				Ready  bool
				Source *struct{ Type string }
			}
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&datos)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("no se pudo consultar el receptor")
		}
		for _, item := range datos.Items {
			if item.Ready && item.Source != nil &&
				(item.Source.Type == "rtmpConn" || item.Source.Type == "rtmpsConn") {
				rutas[item.Name] = true
			}
		}
		if pagina+1 >= datos.PageCount {
			return rutas, nil
		}
	}
}

func CanalesRecibidos(s config.Sucursal, rutas map[string]bool) []int {
	canales := []int{}
	for _, cam := range s.Camaras {
		if rutas[config.RutaCamara(s.ID, cam.Canal)] {
			canales = append(canales, cam.Canal)
		}
	}
	return canales
}

func comprobarEnvio(s config.Sucursal, rutas map[string]bool, err error) error {
	if err != nil {
		return fmt.Errorf("No se pudo consultar el receptor")
	}
	if len(CanalesRecibidos(s, rutas)) == 0 {
		return fmt.Errorf("No está llegando video")
	}
	return nil
}

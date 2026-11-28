package marcas

import (
	"testing"

	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/config"
)

func TestURLSucursalEnvio(t *testing.T) {
	s := config.Sucursal{ID: "centro_1", DVR: config.DVR{Envio: true, Host: "192.0.2.2"}, ClaveEnvio: "secreta"}
	for _, hd := range []bool{false, true} {
		if got := URLSucursal(config.Receptor{RTSP: "127.0.0.1:8654"}, s, 12, hd); got != "rtsp://127.0.0.1:8654/centro_1/cam12" {
			t.Errorf("dirección del receptor incorrecta: %s", got)
		}
	}
}

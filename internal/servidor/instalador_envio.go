package servidor

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/config"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/dvr"
)

func (i *instaladorAPI) altaEnvio(w http.ResponseWriter, r *http.Request) {
	var datos altaEnvio
	if !leer(w, r, &datos) {
		return
	}
	var destino destinoEnvio
	if err := i.pedirCentral(r.Context(), i.destino(), http.MethodPost, "/api/vinculo/envios", datos, &destino); err != nil {
		var rechazo errorCentral
		if errors.As(err, &rechazo) && rechazo.codigo == 409 {
			fallo(w, 409, "La central aún no está preparada para este envío. Pide que activen el receptor de video en el VPS.")
			return
		}
		falloCentral(w, err)
		return
	}
	escribirJSON(w, destino)
}

func (i *instaladorAPI) configurarEnvio(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		DVR         config.DVR     `json:"dvr"`
		Direcciones map[int]string `json:"direcciones"`
	}
	if !leer(w, r, &datos) {
		return
	}
	cliente := i.clienteDVR(w, datos.DVR)
	if cliente == nil {
		return
	}
	if len(datos.Direcciones) == 0 || len(datos.Direcciones) > 256 {
		fallo(w, 400, "Indica las cámaras que enviarán video")
		return
	}
	for canal := range datos.Direcciones {
		if canal < 1 || canal > 65535 {
			fallo(w, 400, "El canal de la cámara no es válido")
			return
		}
	}
	err := dvr.ConfigurarEnvio(r.Context(), cliente, datos.Direcciones)
	escribirJSON(w, map[string]bool{"automatico": err == nil})
}

var idEnvio = regexp.MustCompile("^s_[a-f0-9]{24}$")

func (i *instaladorAPI) videoEnvio(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !idEnvio.MatchString(id) {
		fallo(w, 400, "La sucursal no es válida")
		return
	}
	var video struct {
		Canales []int `json:"canales"`
		Total   int   `json:"total"`
	}
	if err := i.pedirCentral(r.Context(), i.destino(), http.MethodGet, "/api/vinculo/envios/"+id+"/video", nil, &video); err != nil {
		falloCentral(w, err)
		return
	}
	escribirJSON(w, video)
}

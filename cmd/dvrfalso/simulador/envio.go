package simulador

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
)

var rutaRTMPHik = regexp.MustCompile(`^/ISAPI/Streaming/channels/(\d+)02/RTMPCfg(/capabilities)?$`)

func direccionRTMP(texto string) bool {
	u, err := url.Parse(texto)
	return err == nil && (u.Scheme == "rtmp" || u.Scheme == "rtmps") && u.Hostname() != "" && u.Path != ""
}

func (s servidor) envioHik(w http.ResponseWriter, r *http.Request, m []string) {
	canal, _ := strconv.Atoi(m[1])
	if s.SinRTMP || canal < 1 || canal > s.Canales {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/xml")
	if r.Method == http.MethodGet {
		fmt.Fprintf(w, "<RTMPCfg xmlns=\"http://www.isapi.org/ver20/XMLSchema\"><id>%d</id><enabled>false</enabled><url></url></RTMPCfg>", canal*100+2)
		return
	}
	var datos struct {
		XMLName struct{} `xml:"RTMPCfg"`
		ID      int      `xml:"id"`
		Enabled bool     `xml:"enabled"`
		URL     string   `xml:"url"`
	}
	if r.Method != http.MethodPut || m[2] != "" ||
		xml.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&datos) != nil ||
		datos.ID != canal*100+2 || !datos.Enabled || !direccionRTMP(datos.URL) {
		http.Error(w, "configuración RTMP inválida", http.StatusBadRequest)
		return
	}
	s.registrarEnvio(canal, datos.URL)
	fmt.Fprint(w, "<ResponseStatus><statusCode>1</statusCode></ResponseStatus>")
}

func (s servidor) envioDahua(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	for canal := 1; canal <= s.Canales; canal++ {
		prefijo := fmt.Sprintf("RTMP[%d].", canal-1)
		direccion := q.Get(prefijo + "CustomAddress")
		if !s.SinRTMP && q.Get(prefijo+"Enable") == "true" &&
			q.Get(prefijo+"StreamType") == "1" && q.Get(prefijo+"CustomEnable") == "true" && direccionRTMP(direccion) {
			s.registrarEnvio(canal, direccion)
			fmt.Fprint(w, "OK\r\n")
			return
		}
	}
	http.Error(w, "configuración RTMP inválida", http.StatusBadRequest)
}

func (s servidor) registrarEnvio(canal int, direccion string) {
	if s.AlConfigurarRTMP != nil {
		s.AlConfigurarRTMP(canal, direccion)
	}
}

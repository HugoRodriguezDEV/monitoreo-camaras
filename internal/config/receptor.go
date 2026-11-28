package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type Receptor struct {
	Publico string
	RTSP    string
	API     string
}

func (r Receptor) DireccionAPI() string {
	if r.API == "" {
		return "127.0.0.1:9997"
	}
	return r.API
}

func (r Receptor) validar() error {
	if r == (Receptor{}) {
		return nil
	}
	u, err := url.Parse(r.Publico)
	if err != nil || (u.Scheme != "rtmp" && u.Scheme != "rtmps") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Trim(u.Path, "/") != "" {
		return fmt.Errorf("receptor.publico: se requiere una dirección RTMP sin ruta ni credenciales")
	}
	for _, direccion := range []string{r.RTSP, r.DireccionAPI()} {
		host, puerto, err := net.SplitHostPort(direccion)
		n, _ := strconv.Atoi(puerto)
		if err != nil || host != "127.0.0.1" || n < 1 || n > 65535 {
			return fmt.Errorf("receptor: RTSP y API deben usar 127.0.0.1 con un puerto válido")
		}
	}
	return nil
}

func RutaCamara(id string, canal int) string {
	return fmt.Sprintf("%s/cam%d", id, canal)
}

func (r Receptor) URLPublicacion(id string, canal int, clave string) string {
	q := url.Values{"user": {"dvr"}, "pass": {clave}}
	return strings.TrimRight(r.Publico, "/") + "/" + RutaCamara(id, canal) + "?" + q.Encode()
}

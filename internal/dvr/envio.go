package dvr

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// ConfigurarEnvio deja al DVR publicando el flujo secundario de los canales indicados.
func ConfigurarEnvio(ctx context.Context, cliente Cliente, direcciones map[int]string) error {
	canales := make([]int, 0, len(direcciones))
	for canal := range direcciones {
		canales = append(canales, canal)
	}
	slices.Sort(canales)
	switch d := cliente.(type) {
	case dahua:
		return d.configurarEnvio(ctx, canales, direcciones)
	case hikvision:
		return d.configurarEnvio(ctx, canales, direcciones)
	default:
		return ErrNoSoportado
	}
}

func (d dahua) configurarEnvio(ctx context.Context, canales []int, direcciones map[int]string) error {
	const ruta = "/cgi-bin/configManager.cgi?"
	campos, err := d.leer(ctx, "configManager.cgi?action=getConfig&name=RTMP")
	if err != nil {
		if opcional(err) {
			return ErrNoSoportado
		}
		return err
	}
	cambios := url.Values{"action": {"setConfig"}}
	for _, canal := range canales {
		prefijo := fmt.Sprintf("RTMP[%d].", canal-1)
		if _, ok := campos["table."+prefijo+"Enable"]; !ok && len(canales) == 1 {
			prefijo = "RTMP."
		}
		campoURL := "CustomAddress"
		if _, ok := campos["table."+prefijo+campoURL]; !ok {
			campoURL = "URL"
		}
		for _, campo := range []string{"Enable", "StreamType", campoURL} {
			if _, ok := campos["table."+prefijo+campo]; !ok {
				return ErrNoSoportado
			}
		}
		cambios.Set(prefijo+"Enable", "true")
		cambios.Set(prefijo+"StreamType", "1")
		cambios.Set(prefijo+campoURL, direcciones[canal])
		if _, ok := campos["table."+prefijo+"CustomEnable"]; ok {
			cambios.Set(prefijo+"CustomEnable", "true")
		}
	}
	// Cada escritura cabe en una solicitud aunque el grabador tenga muchos canales.
	for _, canal := range canales {
		prefijo := fmt.Sprintf("RTMP[%d].", canal-1)
		if len(canales) == 1 && !cambios.Has(prefijo+"Enable") {
			prefijo = "RTMP."
		}
		q := url.Values{"action": {"setConfig"}}
		for k, v := range cambios {
			if strings.HasPrefix(k, prefijo) {
				q[k] = v
			}
		}
		b, err := d.pedir(ctx, "GET", ruta+q.Encode(), "", nil)
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(b)) != "OK" {
			return ErrNoSoportado
		}
	}
	return nil
}

type rtmpHik struct {
	XMLName   xml.Name `xml:"http://www.isapi.org/ver20/XMLSchema RTMPCfg"`
	Version   string   `xml:"version,attr"`
	ID        int      `xml:"id"`
	Enabled   bool     `xml:"enabled"`
	URL       string   `xml:"url"`
	PacketLen int      `xml:"packetLen,omitempty"`
}

func (h hikvision) configurarEnvio(ctx context.Context, canales []int, direcciones map[int]string) error {
	tipo := "application/xml"
	for _, canal := range canales {
		id := canal*100 + 2
		ruta := fmt.Sprintf("Streaming/channels/%d/RTMPCfg", id)
		var actual rtmpHik
		if err := h.leer(ctx, ruta, &actual); err != nil {
			if opcional(err) {
				return ErrNoSoportado
			}
			return err
		}
		actual.Version, actual.ID, actual.Enabled, actual.URL = "2.0", id, true, direcciones[canal]
		cuerpo, err := xml.Marshal(actual)
		if err != nil {
			return err
		}
		b, err := h.pedir(ctx, "PUT", "/ISAPI/"+ruta, tipo, cuerpo)
		if err != nil {
			return err
		}
		var estado struct {
			XMLName struct{} `xml:"ResponseStatus"`
			Codigo  *int     `xml:"statusCode"`
		}
		if err := leerXML(b, &estado); err != nil || estado.Codigo == nil || (*estado.Codigo != 0 && *estado.Codigo != 1) {
			return ErrNoSoportado
		}
	}
	return nil
}

package servidor

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/almacen"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/config"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/salud"
)

func (c *central) autenticarReceptor(w http.ResponseWriter, r *http.Request) {
	cfg, _ := c.a.Actual()
	remoto, _, _ := net.SplitHostPort(r.RemoteAddr)
	host, _, _ := net.SplitHostPort(r.Host)
	if cfg.Receptor.Publico == "" || remoto != "127.0.0.1" ||
		(host != "127.0.0.1" && r.Host != "127.0.0.1") || r.Header.Get("Origin") != "" ||
		r.Header.Get("Forwarded") != "" || r.Header.Get("X-Forwarded-For") != "" {
		fallo(w, 403, "Acceso reservado al receptor local")
		return
	}
	var datos struct {
		User, Password, IP, Action, Path, Protocol string
	}
	if !leer(w, r, &datos) {
		return
	}
	switch datos.Action {
	case "read", "api":
		if datos.IP == "127.0.0.1" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	case "publish":
		id, _, _ := strings.Cut(datos.Path, "/")
		i := almacen.Indice(cfg.Sucursales, id)
		if i >= 0 && datos.User == "dvr" && datos.Protocol == "rtmp" {
			s := cfg.Sucursales[i]
			if s.DVR.Envio && s.ClaveEnvio != "" &&
				subtle.ConstantTimeCompare([]byte(datos.Password), []byte(s.ClaveEnvio)) == 1 {
				for _, cam := range s.Camaras {
					if datos.Path == config.RutaCamara(id, cam.Canal) {
						w.WriteHeader(http.StatusNoContent)
						return
					}
				}
			}
		}
	}
	fallo(w, 403, "Acceso al video rechazado")
}

type altaEnvio struct {
	Solicitud string          `json:"solicitud"`
	Nombre    string          `json:"nombre"`
	Camaras   []config.Camara `json:"camaras"`
}

type destinoEnvio struct {
	ID          string         `json:"id"`
	Clave       string         `json:"clave"`
	Direcciones map[int]string `json:"direcciones"`
}

func (c *central) altaEnvio(w http.ResponseWriter, r *http.Request) {
	cfg, _ := c.a.Actual()
	if cfg.Receptor.Publico == "" {
		fallo(w, 409, "La central todavía no está preparada para recibir video")
		return
	}
	var datos altaEnvio
	if !leer(w, r, &datos) {
		return
	}
	if len(datos.Solicitud) < 24 || len(datos.Solicitud) > 128 || len(datos.Camaras) > 256 ||
		strings.TrimSpace(datos.Nombre) == "" {
		fallo(w, 400, "Revisa el nombre y las cámaras de la sucursal")
		return
	}
	// La misma solicitud de la misma laptop conserva el alta si se pierde la respuesta.
	id := "s_" + hashToken(r.Header.Get("Authorization") + "\x00" + datos.Solicitud)[:24]
	s := config.Sucursal{ID: id, Nombre: strings.TrimSpace(datos.Nombre), Camaras: datos.Camaras,
		DVR: config.DVR{Envio: true}, ClaveEnvio: secreto()}
	err := c.a.EditarSucursales(func(lista []config.Sucursal) ([]config.Sucursal, error) {
		if i := almacen.Indice(lista, id); i >= 0 {
			s = lista[i]
			if !s.DVR.Envio {
				return nil, almacen.ErrConflicto
			}
			return lista, nil
		}
		return append(lista, s), nil
	})
	if err != nil {
		falloAlmacen(w, err)
		return
	}
	destino := destinoEnvio{ID: id, Clave: s.ClaveEnvio, Direcciones: make(map[int]string)}
	for _, cam := range s.Camaras {
		destino.Direcciones[cam.Canal] = cfg.Receptor.URLPublicacion(id, cam.Canal, s.ClaveEnvio)
	}
	escribirJSON(w, destino)
}

func (c *central) videoSucursal(w http.ResponseWriter, r *http.Request) {
	cfg, _ := c.a.Actual()
	id := r.PathValue("id")
	i := almacen.Indice(cfg.Sucursales, id)
	if cfg.Receptor.Publico == "" || i < 0 || !cfg.Sucursales[i].DVR.Envio {
		fallo(w, 404, "No se encontró la sucursal que envía video")
		return
	}
	rutas, err := salud.RutasRecibidas(r.Context(), cfg.Receptor)
	if err != nil {
		fallo(w, 502, "No se pudo consultar si está llegando video")
		return
	}
	s := cfg.Sucursales[i]
	escribirJSON(w, map[string]any{"canales": salud.CanalesRecibidos(s, rutas), "total": len(s.Camaras)})
}

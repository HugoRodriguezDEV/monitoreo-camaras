package servidor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/almacen"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/config"
	"github.com/HugoRodriguezDEV/monitoreo-camaras/internal/salud"
)

func TestReceptorAutorizaPorSucursal(t *testing.T) {
	mediamtx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/paths/list" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("page") == "0" {
			fmt.Fprint(w, `{"pageCount":2,"items":[{"name":"centro/cam1","ready":true,"source":{"type":"rtspSession"}}]}`)
			return
		}
		fmt.Fprint(w, `{"pageCount":2,"items":[{"name":"centro/cam2","ready":true,"source":{"type":"rtmpConn"}},{"name":"norte/cam1","ready":false,"source":{"type":"rtmpConn"}}]}`)
	}))
	defer mediamtx.Close()
	cfg, err := config.Leer(strings.NewReader(`
receptor:
  publico: rtmp://receptor:1935
  rtsp: 127.0.0.1:8654
  api: ` + strings.TrimPrefix(mediamtx.URL, "http://") + `
sucursales:
  - id: centro
    dvr: {envio: true}
    clave_envio: clave-centro
    camaras: [{canal: 1}, {canal: 2}]
  - id: norte
    dvr: {envio: true}
    clave_envio: clave-norte
    camaras: [{canal: 1}]
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Datos = t.TempDir()
	a, err := almacen.Abrir(cfg)
	if err != nil {
		t.Fatal(err)
	}
	h := NuevaCentral(a, func() salud.Estado { return salud.Estado{} })
	p := &peticiones{t: t, h: h, ip: "127.0.0.1:2000"}
	casos := []struct {
		nombre, accion, ruta, password, ip string
		codigo                             int
	}{
		{"publica centro", "publish", "centro/cam1", "clave-centro", "192.0.2.2", 204},
		{"publica norte", "publish", "norte/cam1", "clave-norte", "192.0.2.2", 204},
		{"clave ajena", "publish", "norte/cam1", "clave-centro", "192.0.2.2", 403},
		{"canal ausente", "publish", "centro/cam11", "clave-centro", "192.0.2.2", 403},
		{"ruta ajena", "publish", "centro/norte/cam1", "clave-centro", "192.0.2.2", 403},
		{"clave vacía", "publish", "centro/cam1", "", "192.0.2.2", 403},
		{"lectura local", "read", "centro/cam1", "", "127.0.0.1", 204},
		{"lectura externa", "read", "centro/cam1", "", "192.0.2.2", 403},
		{"API local", "api", "", "", "127.0.0.1", 204},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := *p
			p.t = t
			datos, _ := json.Marshal(map[string]string{"action": c.accion, "path": c.ruta, "user": "dvr", "password": c.password, "ip": c.ip, "protocol": "rtmp"})
			p.pedir("POST", "/api/receptor/auth", string(datos), c.codigo)
		})
	}
	p.ip = "192.0.2.2:2000"
	p.pedir("POST", "/api/receptor/auth", `{"action":"read","ip":"127.0.0.1"}`, 403)
	p.ip = "127.0.0.1:2000"

	p.pedir("GET", "/api/vinculo/envios/centro/video", "", 401)
	p.cookie = p.pedir("POST", "/api/admin/configurar", `{"password":"`+claveAdmin+`"}`, 200).Result().Cookies()[0]
	if w := p.pedir("GET", "/api/admin/sucursales", "", 200); strings.Contains(w.Body.String(), "clave-centro") {
		t.Fatal("la clave de publicación apareció en el panel")
	}
	p.token = decodificar[map[string]string](t, p.pedir("POST", "/api/admin/vinculos", `{"nombre":"Laptop"}`, 200))["token"]
	w := p.pedir("GET", "/api/vinculo/envios/centro/video", "", 200)
	datos := decodificar[struct {
		Canales []int
		Total   int
	}](t, w)
	if datos.Total != 2 || len(datos.Canales) != 1 || datos.Canales[0] != 2 {
		t.Fatalf("estado de recepción incorrecto: %v", datos)
	}
	const alta = `{"solicitud":"solicitud-de-prueba-123456789","nombre":"Nueva","camaras":[{"canal":3}]}`
	primero := decodificar[destinoEnvio](t, p.pedir("POST", "/api/vinculo/envios", alta, 200))
	reintento := decodificar[destinoEnvio](t, p.pedir("POST", "/api/vinculo/envios", alta, 200))
	if primero.ID == "" || primero.Clave == "" || primero.Clave == "clave-centro" ||
		primero.ID != reintento.ID || primero.Clave != reintento.Clave ||
		!strings.Contains(primero.Direcciones[3], "/"+primero.ID+"/cam3?") {
		t.Fatal("el alta no generó un destino estable por sucursal")
	}
	guardado, err := almacen.Abrir(cfg)
	if err != nil {
		t.Fatal(err)
	}
	actual, _ := guardado.Actual()
	if len(actual.Sucursales) != 3 || actual.Sucursales[2].ClaveEnvio != primero.Clave {
		t.Fatal("la clave no quedó guardada con la sucursal")
	}
}

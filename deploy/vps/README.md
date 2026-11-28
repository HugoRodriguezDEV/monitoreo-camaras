# Recibir video de los DVR en el VPS

MediaMTX, el monitor central y go2rtc corren en el mismo VPS. Los DVR se conectan a MediaMTX desde sus sucursales. La laptop usa Tailscale para llegar al panel y la red de la sucursal para acceder al DVR.

1. Agrega este bloque a `monitor.yaml` y reinicia el monitor.

   ```yaml
   receptor:
     publico: rtmp://2.25.242.180:1935
     rtsp: 127.0.0.1:8654
   ```

2. Aplica los ajustes de [mediamtx.example.yml](mediamtx.example.yml) a `mediamtx.yml` y reinicia MediaMTX. Si el monitor escucha en otro puerto, cambia `authHTTPAddress`. Si tu versión de MediaMTX es anterior a MoQ, omite `moq: no`. La llamada de autenticación debe salir directamente a `127.0.0.1`, sin pasar por un proxy. Para que el monitor recargue las rutas al dar de alta sucursales, usa go2rtc supervisado por el monitor (`go2rtc.externo: false`). El puerto público para los DVR es TCP 1935. Mantén el panel accesible por Tailscale y RTSP y la API en la interfaz local.
3. En `/admin`, abre **Laptops autorizadas** y genera un código para cada laptop. En el instalador guarda una vez la dirección de la central en Tailscale y el código. En la sucursal pulsa **Buscar DVR**, elige el equipo y escribe su contraseña.
4. Comprueba que el asistente muestre cuántas cámaras están llegando. Si el modelo requiere configuración manual, copia la dirección que aparece para cada cámara y guárdala en el flujo secundario del DVR.

El monitor guarda la clave de publicación en `sucursales.json` junto con la sucursal. Cada dirección de envío lleva `user=dvr` y la clave en `pass`. Trata las direcciones completas y las copias del almacén como credenciales. RTMP viaja sin cifrar. Si todos los DVR admiten RTMPS, configura también TLS en MediaMTX y usa una dirección `rtmps://` en `receptor.publico`.

Para migrar las sucursales que ya publican con el usuario compartido, programa el cambio de las direcciones en sus DVR. En cuanto MediaMTX use el autenticador nuevo, los DVR con la clave anterior dejarán de poder iniciar publicaciones. Da de alta cada DVR con el asistente y, después de comprobar que llega el video en la nueva sucursal, elimina la ficha anterior del panel. Las sucursales que se conectan directamente a su DVR pueden conservar ese modo.

La API de MediaMTX se consulta en `127.0.0.1:9997/v3/paths/list`. Si cambias ese puerto, añade `api: 127.0.0.1:<puerto>` en el bloque `receptor` del monitor. La ruta `GET /api/admin/sucursales/{id}/video` devuelve los canales recibidos y el total configurado con una sesión del panel.

- [Autenticación y credenciales RTMP en MediaMTX](https://mediamtx.org/docs/features/authentication)
- [API de control de MediaMTX](https://mediamtx.org/docs/features/control-api)
- [Configuración RTMP por canal en Hikvision](https://open.hikvision.com/hardware/v2/08%E5%8D%8F%E8%AE%AE%E9%80%8F%E4%BC%A0/%E5%9F%BA%E7%A1%80%E8%A7%86%E9%A2%91.html)
- [Ajustes de RTMP en Dahua](https://materialfile.dahuasecurity.com/uploads/cpq/DOR/PUM0001818/202504/Dahua_Network_Camera_Web_3.0_Operation_Manual_V2.1.8.pdf)

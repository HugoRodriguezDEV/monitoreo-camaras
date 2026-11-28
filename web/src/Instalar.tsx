import { useEffect, useState, type FormEvent } from 'react'
import { api, dvrNuevo, instalador, solicitud, type Dvr, type Identificacion } from './api'
import { Advertencias, Marco, Mensajes } from './Formularios'
import InstalarDirecto from './InstalarDirecto'

type Central = { url: string; vinculado: boolean }
type Hallazgo = { ip: string; marca: string; modelo: string; probable: boolean; puertos: number[] }
type Barrido = { terminado: boolean; hallazgos: Hallazgo[]; error?: string }
type Envio = { id: string; direcciones: Record<number, string> }
type Video = { canales: number[]; total: number }

export default function Instalar() {
  const [directo, setDirecto] = useState(false)
  return directo ? <InstalarDirecto /> : <InstalarEnvio abrirDirecto={() => setDirecto(true)} />
}

function InstalarEnvio({ abrirDirecto }: { abrirDirecto: () => void }) {
  const [central, setCentral] = useState<Central>()
  const [url, setUrl] = useState('')
  const [token, setToken] = useState('')
  const [busqueda, setBusqueda] = useState('')
  const [barrido, setBarrido] = useState<Barrido>()
  const [dvr, setDvr] = useState<Dvr>()
  const [nombre, setNombre] = useState('')
  const [canalesManuales, setCanalesManuales] = useState(4)
  const [identificacion, setIdentificacion] = useState<Identificacion>()
  const [alta, setAlta] = useState('')
  const [envio, setEnvio] = useState<Envio>()
  const [manual, setManual] = useState(false)
  const [video, setVideo] = useState<Video>()
  const [espera, setEspera] = useState(0)
  const [demora, setDemora] = useState(false)
  const [copiado, setCopiado] = useState<number>()
  const [etapa, setEtapa] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    const control = new AbortController()
    void api<Central>(instalador + '/central', { signal: control.signal }).then(datos => {
      setCentral(datos)
      setUrl(datos.url)
    }).catch((e: Error) => { if (!control.signal.aborted) setError(e.message) })
    return () => control.abort()
  }, [])

  useEffect(() => {
    if (!busqueda) return
    const control = new AbortController()
    let siguiente: ReturnType<typeof setTimeout>
    async function consultar() {
      try {
        const avance = await api<Barrido>(instalador + '/buscar/' + busqueda, { signal: control.signal })
        if (control.signal.aborted) return
        setBarrido(avance)
        if (avance.terminado) {
          setBusqueda('')
          setError(avance.error ?? '')
        } else siguiente = setTimeout(consultar, 600)
      } catch (e) {
        if (control.signal.aborted) return
        setBusqueda('')
        setError((e as Error).message)
      }
    }
    void consultar()
    return () => { control.abort(); clearTimeout(siguiente) }
  }, [busqueda])

  const id = envio?.id
  useEffect(() => {
    if (!id || !espera) return
    const control = new AbortController()
    let siguiente: ReturnType<typeof setTimeout>
    const hasta = Date.now() + 90_000
    async function consultar() {
      try {
        const datos = await api<Video>(instalador + '/envios/' + id + '/video', { signal: control.signal })
        if (control.signal.aborted) return
        setVideo(datos)
        if (datos.total > 0 && datos.canales.length === datos.total) return
      } catch {
        if (control.signal.aborted) return
      }
      if (Date.now() >= hasta) setDemora(true)
      else siguiente = setTimeout(consultar, 2500)
    }
    void consultar()
    return () => { control.abort(); clearTimeout(siguiente) }
  }, [id, espera])

  async function ejecutar(mensaje: string, accion: () => Promise<void>) {
    setEtapa(mensaje)
    setError('')
    try { await accion() }
    catch (e) { setError((e as Error).message) }
    finally { setEtapa('') }
  }

  function buscar() {
    void ejecutar('Buscando DVR…', async () => {
      setBarrido(undefined)
      const datos = await api<{ id: string }>(instalador + '/buscar', solicitud('POST', { redes: [] }))
      setBusqueda(datos.id)
    })
  }

  function elegir(h?: Hallazgo) {
    const marca = h?.marca || (h ? 'onvif' : dvrNuevo.marca)
    const puertoWeb = marca === 'xmeye' ? (h?.puertos.includes(8899) ? 8899 : 0) : 0
    setDvr({ ...dvrNuevo, host: h?.ip ?? '', marca, puertoWeb })
    setNombre('')
    setIdentificacion(undefined)
    setAlta(Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, '0')).join(''))
    setError('')
  }

  function instalar(e: FormEvent) {
    e.preventDefault()
    if (!dvr) return
    void ejecutar('Comprobando el DVR…', async () => {
      const datos = identificacion ?? await api<Identificacion>(instalador + '/identificar?envio=1', solicitud('POST', dvr))
      setIdentificacion(datos)
      const detectadas = datos.identidad.canales ?? []
      if (!detectadas.length && !identificacion) return
      const camaras = detectadas.length
        ? detectadas.filter(c => c.conectado).map(({ canal, nombre }) => ({ canal, nombre, clave: true }))
        : Array.from({ length: canalesManuales }, (_, i) => ({ canal: i + 1, nombre: `Cámara ${i + 1}`, clave: true }))
      if (!camaras.length) throw new Error('El DVR no informa cámaras con señal. Revisa sus cables y vuelve a elegir el DVR.')
      setEtapa('Dando de alta la sucursal…')
      const destino = await api<Envio>(instalador + '/envios', solicitud('POST', {
        solicitud: alta, nombre: nombre.trim() || datos.identidad.nombre || datos.identidad.modelo || `Sucursal ${dvr.host}`, camaras,
      }))
      setEtapa('Preparando el envío de las cámaras…')
      try {
        const resultado = await api<{ automatico: boolean }>(instalador + '/envios/configurar', solicitud('POST', { dvr, direcciones: destino.direcciones }))
        setManual(!resultado.automatico)
      } catch {
        setManual(true)
      }
      setEnvio(destino)
      setDvr(undefined)
      setEspera(1)
    })
  }

  async function copiar(canal: number, direccion: string) {
    try {
      await navigator.clipboard.writeText(direccion)
      setCopiado(canal)
    } catch {
      setError('Selecciona la dirección y cópiala con Ctrl+C o ⌘C.')
    }
  }

  const completo = video && video.total > 0 && video.canales.length === video.total
  const probables = barrido?.hallazgos.filter(h => h.probable) ?? []
  return <Marco titulo="Asistente de instalación">
    <div className="pila asistente-envio">
      <Mensajes error={error} />
      {etapa && <p role="status">{etapa}</p>}
      {!central && !error && <p>Cargando…</p>}
      {central && !envio && !dvr && <>
        {central.vinculado && <section className="tarjeta pila">
          <h2>Busca tu DVR</h2>
          <p>Conecta la laptop al mismo WiFi que el DVR.</p>
          <button className="primario" onClick={buscar} disabled={!!etapa || !!busqueda}>Buscar DVR</button>
          {busqueda && <p role="status">Buscando equipos en la red…</p>}
          {barrido?.terminado && !probables.length && <p>No encontramos un DVR. Revisa el WiFi o agrega el equipo en Avanzado.</p>}
          {probables.map(h => <article className="hallazgo acciones" key={h.ip}>
            <div><h3>{h.marca || 'DVR'} {h.modelo}</h3><p>{h.ip}</p></div>
            <button className="al-final" onClick={() => elegir(h)}>Usar este DVR</button>
          </article>)}
        </section>}
        <details className="tarjeta" open={!central.vinculado || undefined}>
          <summary>{central.vinculado ? 'Avanzado' : 'Autoriza esta laptop por primera vez'}</summary>
          <form className="pila" onSubmit={e => {
            e.preventDefault()
            const ajustes = e.currentTarget.closest('details')
            void ejecutar('Comprobando el acceso…', async () => {
              setCentral(await api<Central>(instalador + '/central', solicitud('PUT', { url, token })))
              setToken('')
              ajustes?.removeAttribute('open')
            })
          }}>
            <p>Pide la dirección y el código en la sección «Laptops autorizadas» del panel.</p>
            <label>Dirección de la central<input type="url" required value={url} onChange={e => setUrl(e.target.value)} /></label>
            <label>Código de esta laptop<input type="password" required value={token} onChange={e => setToken(e.target.value)} /></label>
            <button disabled={!!etapa}>Guardar acceso</button>
          </form>
          <div className="acciones">
            {central.vinculado && <button onClick={() => elegir()}>Agregar el DVR a mano</button>}
            <button onClick={abrirDirecto}>Instalación directa o exportar archivo</button>
          </div>
        </details>
      </>}
      {dvr && !envio && <section className="tarjeta pila">
        <h2>Acceso al DVR</h2>
        <form className="pila" onSubmit={instalar}>
          <fieldset className="pila" disabled={!!etapa}>
            {!dvr.host && <p>Escribe la dirección del DVR en Avanzado.</p>}
            <label>Contraseña del DVR<input autoFocus required type="password" value={dvr.password} autoComplete="off"
              onChange={e => { setDvr({ ...dvr, password: e.target.value }); setIdentificacion(undefined) }} /></label>
            <details><summary>Usar otro usuario</summary>
              <label>Usuario del DVR<input required value={dvr.usuario} onChange={e => { setDvr({ ...dvr, usuario: e.target.value }); setIdentificacion(undefined) }} /></label>
            </details>
            <details open={!dvr.host || undefined}><summary>Avanzado</summary>
              <div className="pila">
                <label>Dirección del DVR<input value={dvr.host} required onChange={e => { setDvr({ ...dvr, host: e.target.value }); setIdentificacion(undefined) }} /></label>
                <label>Marca<select value={dvr.marca} onChange={e => { setDvr({ ...dvr, marca: e.target.value }); setIdentificacion(undefined) }}>
                  {['hikvision', 'dahua', 'onvif', 'xmeye', 'uniview', 'rtsp'].map(m => <option key={m}>{m}</option>)}
                </select></label>
                <label>Puerto de configuración<input type="number" min={0} max={65535} value={dvr.puertoWeb ?? 0}
                  onChange={e => { setDvr({ ...dvr, puertoWeb: Number(e.target.value) }); setIdentificacion(undefined) }} /></label>
                <label>Nombre de la sucursal (opcional)<input value={nombre} onChange={e => setNombre(e.target.value)} /></label>
              </div>
            </details>
            {identificacion && !identificacion.identidad.canales?.length && <label>El DVR no indicó sus canales. ¿Cuántas cámaras hay?
              <input type="number" min={1} max={256} required value={canalesManuales} onChange={e => setCanalesManuales(Number(e.target.value))} />
            </label>}
            <button className="primario">Preparar las cámaras</button>
            <button type="button" onClick={() => setDvr(undefined)}>Volver a la búsqueda</button>
          </fieldset>
        </form>
      </section>}
      {identificacion && <Advertencias datos={identificacion} envio />}
      {envio && <section className="tarjeta pila">
        <h2>{completo ? 'Listo, ya puedes irte' : 'Comprobando que llegue el video'}</h2>
        <p role="status">{completo ? '✓ ' : ''}{video ? `Llegó el video de ${video.canales.length} de ${video.total} cámaras` : 'Esperando el video de las cámaras…'}</p>
        {completo && <a href="/instalar">Instalar otra sucursal</a>}
        {!completo && demora && <>
          <p>Todavía faltan cámaras. Revisa que el DVR tenga conexión a Internet y vuelve a comprobar.</p>
          <button className="primario" onClick={() => { setDemora(false); setEspera(n => n + 1) }}>Volver a comprobar</button>
        </>}
        {!completo && <details open={manual || demora || undefined}>
          <summary>Configurar el envío a mano</summary>
          {manual && <p>Este DVR no permite enviar su video automáticamente. Puedes intentar configurarlo a mano si su menú ofrece esa opción.</p>}
          <p>En el menú de red del DVR, abre RTMP. Activa el envío, elige el flujo secundario y pega la dirección completa de cada cámara en el campo de dirección personalizada. Guarda los cambios.</p>
          {Object.entries(envio.direcciones).map(([n, direccion]) => <div className="pila" key={n}>
            <label>Cámara {n}<input readOnly value={direccion} onFocus={e => e.target.select()} /></label>
            <button onClick={() => void copiar(Number(n), direccion)}>{copiado === Number(n) ? 'Copiada' : 'Copiar dirección'}</button>
          </div>)}
        </details>}
      </section>}
    </div>
  </Marco>
}

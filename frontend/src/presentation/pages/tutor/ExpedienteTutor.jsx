import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  obtenerMiExpediente,
  presentarExpediente,
} from '../../../adapters/http/tutorApi.js';

const MAXIMO_ARCHIVO = 10 * 1024 * 1024;
const MAXIMO_DOCUMENTOS = 5;

function textoIntroduccion(sinExpediente, vencido) {
  if (sinExpediente) return 'Completa tu expediente y adjunta documentos PDF. Tu perfil no se publicará hasta que coordinación lo apruebe.';
  if (vencido) return 'Tu aprobación venció. Actualiza los datos y documentos si es necesario y vuelve a presentarlos.';
  return 'Puedes volver a presentar el expediente con los cambios indicados por coordinación.';
}

function etiquetaEnvio(enviando, puedeReenviar) {
  if (enviando) return 'Enviando…';
  return puedeReenviar ? 'Volver a presentar' : 'Enviar a revisión';
}

function estaVencido(expediente) {
  if (expediente?.estado !== 'aprobado' || !expediente.vence_en) return false;
  const vencimiento = new Date(expediente.vence_en);
  return !Number.isNaN(vencimiento.getTime()) && vencimiento.getTime() <= Date.now();
}

function fechaLegible(fecha) {
  return new Date(fecha).toLocaleDateString();
}

function formatearTamano(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export default function ExpedienteTutor() {
  const [expediente, setExpediente] = useState(null);
  const [sinExpediente, setSinExpediente] = useState(false);
  const [cargando, setCargando] = useState(true);
  const [enviando, setEnviando] = useState(false);
  const [error, setError] = useState('');
  const [camposError, setCamposError] = useState({});
  const [documentos, setDocumentos] = useState([]);
  const entradaDocumentos = useRef(null);

  async function cargar() {
    setCargando(true);
    setError('');
    try {
      setExpediente(await obtenerMiExpediente());
      setSinExpediente(false);
    } catch (fallo) {
      if (fallo.estado === 404) {
        setExpediente(null);
        setSinExpediente(true);
      } else {
        setError(fallo.message);
      }
    } finally {
      setCargando(false);
    }
  }

  useEffect(() => {
    void cargar();
  }, []);

  function limpiarErrorDocumentos() {
    setCamposError((actuales) => {
      if (!actuales.documentos) return actuales;
      const resto = { ...actuales };
      delete resto.documentos;
      return resto;
    });
  }

  function seleccionarDocumentos(evento) {
    const elegidos = Array.from(evento.target.files || []);
    evento.target.value = '';
    if (elegidos.length === 0) return;

    const siguientes = [...documentos, ...elegidos];
    if (siguientes.length > MAXIMO_DOCUMENTOS) {
      setCamposError((actuales) => ({
        ...actuales,
        documentos: `Puedes adjuntar como máximo ${MAXIMO_DOCUMENTOS} archivos PDF.`,
      }));
      return;
    }

    setDocumentos(siguientes);
    limpiarErrorDocumentos();
  }

  function quitarDocumento(indice) {
    setDocumentos((actuales) => actuales.filter((_, posicion) => posicion !== indice));
    limpiarErrorDocumentos();
  }

  async function enviar(evento) {
    evento.preventDefault();
    setError('');
    setCamposError({});

    if (documentos.length < 1 || documentos.length > MAXIMO_DOCUMENTOS) {
      setCamposError({ documentos: 'Adjunta entre 1 y 5 archivos PDF.' });
      return;
    }
    if (documentos.some((archivo) => archivo.size > MAXIMO_ARCHIVO)) {
      setCamposError({ documentos: 'Cada archivo debe pesar como máximo 10 MB.' });
      return;
    }
    const noEsPdf = documentos.find((archivo) => {
      const nombre = String(archivo.name || '').toLowerCase();
      return !nombre.endsWith('.pdf') || (archivo.type && archivo.type !== 'application/pdf');
    });
    if (noEsPdf) {
      setCamposError({ documentos: 'Solo se aceptan archivos PDF.' });
      return;
    }

    const formularioDOM = evento.currentTarget;
    const formulario = new FormData(formularioDOM);
    documentos.forEach((archivo) => formulario.append('documentos', archivo, archivo.name));

    setEnviando(true);
    try {
      setExpediente(await presentarExpediente(formulario));
      setSinExpediente(false);
      setDocumentos([]);
    } catch (fallo) {
      setError(fallo.message);
      setCamposError(fallo.campos || {});
    } finally {
      setEnviando(false);
    }
  }

  if (cargando) return <main><p role="status">Cargando expediente…</p></main>;

  const vencido = estaVencido(expediente);
  const estadoVisual = vencido ? 'vencido' : expediente?.estado;
  const mostrarFormulario = !expediente || expediente.estado === 'rechazado' || vencido;
  const puedeReenviar = Boolean(expediente) && (expediente.estado === 'rechazado' || vencido);
  const maximoAlcanzado = documentos.length >= MAXIMO_DOCUMENTOS;

  return (
    <main className="pagina-tutor">
      <h1>Mi expediente de tutor</h1>
      {error && <p className="error" role="alert">{error}</p>}
      {expediente && expediente.estado !== 'rechazado' && (
        <section aria-live="polite">
          <h2>Estado: {estadoVisual}</h2>
          {expediente.estado === 'pendiente' && <p>Coordinación revisará tu expediente antes de habilitar tu perfil.</p>}
          {expediente.estado === 'aprobado' && !vencido && (
            <p>Aprobado hasta {fechaLegible(expediente.vence_en)}.</p>
          )}
          {vencido && (
            <p>
              Tu expediente venció el {fechaLegible(expediente.vence_en)}. Vuelve a presentarlo para que
              coordinación lo revise nuevamente.
            </p>
          )}
          {expediente.motivo_rechazo && <p>Motivo: {expediente.motivo_rechazo}</p>}
          <h3>Documentos enviados</h3>
          <ul>
            {expediente.documentos.map((documento) => (
              <li key={documento.id}>
                <a href={`/api/tutor/documentos/${encodeURIComponent(documento.id)}`}>{documento.nombre}</a>
              </li>
            ))}
          </ul>
        </section>
      )}
      {expediente?.estado === 'rechazado' && (
        <p role="alert">Tu expediente fue rechazado. Motivo: {expediente.motivo_rechazo}</p>
      )}
      {mostrarFormulario && (
        <>
          <p>
            {textoIntroduccion(sinExpediente, vencido)}
          </p>
          <form onSubmit={enviar} encType="multipart/form-data">
            <label className="campo">
              Nombre de uso y breve presentación
              <textarea
                name="presentacion"
                required
                maxLength={500}
                rows={4}
                defaultValue={expediente?.presentacion ?? ''}
              />
              {camposError.presentacion && <small className="error">{camposError.presentacion}</small>}
            </label>
            <label className="campo">
              Cursos o temas que puedes enseñar
              <textarea
                name="cursos"
                required
                maxLength={500}
                rows={3}
                defaultValue={expediente?.cursos ?? ''}
              />
              {camposError.cursos && <small className="error">{camposError.cursos}</small>}
            </label>
            <label className="campo">
              Experiencia o formación relevante
              <textarea
                name="experiencia"
                required
                maxLength={2000}
                rows={4}
                defaultValue={expediente?.experiencia ?? ''}
              />
              {camposError.experiencia && <small className="error">{camposError.experiencia}</small>}
            </label>

            <div className="campo">
              <label htmlFor="expediente-documentos">
                Documentos de sustento (PDF, hasta 10 MB cada uno; máximo 5)
              </label>
              <input
                id="expediente-documentos"
                ref={entradaDocumentos}
                type="file"
                accept="application/pdf,.pdf"
                multiple
                className="entrada-archivos-oculta"
                onChange={seleccionarDocumentos}
              />
              <div className="selector-archivos">
                <button
                  type="button"
                  onClick={() => entradaDocumentos.current?.click()}
                  disabled={enviando || maximoAlcanzado}
                >
                  {documentos.length === 0 ? 'Seleccionar archivos PDF' : 'Añadir otro PDF'}
                </button>
                <small>{documentos.length} de {MAXIMO_DOCUMENTOS} archivos</small>
              </div>
              {documentos.length > 0 && (
                <ul className="lista-documentos">
                  {documentos.map((archivo, indice) => (
                    <li key={`${archivo.name}-${archivo.size}-${archivo.lastModified ?? ''}`}>
                      <span>
                        {archivo.name} <small>({formatearTamano(archivo.size)})</small>
                      </span>
                      <button
                        type="button"
                        className="quitar-documento"
                        onClick={() => quitarDocumento(indice)}
                        disabled={enviando}
                        aria-label={`Quitar ${archivo.name}`}
                      >
                        Quitar
                      </button>
                    </li>
                  ))}
                </ul>
              )}
              {camposError.documentos && <small className="error">{camposError.documentos}</small>}
            </div>

            <button type="submit" disabled={enviando}>
              {etiquetaEnvio(enviando, puedeReenviar)}
            </button>
          </form>
        </>
      )}
      <p><Link to="/">Volver al inicio</Link></p>
    </main>
  );
}

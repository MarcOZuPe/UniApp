import { useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import Campo from '../../components/Campo.jsx';
import { useFormulario } from '../../hooks/useFormulario.js';
import { solicitarRecuperacion } from '../../../application/acceso/recuperacion.js';
import { validarRecuperar } from '../../../domain/acceso/validadores.js';

const FORMULARIO_INICIAL = { email: '' };

export default function Recuperar() {
  const { formulario, actualizarCampo } = useFormulario(FORMULARIO_INICIAL);
  const [errorCorreo, setErrorCorreo] = useState('');
  const [mensajeConfirmacion, setMensajeConfirmacion] = useState('');
  const [enviando, setEnviando] = useState(false);
  const envioEnCurso = useRef(false);

  async function enviarSolicitud(evento) {
    evento.preventDefault();
    if (envioEnCurso.current) return;
    const erroresFormulario = validarRecuperar(formulario);
    setErrorCorreo(erroresFormulario.email || '');
    if (erroresFormulario.email) return;

    envioEnCurso.current = true;
    setEnviando(true);
    try {
      const respuestaSolicitud = await solicitarRecuperacion(formulario.email.trim());
      setMensajeConfirmacion(respuestaSolicitud.mensaje);
    } catch (errorSolicitud) {
      setErrorCorreo(errorSolicitud.message);
    } finally {
      envioEnCurso.current = false;
      setEnviando(false);
    }
  }

  return (
    <main>
      <h1>Recuperar contraseña</h1>
      {mensajeConfirmacion ? <p role="status">{mensajeConfirmacion}</p> : (
        <form onSubmit={enviarSolicitud} noValidate>
          <Campo
            etiqueta="Correo"
            type="email"
            autoComplete="email"
            value={formulario.email}
            onChange={actualizarCampo('email')}
            error={errorCorreo}
          />
          <button type="submit" disabled={enviando}>
            Enviar enlace
          </button>
        </form>
      )}
      <p><Link to="/ingreso">Volver a ingresar</Link></p>
    </main>
  );
}

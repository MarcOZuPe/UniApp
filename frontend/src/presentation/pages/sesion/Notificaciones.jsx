import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { obtenerNotificaciones } from '../../../adapters/http/notificacionesApi.js';
import '../../styles/i10.css';

export default function Notificaciones() {
  const [datos, setDatos] = useState([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState('');

  const cargar = useCallback(async () => {
    setCargando(true);
    setError('');
    try {
      setDatos(await obtenerNotificaciones());
    } catch {
      setError('No se pudieron cargar las notificaciones.');
    } finally {
      setCargando(false);
    }
  }, []);

  useEffect(() => {
    cargar();
  }, [cargar]);

  return (
    <main className="i10-notificaciones">
      <Link to="/">Volver al inicio</Link>
      <h1>Mis notificaciones</h1>
      <p>Confirmaciones y recordatorios de tus tutorías. Se muestran las últimas 100 notificaciones.</p>
      {cargando && <p role="status">Cargando notificaciones…</p>}
      {error && <p role="alert">{error}</p>}
      {error && <p><button type="button" onClick={cargar}>Reintentar</button></p>}
      {!cargando && !error && (datos.length === 0 ? <p>Aún no tienes notificaciones.</p> : (
        <ul>{datos.map(n => (
          <li key={n.id}><article>
            <h2>{n.asunto}</h2><p>{n.cuerpo}</p>
            <time dateTime={n.fecha}>{formatearFecha(n.fecha)} (Lima)</time>
          </article></li>
        ))}</ul>
      ))}
      <p><Link to="/agenda">Consultar mi agenda</Link></p>
    </main>
  );
}

function formatearFecha(valor) {
  const fecha = new Date(valor);
  if (Number.isNaN(fecha.getTime())) return 'fecha inválida';
  return new Intl.DateTimeFormat('es-PE', {
    timeZone: 'America/Lima',
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(fecha);
}

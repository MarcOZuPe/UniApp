import { api } from './apiAcceso.js';

function conPaginacion(ruta, { pagina, limite } = {}) {
  const parametros = [];
  if (pagina !== undefined && pagina !== null) parametros.push(`pagina=${encodeURIComponent(pagina)}`);
  if (limite !== undefined && limite !== null) parametros.push(`limite=${encodeURIComponent(limite)}`);
  return parametros.length ? `${ruta}?${parametros.join('&')}` : ruta;
}

export const listarTutoriasIncidentes = () => api.get('/api/incidentes/tutorias');

export const listarIncidentes = ({ pagina, limite } = {}) =>
  api.get(conPaginacion('/api/incidentes', { pagina, limite }));

export const crearIncidente = (formulario) => api.postFormulario('/api/incidentes', formulario);

export const revisarIncidente = (incidenteID, revision) =>
  api.post(`/api/incidentes/${encodeURIComponent(incidenteID)}/revision`, revision);

export const urlEvidencia = (incidenteID, evidenciaID) =>
  `/api/incidentes/${encodeURIComponent(incidenteID)}/evidencias/${encodeURIComponent(evidenciaID)}`;

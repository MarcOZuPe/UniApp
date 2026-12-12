import { api } from './apiAcceso.js';

function conPaginacion(ruta, { pagina, limite } = {}) {
  const parametros = [];
  if (pagina !== undefined && pagina !== null) parametros.push(`pagina=${encodeURIComponent(pagina)}`);
  if (limite !== undefined && limite !== null) parametros.push(`limite=${encodeURIComponent(limite)}`);
  return parametros.length ? `${ruta}?${parametros.join('&')}` : ruta;
}

// Reutilizamos el cliente HTTP autenticado de UniApp.
export async function obtenerAgenda({ pagina, limite } = {}) {
  const respuesta = await api.get(conPaginacion('/api/agenda', { pagina, limite }));
  return respuesta?.reservas ?? [];
}

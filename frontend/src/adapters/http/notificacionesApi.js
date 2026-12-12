import { api } from './apiAcceso.js';
export async function obtenerNotificaciones() {
  const datos = await api.get('/api/notificaciones');
  return datos?.notificaciones ?? [];
}

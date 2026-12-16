import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { almacenSesion } from '../../application/acceso/almacenSesion.js';
import {
  declararAsistencia,
  obtenerSesion,
  obtenerSesionPorReserva,
  registrarResultado,
  reportarAusencia,
} from './sesionApi.js';

const respuesta = (estado, cuerpo) => ({
  ok: estado >= 200 && estado < 300,
  status: estado,
  text: async () => JSON.stringify(cuerpo),
});

describe('adaptador de sesiones', () => {
  beforeEach(() => {
    almacenSesion.set({ usuario: { id: 'u-1', rol: 'escolar' }, cargando: false });
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve(respuesta(200, { ok: true }))));
  });

  afterEach(() => {
    almacenSesion.set({ usuario: null, cargando: false });
    vi.unstubAllGlobals();
  });

  it('expone las operaciones de sesión con sus rutas y métodos', async () => {
    await obtenerSesion('sesion/1');
    await obtenerSesionPorReserva('reserva/1');
    await declararAsistencia('sesion/1');
    await reportarAusencia('sesion/1');
    await registrarResultado('sesion/1', 'Resumen');

    const llamadas = globalThis.fetch.mock.calls;
    expect(llamadas[0][0]).toBe('/api/sesion/sesion%2F1');
    expect(llamadas[1][0]).toBe('/api/sesion/por-reserva/reserva%2F1');
    expect(llamadas[2][1].method).toBe('POST');
    expect(llamadas[3][0]).toBe('/api/sesion/sesion%2F1/ausencias');
    expect(llamadas[4][0]).toBe('/api/sesion/sesion%2F1/resultado');
    expect(llamadas[4][1].body).toContain('Resumen');
  });

  it('debe cerrar la sesión local cuando el backend responde 401', async () => {
    globalThis.fetch.mockResolvedValueOnce(
      respuesta(401, { codigo: 'no_autenticado', mensaje: 'Debes iniciar sesión.' }),
    );

    await expect(obtenerSesion('sesion-1')).rejects.toMatchObject({ estado: 401 });

    expect(almacenSesion.getState().usuario).toBeNull();
  });
});

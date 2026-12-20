import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

async function cargarServicio(modoDemo) {
  vi.resetModules();
  vi.stubEnv('VITE_OFERTA_MOCK', modoDemo ? 'true' : 'false');
  return import('./ofertaService.js');
}

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

describe('servicio de oferta en modo demostración', () => {
  it('consulta, agrega, elimina y cambia el cupo con validaciones', async () => {
    const { modoDemoOferta, ofertaService } = await cargarServicio(true);
    expect(modoDemoOferta).toBe(true);
    const inicial = await ofertaService.obtenerDisponibilidad();
    expect(inicial.slots).toHaveLength(3);

    await expect(ofertaService.agregarSlots({
      slots: [{ curso_id: 1, dia_semana: 1, inicio: '09:30', fin: '10:00' }],
    })).rejects.toMatchObject({ codigo: 'validacion' });
    await expect(ofertaService.agregarSlots({
      slots: [{ curso_id: 1, dia_semana: 1, inicio: '09:00', fin: '10:00' }],
    })).rejects.toMatchObject({ codigo: 'solapamiento' });

    await expect(ofertaService.cambiarCupo(420)).rejects.toMatchObject({ codigo: 'validacion' });
    expect(await ofertaService.cambiarCupo(240)).toEqual({ cupo_semanal_minutos: 240 });
    const creados = await ofertaService.agregarSlots({
      slots: [{ curso_id: 1, dia_semana: 2, inicio: '09:00', fin: '10:00' }],
    });
    expect(creados.slots).toHaveLength(1);
    const actualizada = await ofertaService.obtenerDisponibilidad();
    expect(actualizada.slots).toHaveLength(4);

    await expect(ofertaService.eliminarSlot(9999)).rejects.toMatchObject({ codigo: 'slot_no_encontrado' });
    expect(await ofertaService.eliminarSlot(creados.slots[0].id)).toBeNull();
    await expect(ofertaService.cambiarCupo(180)).rejects.toMatchObject({ codigo: 'reduccion_no_verificable' });
  });

  it('valida un horario nuevo contra solapamientos y cupo', async () => {
    const { validarNuevoSlot, diasSemana } = await cargarServicio(true);
    expect(diasSemana).toHaveLength(7);
    const slots = [{ id: 1, curso_id: 1, dia_semana: 1, inicio: '09:00', fin: '10:00' }];
    expect(validarNuevoSlot({ dia_semana: 1, inicio: '09:00', fin: '10:00' }, slots, 180)).toContain('curso');
    expect(validarNuevoSlot({ curso_id: 1, dia_semana: 1, inicio: '09:00', fin: '10:00' }, slots, 180)).toContain('solapa');
    expect(validarNuevoSlot({ curso_id: 1, dia_semana: 1, inicio: '09:00', fin: '10:00' }, [], 0)).toContain('cupo');
    expect(validarNuevoSlot({ curso_id: 1, dia_semana: 1, inicio: '09:00', fin: '11:00' }, [], 180)).toContain('60 minutos');
    expect(validarNuevoSlot({ curso_id: 1, dia_semana: 2, inicio: '09:00', fin: '10:00' }, [], 180)).toBe('');
  });
});

describe('servicio de oferta contra la API', () => {
  it('delega las operaciones en el cliente HTTP', async () => {
    const fetchSimulado = vi.fn(() => Promise.resolve({
      ok: true,
      status: 200,
      text: () => Promise.resolve(JSON.stringify({ slots: [] })),
    }));
    vi.stubGlobal('fetch', fetchSimulado);
    const { modoDemoOferta, ofertaService } = await cargarServicio(false);
    expect(modoDemoOferta).toBe(false);
    await ofertaService.obtenerDisponibilidad();
    await ofertaService.agregarSlots({ slots: [] });
    await ofertaService.eliminarSlot('id/1');
    await ofertaService.cambiarCupo(300);
    expect(fetchSimulado.mock.calls[0][0]).toBe('/api/oferta/slots');
    expect(fetchSimulado.mock.calls[1][1].method).toBe('POST');
    expect(fetchSimulado.mock.calls[2][0]).toBe('/api/oferta/slots/id%2F1');
    expect(fetchSimulado.mock.calls[2][1].method).toBe('DELETE');
    expect(fetchSimulado.mock.calls[3][0]).toBe('/api/oferta/cupo');
    expect(fetchSimulado.mock.calls[3][1].method).toBe('PUT');
  });
});

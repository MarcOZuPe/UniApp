import { describe, expect, it, vi } from 'vitest';

import { crearMinutosApi } from './minutosApi.js';

function clienteFalso() {
  return { get: vi.fn().mockResolvedValue({}), post: vi.fn().mockResolvedValue({}) };
}

describe('I17: rutas del adaptador de minutos', () => {
  it('usa las rutas de participante y codifica el ID de la sesion', async () => {
    const cliente = clienteFalso();
    const api = crearMinutosApi(cliente);

    await api.obtener('ses/1');
    await api.proponer('ses-1', 45);
    await api.disputar('ses-1', 'Duro menos.');
    await api.totalPropio();

    expect(cliente.get).toHaveBeenNthCalledWith(1, '/api/sesion/ses%2F1/minutos');
    expect(cliente.post).toHaveBeenNthCalledWith(1, '/api/sesion/ses-1/minutos', { minutos: 45 });
    expect(cliente.post).toHaveBeenNthCalledWith(2, '/api/sesion/ses-1/minutos/disputa', { motivo: 'Duro menos.' });
    expect(cliente.get).toHaveBeenNthCalledWith(2, '/api/minutos/total');
  });

  it('usa las rutas de coordinacion para revisar, ajustar y resolver', async () => {
    const cliente = clienteFalso();
    const api = crearMinutosApi(cliente);

    await api.pendientes();
    await api.aprobar('ses-1');
    await api.ajustar('ses-1', 40, 'Ajuste.');
    await api.resolver('ses-1', 30, 'Resuelto.');
    await api.auditoria('ses-1');

    expect(cliente.get).toHaveBeenNthCalledWith(1, '/api/minutos/pendientes');
    expect(cliente.post).toHaveBeenNthCalledWith(1, '/api/minutos/ses-1/aprobacion');
    expect(cliente.post).toHaveBeenNthCalledWith(2, '/api/minutos/ses-1/ajustes', { minutos: 40, motivo: 'Ajuste.' });
    expect(cliente.post).toHaveBeenNthCalledWith(3, '/api/minutos/ses-1/resolucion', { minutos: 30, motivo: 'Resuelto.' });
    expect(cliente.get).toHaveBeenNthCalledWith(2, '/api/minutos/ses-1/auditoria');
  });
});

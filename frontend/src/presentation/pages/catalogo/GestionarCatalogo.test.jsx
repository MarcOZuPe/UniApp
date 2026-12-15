// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';

import GestionarCatalogo from './GestionarCatalogo.jsx';
import {
  importarCatalogo,
  obtenerCursosPendientes,
  obtenerSolicitudesColegio,
  revisarCurso,
} from '../../../adapters/http/catalogoApi.js';

vi.mock('../../../adapters/http/catalogoApi.js', () => ({
  importarCatalogo: vi.fn(),
  obtenerCursosPendientes: vi.fn(),
  obtenerSolicitudesColegio: vi.fn(),
  revisarCurso: vi.fn(),
}));

const cursoPendiente = {
  id: 'curso-7',
  nombre: 'Álgebra',
  grado: '1.° de secundaria',
  estado: 'pendiente',
};

beforeEach(() => {
  vi.resetAllMocks();
  obtenerCursosPendientes.mockResolvedValue({ cursos: [cursoPendiente] });
  obtenerSolicitudesColegio.mockResolvedValue({ solicitudes: [] });
  revisarCurso.mockReturnValue(new Promise(() => {}));
  importarCatalogo.mockResolvedValue({});
});

afterEach(cleanup);

describe('F-25: doble decisión en catálogo', () => {
  it('no envía dos decisiones si se hace doble clic en Aprobar', async () => {
    render(
      <MemoryRouter>
        <GestionarCatalogo />
      </MemoryRouter>
    );

    const aprobar = await screen.findByRole('button', { name: 'Aprobar' });
    fireEvent.click(aprobar);
    fireEvent.click(aprobar);

    expect(revisarCurso).toHaveBeenCalledTimes(1);
  });
});

describe('gestión de catálogo', () => {
  it('muestra cursos pendientes y solicitudes', async () => {
    obtenerSolicitudesColegio.mockResolvedValue({
      solicitudes: [{ id: 'sol-1', nombre: 'Colegio Nuevo', distrito: 'Lima', solicitado_en: '2026-11-01T10:00:00Z' }],
    });
    render(
      <MemoryRouter>
        <GestionarCatalogo />
      </MemoryRouter>
    );
    expect(await screen.findByText(/1\.° de secundaria · Álgebra/)).toBeTruthy();
    expect(screen.getByText(/Colegio Nuevo/)).toBeTruthy();
  });

  it('importa cursos y colegios y permite quitar filas', async () => {
    importarCatalogo.mockResolvedValue({ fuente: 'Sintético: datos de demostración' });
    render(
      <MemoryRouter>
        <GestionarCatalogo />
      </MemoryRouter>
    );
    await screen.findByRole('button', { name: 'Aprobar' });
    fireEvent.change(screen.getByLabelText('Origen de los datos'), { target: { value: 'Datos de demostración' } });
    fireEvent.change(screen.getAllByLabelText('Nombre del curso')[0], { target: { value: ' Álgebra ' } });
    fireEvent.change(screen.getAllByLabelText('Grado')[0], { target: { value: ' 5to ' } });
    fireEvent.click(screen.getByRole('button', { name: 'Agregar otro curso' }));
    expect(screen.getAllByLabelText('Nombre del curso')).toHaveLength(2);
    fireEvent.click(screen.getByRole('button', { name: 'Quitar curso 2' }));
    fireEvent.change(screen.getAllByLabelText('Nombre del colegio')[0], { target: { value: ' Colegio ' } });
    fireEvent.change(screen.getAllByLabelText('Distrito')[0], { target: { value: ' Lima ' } });
    fireEvent.click(screen.getByRole('button', { name: 'Guardar catálogo' }));
    await waitFor(() => expect(importarCatalogo).toHaveBeenCalledWith({
      fuente: 'Datos de demostración',
      cursos: [{ nombre: 'Álgebra', grado: '5to' }],
      colegios: [{ nombre: 'Colegio', distrito: 'Lima' }],
    }));
    expect(await screen.findByText(/datos de demostración se guardaron/)).toBeTruthy();
  });

  it('rechaza un curso con motivo y muestra errores de carga', async () => {
    revisarCurso.mockResolvedValue({});
    render(
      <MemoryRouter>
        <GestionarCatalogo />
      </MemoryRouter>
    );
    const motivo = await screen.findByLabelText('Motivo del rechazo');
    expect(screen.getByRole('button', { name: 'Rechazar' }).disabled).toBe(true);
    fireEvent.change(motivo, { target: { value: 'Duplicado' } });
    fireEvent.click(screen.getByRole('button', { name: 'Rechazar' }));
    await waitFor(() => expect(revisarCurso).toHaveBeenCalledWith('curso-7', {
      estado: 'rechazado', motivo_rechazo: 'Duplicado',
    }));
  });

  it('muestra el error de importación', async () => {
    importarCatalogo.mockRejectedValueOnce(new Error('Importación rechazada.'));
    render(
      <MemoryRouter>
        <GestionarCatalogo />
      </MemoryRouter>
    );
    await screen.findByRole('button', { name: 'Aprobar' });
    fireEvent.change(screen.getByLabelText('Origen de los datos'), { target: { value: 'Padrón' } });
    fireEvent.change(screen.getAllByLabelText('Nombre del curso')[0], { target: { value: 'Álgebra' } });
    fireEvent.change(screen.getAllByLabelText('Grado')[0], { target: { value: '5to' } });
    fireEvent.change(screen.getAllByLabelText('Nombre del colegio')[0], { target: { value: 'Colegio' } });
    fireEvent.change(screen.getAllByLabelText('Distrito')[0], { target: { value: 'Lima' } });
    fireEvent.click(screen.getByRole('button', { name: 'Guardar catálogo' }));
    expect((await screen.findByRole('alert')).textContent).toContain('Importación rechazada.');
  });
});

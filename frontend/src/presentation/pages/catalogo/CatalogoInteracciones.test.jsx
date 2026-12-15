// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';

const sesion = vi.hoisted(() => ({ usuario: { rol: 'escolar', nombre_uso: 'Escolar' } }));
vi.mock('../../hooks/useSesion.js', () => ({ useSesion: () => sesion }));
vi.mock('../../../adapters/http/catalogoApi.js', () => ({
  obtenerCatalogo: vi.fn(),
  solicitarColegio: vi.fn(),
}));
vi.mock('../../../adapters/http/tutorApi.js', () => ({ obtenerPerfilesPublicos: vi.fn() }));

import { obtenerCatalogo, solicitarColegio } from '../../../adapters/http/catalogoApi.js';
import { obtenerPerfilesPublicos } from '../../../adapters/http/tutorApi.js';
import Catalogo from './Catalogo.jsx';

const catalogo = {
  fuente: 'Padrón oficial',
  importado_en: '2026-10-23T03:23:27.031195Z',
  cursos: [{ id: 'curso-1', grado: '1.° de secundaria', nombre: 'Álgebra' }],
  colegios: [{ nombre: 'Colegio Central', distrito: 'Lima' }],
};

function renderizar() {
  return render(
    <MemoryRouter>
      <Catalogo />
    </MemoryRouter>
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  sesion.usuario = { rol: 'escolar', nombre_uso: 'Escolar' };
  obtenerCatalogo.mockResolvedValue(catalogo);
  obtenerPerfilesPublicos.mockResolvedValue({
    perfiles: [{ tutor_id: 't-1', presentacion: 'Presentación', cursos: 'Álgebra', experiencia: 'Experiencia' }],
  });
  solicitarColegio.mockResolvedValue({});
});

afterEach(cleanup);

describe('Catálogo: perfiles y solicitudes de colegio', () => {
  it('muestra el origen real y los perfiles públicos', async () => {
    renderizar();
    expect(await screen.findByText(/Origen:/)).toBeTruthy();
    expect(screen.getByText('Presentación')).toBeTruthy();
    expect(screen.getByText(/Experiencia\/formación:/)).toBeTruthy();
  });

  it('envía una solicitud de colegio y muestra confirmación', async () => {
    renderizar();
    await screen.findByText(/Colegio Central/);
    fireEvent.change(screen.getByLabelText('Nombre del colegio'), { target: { value: 'Colegio Nuevo' } });
    fireEvent.change(screen.getByLabelText('Distrito'), { target: { value: 'San Isidro' } });
    fireEvent.click(screen.getByRole('button', { name: 'Solicitar incorporación' }));
    await waitFor(() => expect(solicitarColegio).toHaveBeenCalledWith({
      nombre: 'Colegio Nuevo', distrito: 'San Isidro',
    }));
    expect(await screen.findByText('La solicitud quedó registrada para revisión.')).toBeTruthy();
  });

  it('muestra errores y catálogo vacío o sin sesión', async () => {
    obtenerCatalogo.mockResolvedValueOnce({
      ...catalogo, fuente: 'SINTÉTICO: demo', cursos: [],
    });
    sesion.usuario = null;
    renderizar();
    expect(await screen.findByText(/Datos de demostración/)).toBeTruthy();
    expect(screen.getByText('Aún no hay cursos aprobados por coordinación.')).toBeTruthy();
    expect(screen.getByText(/Inicia sesión como escolar o apoderado/)).toBeTruthy();
  });

  it('muestra el error al enviar una solicitud', async () => {
    solicitarColegio.mockRejectedValueOnce(new Error('No se pudo registrar.'));
    obtenerPerfilesPublicos.mockResolvedValueOnce({ perfiles: [] });
    renderizar();
    await screen.findByText(/Colegio Central/);
    fireEvent.change(screen.getByLabelText('Nombre del colegio'), { target: { value: 'Colegio Nuevo' } });
    fireEvent.change(screen.getByLabelText('Distrito'), { target: { value: 'San Isidro' } });
    fireEvent.click(screen.getByRole('button', { name: 'Solicitar incorporación' }));
    expect((await screen.findByRole('alert')).textContent).toContain('No se pudo registrar.');
    expect(screen.getByText('No hay perfiles públicos disponibles.')).toBeTruthy();
  });
});

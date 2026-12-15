// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';

vi.mock('../../hooks/useSesion.js', () => ({ useSesion: vi.fn() }));
vi.mock('../../../adapters/http/sesionApi.js', () => ({
  obtenerSesion: vi.fn(),
  declararAsistencia: vi.fn(),
  reportarAusencia: vi.fn(),
  registrarResultado: vi.fn(),
}));
vi.mock('./SeccionMinutos.jsx', () => ({ default: () => null }));

import { useSesion } from '../../hooks/useSesion.js';
import {
  declararAsistencia,
  obtenerSesion,
  registrarResultado,
  reportarAusencia,
} from '../../../adapters/http/sesionApi.js';
import DetalleSesion from './DetalleSesion.jsx';

const sesionBase = {
  id: 'sesion-1',
  reserva_id: 'reserva-1',
  tutor_id: 'tutor-1',
  escolar_id: 'escolar-1',
  inicio: '2026-11-24T15:00:00Z',
  fin: '2026-11-24T16:00:00Z',
  asistencias: [],
  ausencias: [],
  plazos: {},
  resultado: null,
};

function renderizar() {
  return render(
    <MemoryRouter initialEntries={['/sesiones/sesion-1']}>
      <Routes>
        <Route path="/sesiones/:id" element={<DetalleSesion />} />
      </Routes>
    </MemoryRouter>
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  useSesion.mockReturnValue({ usuario: { id: 'escolar-1', rol: 'escolar' } });
  declararAsistencia.mockResolvedValue({ usuario_id: 'escolar-1' });
  reportarAusencia.mockResolvedValue({ usuario_id: 'escolar-1' });
  registrarResultado.mockResolvedValue({
    resumen: 'Se repasaron fracciones.',
    registrado_en: '2026-11-24T16:10:00Z',
  });
});

afterEach(cleanup);

describe('DetalleSesion: declaraciones y resultado', () => {
  it('declara la asistencia y actualiza la sesión', async () => {
    const actualizada = {
      ...sesionBase,
      asistencias: [{ usuario_id: 'escolar-1' }],
    };
    obtenerSesion.mockResolvedValueOnce(sesionBase).mockResolvedValueOnce(actualizada);
    renderizar();
    fireEvent.click(await screen.findByRole('button', { name: 'Declarar mi asistencia' }));

    await waitFor(() => expect(declararAsistencia).toHaveBeenCalledWith('sesion-1'));
    expect(await screen.findByText('Tu asistencia fue declarada correctamente.')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Asistencia ya declarada' })).toBeTruthy();
  });

  it('informa si la asistencia se guardó pero falló la recarga', async () => {
    obtenerSesion.mockResolvedValueOnce(sesionBase).mockRejectedValueOnce(new Error('recarga fallida'));
    renderizar();
    fireEvent.click(await screen.findByRole('button', { name: 'Declarar mi asistencia' }));
    expect((await screen.findByRole('alert')).textContent).toContain('no pudimos actualizar');
  });

  it('reporta ausencia y conserva el aviso aunque falle la recarga', async () => {
    obtenerSesion.mockResolvedValueOnce(sesionBase).mockRejectedValueOnce(new Error('recarga fallida'));
    renderizar();
    fireEvent.click(await screen.findByRole('button', { name: 'Reportar mi ausencia' }));
    await waitFor(() => expect(reportarAusencia).toHaveBeenCalledWith('sesion-1'));
    expect(await screen.findByText('Tu ausencia fue reportada correctamente.')).toBeTruthy();
    expect((await screen.findByRole('alert')).textContent).toContain('no pudimos actualizar');
  });

  it('muestra error cuando falla la declaración', async () => {
    obtenerSesion.mockResolvedValueOnce(sesionBase);
    declararAsistencia.mockRejectedValueOnce(new Error('No se pudo declarar.'));
    renderizar();
    fireEvent.click(await screen.findByRole('button', { name: 'Declarar mi asistencia' }));
    expect((await screen.findByRole('alert')).textContent).toContain('No se pudo declarar.');
  });

  it('permite al tutor registrar el resultado de la tutoría', async () => {
    useSesion.mockReturnValue({ usuario: { id: 'tutor-1', rol: 'tutor' } });
    obtenerSesion.mockResolvedValue(sesionBase);
    renderizar();
    const campo = await screen.findByLabelText('Resumen del resultado');
    fireEvent.change(campo, { target: { value: 'Se repasaron fracciones.' } });
    fireEvent.click(screen.getByRole('button', { name: 'Registrar resultado' }));

    await waitFor(() => expect(registrarResultado).toHaveBeenCalledWith('sesion-1', 'Se repasaron fracciones.'));
    expect(await screen.findByText('Se repasaron fracciones.')).toBeTruthy();
    expect(screen.getByText(/Resultado de la tutoría/)).toBeTruthy();
  });

  it('valida el resumen y muestra el error del servidor', async () => {
    useSesion.mockReturnValue({ usuario: { id: 'tutor-1', rol: 'tutor' } });
    obtenerSesion.mockResolvedValue(sesionBase);
    renderizar();
    const campo = await screen.findByLabelText('Resumen del resultado');
    fireEvent.change(campo, { target: { value: '   ' } });
    fireEvent.submit(campo.closest('form'));
    expect((await screen.findByRole('alert')).textContent).toContain('Escribe un resultado');

    registrarResultado.mockRejectedValueOnce(new Error('No se pudo guardar.'));
    fireEvent.change(campo, { target: { value: 'Resumen válido de la sesión.' } });
    fireEvent.click(screen.getByRole('button', { name: 'Registrar resultado' }));
    expect((await screen.findByRole('alert')).textContent).toContain('No se pudo guardar.');
  });
});

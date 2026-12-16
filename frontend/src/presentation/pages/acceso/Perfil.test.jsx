// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';

vi.mock('../../hooks/useSesion.js', () => ({ useSesion: vi.fn() }));
vi.mock('../../../application/acceso/perfil.js', () => ({ cambiarClavePerfil: vi.fn() }));
vi.mock('../../../application/acceso/sesion.js', () => ({ salir: vi.fn() }));

import { useSesion } from '../../hooks/useSesion.js';
import { cambiarClavePerfil } from '../../../application/acceso/perfil.js';
import { salir } from '../../../application/acceso/sesion.js';
import Perfil from './Perfil.jsx';

function renderizar() {
  return render(
    <MemoryRouter initialEntries={['/perfil']}>
      <Routes>
        <Route path="/perfil" element={<Perfil />} />
        <Route path="/ingreso" element={<p>Ingreso</p>} />
      </Routes>
    </MemoryRouter>
  );
}

function llenarFormulario() {
  fireEvent.change(screen.getByLabelText('Contraseña actual'), { target: { value: 'Actual-2026!' } });
  fireEvent.change(screen.getByLabelText('Nueva contraseña'), { target: { value: 'Nueva-Segura-2026!' } });
  fireEvent.change(screen.getByLabelText('Repite la nueva contraseña'), { target: { value: 'Nueva-Segura-2026!' } });
}

beforeEach(() => {
  vi.clearAllMocks();
  useSesion.mockReturnValue({
    usuario: {
      nombre_uso: 'Ana Pérez',
      email: 'ana@example.test',
      rol: 'escolar',
      facultad_nombre: 'Ingeniería',
      correo_confirmado: true,
    },
  });
  cambiarClavePerfil.mockResolvedValue({});
  salir.mockResolvedValue(undefined);
});

afterEach(cleanup);

describe('Mi perfil', () => {
  it('muestra los datos de la cuenta', () => {
    renderizar();
    expect(screen.getByText('Ana Pérez')).toBeTruthy();
    expect(screen.getByText('Ingeniería')).toBeTruthy();
    expect(screen.getByText('Sí')).toBeTruthy();
  });

  it('valida el formulario antes de enviar', () => {
    renderizar();
    fireEvent.click(screen.getByRole('button', { name: 'Cambiar contraseña' }));
    expect(screen.getByText('Ingresa tu contraseña actual')).toBeTruthy();
    expect(cambiarClavePerfil).not.toHaveBeenCalled();
  });

  it('cambia la contraseña, cierra sesión y navega al ingreso', async () => {
    salir.mockRejectedValueOnce(new Error('sin red'));
    renderizar();
    llenarFormulario();
    fireEvent.click(screen.getByRole('button', { name: 'Cambiar contraseña' }));

    await waitFor(() => expect(cambiarClavePerfil).toHaveBeenCalledWith({
      clave_actual: 'Actual-2026!',
      clave_nueva: 'Nueva-Segura-2026!',
    }));
    expect(salir).toHaveBeenCalledTimes(1);
    expect(await screen.findByText('Ingreso')).toBeTruthy();
  });

  it('muestra el error del servidor y los errores por campo', async () => {
    cambiarClavePerfil.mockRejectedValueOnce({
      message: 'No se pudo cambiar.',
      campos: { clave_actual: 'Contraseña incorrecta.' },
    });
    renderizar();
    llenarFormulario();
    fireEvent.click(screen.getByRole('button', { name: 'Cambiar contraseña' }));

    expect((await screen.findByRole('alert')).textContent).toContain('No se pudo cambiar.');
    expect(screen.getByText('Contraseña incorrecta.')).toBeTruthy();
  });
});

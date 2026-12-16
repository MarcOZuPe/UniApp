// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';

import Registro from './Registro.jsx';
import { reenviarConfirmacion } from '../../../application/acceso/confirmacion.js';
import { listarFacultades, registrar } from '../../../application/acceso/registro.js';

vi.mock('../../../application/acceso/registro.js', () => ({
  registrar: vi.fn(),
  listarFacultades: vi.fn(),
}));

vi.mock('../../../application/acceso/confirmacion.js', () => ({
  reenviarConfirmacion: vi.fn(),
}));

const CLAVE_VALIDA = 'Clave-Segura-2026!';

function completarFormulario() {
  fireEvent.change(screen.getByLabelText('Nombre de uso'), { target: { value: 'Escolar Prueba' } });
  fireEvent.change(screen.getByLabelText('Correo'), { target: { value: 'escolar@example.test' } });
  fireEvent.change(screen.getByLabelText('Contraseña'), { target: { value: CLAVE_VALIDA } });
  fireEvent.change(screen.getByLabelText('Repite la contraseña'), { target: { value: CLAVE_VALIDA } });
}

beforeEach(() => {
  vi.resetAllMocks();
  listarFacultades.mockResolvedValue({ facultades: [] });
  registrar.mockReturnValue(new Promise(() => {}));
});

afterEach(cleanup);

describe('F-25: doble envío en registro', () => {
  it('no debe enviar dos registros si se hace doble clic', () => {
    render(
      <MemoryRouter>
        <Registro />
      </MemoryRouter>
    );
    completarFormulario();

    const boton = screen.getByRole('button', { name: 'Crear cuenta' });
    fireEvent.click(boton);
    fireEvent.click(boton);

    expect(registrar).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('button', { name: 'Crear cuenta' }).disabled).toBe(true);
  });
});

describe('registro de cuentas', () => {
  it('muestra la pantalla de confirmación y permite reenviar el enlace', async () => {
    registrar.mockResolvedValueOnce({});
    reenviarConfirmacion
      .mockResolvedValueOnce({ mensaje: 'Correo reenviado.' })
      .mockRejectedValueOnce(new Error('No se pudo reenviar.'));
    render(
      <MemoryRouter>
        <Registro />
      </MemoryRouter>
    );
    completarFormulario();
    fireEvent.click(screen.getByRole('button', { name: 'Crear cuenta' }));
    expect(await screen.findByRole('heading', { name: 'Revisa tu correo' })).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Reenviar enlace' }));
    expect(await screen.findByText('Correo reenviado.')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Reenviar enlace' }));
    expect(await screen.findByText('No se pudo reenviar.')).toBeTruthy();
    expect(reenviarConfirmacion).toHaveBeenCalledWith('escolar@example.test');
  });

  it('muestra errores del servidor y de carga de facultades para tutor', async () => {
    listarFacultades.mockRejectedValueOnce(new Error('Facultades caídas.'));
    registrar.mockRejectedValueOnce({ message: 'Registro rechazado.', campos: { email: 'Correo ocupado' } });
    render(
      <MemoryRouter>
        <Registro />
      </MemoryRouter>
    );
    fireEvent.change(screen.getByLabelText('Soy'), { target: { value: 'tutor' } });
    await screen.findByLabelText('Facultad');
    expect(await screen.findByText(/Facultades caídas/)).toBeTruthy();
    fireEvent.change(screen.getByLabelText('Soy'), { target: { value: 'escolar' } });
    fireEvent.change(screen.getByLabelText('Nombre de uso'), { target: { value: 'Escolar Prueba' } });
    fireEvent.change(screen.getByLabelText('Correo'), { target: { value: 'escolar@example.test' } });
    fireEvent.change(screen.getByLabelText('Contraseña'), { target: { value: CLAVE_VALIDA } });
    fireEvent.change(screen.getByLabelText('Repite la contraseña'), { target: { value: CLAVE_VALIDA } });
    fireEvent.click(screen.getByRole('button', { name: 'Crear cuenta' }));
    await waitFor(() => expect(registrar).toHaveBeenCalled());
    expect(await screen.findByText('Registro rechazado.')).toBeTruthy();
  });
});

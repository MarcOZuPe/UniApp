// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';

vi.mock('../application/acceso/sesion.js', () => ({ cargarSesion: vi.fn() }));

import { cargarSesion } from '../application/acceso/sesion.js';
import App from './App.jsx';

beforeEach(() => {
  vi.clearAllMocks();
  cargarSesion.mockResolvedValue(undefined);
});

afterEach(cleanup);

describe('App', () => {
  it('carga la sesión al arrancar y muestra la pantalla de ingreso', async () => {
    window.history.pushState({}, '', '/ingreso');
    render(<App />);

    expect(await screen.findByRole('heading', { name: 'Ingresar' })).toBeTruthy();
    expect(cargarSesion).toHaveBeenCalledTimes(1);
    expect(screen.getByText(/Tutorías solidarias/)).toBeTruthy();
  });

  it('redirige rutas desconocidas al inicio', async () => {
    window.history.pushState({}, '', '/ruta-desconocida');
    render(<App />);

    await expect(screen.findByRole('heading', { name: 'Ingresar' })).rejects.toBeTruthy();
    expect(window.location.pathname).toBe('/');
  });
});

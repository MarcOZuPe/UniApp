// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';

import FormularioReserva from './FormularioReserva.jsx';
import {
  crearReserva,
  listarSlots,
  obtenerAutorizacionReserva,
  subirAdjunto,
  urlAdjunto,
} from '../../../adapters/http/reservaApi.js';

vi.mock('../../../adapters/http/reservaApi.js', () => ({
  obtenerAutorizacionReserva: vi.fn(),
  listarSlots: vi.fn(),
  crearReserva: vi.fn(),
  subirAdjunto: vi.fn(),
  urlAdjunto: vi.fn(),
}));

const slot = {
  id: 'slot-1',
  curso: 'Álgebra',
  inicio_lima: '2026-11-24 10:00',
  disponible: true,
};

const reservaCreada = {
  id: 'reserva-1',
  curso: 'Álgebra',
  tutor_nombre: 'Tutor Uno',
  inicio_lima: '2026-11-24 10:00',
  tema: 'Repaso de factorización',
  grado: '5to de secundaria',
};

function renderizar() {
  return render(
    <MemoryRouter>
      <FormularioReserva />
    </MemoryRouter>
  );
}

function completarFormulario() {
  fireEvent.change(screen.getByLabelText('Horario'), { target: { value: 'slot-1' } });
  fireEvent.change(screen.getByLabelText('Tema'), {
    target: { value: 'Repaso de factorización' },
  });
  fireEvent.change(screen.getByLabelText('Objetivo'), {
    target: { value: 'Resolver ejercicios de factorización de trinomios sin ayuda del tutor.' },
  });
  fireEvent.change(screen.getByLabelText('Grado'), { target: { value: '5to de secundaria' } });
}

beforeEach(() => {
  vi.resetAllMocks();
  obtenerAutorizacionReserva.mockResolvedValue({ autorizado: true });
  listarSlots.mockResolvedValue({ slots: [slot] });
  crearReserva.mockResolvedValue(reservaCreada);
  subirAdjunto.mockResolvedValue({ id: 'adjunto-1', nombre: 'guia.pdf', estado: 'validado' });
  urlAdjunto.mockImplementation((id, adjuntoId) => `/api/reserva/${id}/adjuntos/${adjuntoId}`);
});

afterEach(cleanup);

describe('F-02: idempotencia de la reserva', () => {
  it('reutiliza la clave de idempotencia al reintentar la misma reserva', async () => {
    crearReserva
      .mockRejectedValueOnce(new Error('No hay conexión con el servidor.'))
      .mockResolvedValueOnce(reservaCreada);

    renderizar();
    await screen.findByRole('option', { name: /Álgebra/ });
    completarFormulario();

    fireEvent.click(screen.getByRole('button', { name: 'Confirmar reserva' }));
    expect((await screen.findByRole('alert')).textContent).toContain(
      'No hay conexión con el servidor.'
    );

    fireEvent.click(screen.getByRole('button', { name: 'Confirmar reserva' }));
    await waitFor(() => expect(crearReserva).toHaveBeenCalledTimes(2));

    const primeraClave = crearReserva.mock.calls[0][1];
    const segundaClave = crearReserva.mock.calls[1][1];
    expect(primeraClave).toBeTruthy();
    expect(segundaClave).toBe(primeraClave);
  });
});

describe('F-24: tipos de adjuntos en reserva', () => {
  it('limita los tipos de archivo aceptados en el input de adjuntos', async () => {
    renderizar();
    await screen.findByLabelText('Horario');

    const input = screen.getByLabelText('Adjuntos (opcional)');
    expect(input.getAttribute('accept')).toBeTruthy();
    expect(input.getAttribute('accept')).toContain('application/pdf');
  });
});

describe('flujos de formulario de reserva', () => {
  it('muestra el aviso cuando no hay autorización vigente', async () => {
    obtenerAutorizacionReserva.mockResolvedValue({ autorizado: false, mensaje: 'Sin autorización.' });
    renderizar();
    expect((await screen.findByRole('alert')).textContent).toContain('Sin autorización.');
  });

  it('confirma una reserva, sube adjuntos y permite reiniciar', async () => {
    obtenerAutorizacionReserva.mockResolvedValue({ autorizado: true });
    listarSlots.mockResolvedValue({
      slots: [slot, { ...slot, id: 'slot-2', disponible: false, motivo: 'ocupado' }],
    });
    subirAdjunto
      .mockResolvedValueOnce({ id: 'adjunto-1', nombre: 'guia.pdf', estado: 'validado', tamano_bytes: 2048 })
      .mockRejectedValueOnce(new Error('archivo rechazado'));
    renderizar();
    await screen.findAllByRole('option', { name: /Álgebra/ });
    completarFormulario();
    const archivos = [
      new File(['%PDF'], 'guia.pdf', { type: 'application/pdf' }),
      new File(['texto'], 'notas.txt', { type: 'text/plain' }),
    ];
    fireEvent.change(screen.getByLabelText('Adjuntos (opcional)'), { target: { files: archivos } });
    fireEvent.click(screen.getByRole('button', { name: 'Confirmar reserva' }));
    expect(await screen.findByRole('heading', { name: 'Reserva confirmada' })).toBeTruthy();
    expect(screen.getByText(/Listo para descargar/)).toBeTruthy();
    expect(screen.getByText(/No se pudo subir: archivo rechazado/)).toBeTruthy();
    expect(screen.getByRole('link', { name: 'Descargar' })).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Hacer otra reserva' }));
    expect(await screen.findByRole('heading', { name: 'Reservar una tutoría' })).toBeTruthy();
  });

  it('informa errores de validación y del servidor', async () => {
    renderizar();
    await screen.findByLabelText('Horario');
    fireEvent.click(screen.getByRole('button', { name: 'Confirmar reserva' }));
    expect(await screen.findByText('Elige un horario disponible')).toBeTruthy();
    completarFormulario();
    crearReserva.mockRejectedValueOnce({
      message: 'No se pudo reservar.', campos: { tema: 'Tema rechazado' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Confirmar reserva' }));
    expect(await screen.findByText('No se pudo reservar.')).toBeTruthy();
  });

  it('informa un error al cargar los horarios', async () => {
    listarSlots.mockRejectedValueOnce(new Error('Horarios caídos.'));
    renderizar();
    expect((await screen.findByText(/Horarios caídos/))).toBeTruthy();
  });
});

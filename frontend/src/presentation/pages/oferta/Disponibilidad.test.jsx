// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';

vi.mock('../../hooks/useSesion.js', () => ({ useSesion: vi.fn() }));
vi.mock('../../../application/acceso/sesion.js', () => ({ salir: vi.fn() }));
vi.mock('../../../adapters/http/catalogoApi.js', () => ({ obtenerCatalogo: vi.fn() }));
vi.mock('../../../application/oferta/ofertaService.js', async () => {
  const actual = await vi.importActual('../../../application/oferta/ofertaService.js');
  return {
    ...actual,
    modoDemoOferta: false,
    ofertaService: {
      obtenerDisponibilidad: vi.fn(),
      agregarSlots: vi.fn(),
      eliminarSlot: vi.fn(),
      cambiarCupo: vi.fn(),
    },
  };
});

import { useSesion } from '../../hooks/useSesion.js';
import { obtenerCatalogo } from '../../../adapters/http/catalogoApi.js';
import { ofertaService } from '../../../application/oferta/ofertaService.js';
import Disponibilidad from './Disponibilidad.jsx';

const disponibilidadInicial = {
  cupo_semanal_minutos: 180,
  slots: [
    {
      id: 1, curso_id: 1, curso: 'Matemática básica',
      dia_semana: 1, inicio: '09:00', fin: '10:00', zona_horaria: 'America/Lima',
    },
  ],
};

function renderizar() {
  return render(
    <MemoryRouter>
      <Disponibilidad />
    </MemoryRouter>
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  useSesion.mockReturnValue({ usuario: { nombre_uso: 'Tutor Uno' } });
  obtenerCatalogo.mockResolvedValue({
    cursos: [{ id: 1, nombre: 'Matemática básica', grado: '1.° de secundaria' }],
  });
  ofertaService.obtenerDisponibilidad.mockResolvedValue(disponibilidadInicial);
  ofertaService.agregarSlots.mockResolvedValue({});
  ofertaService.eliminarSlot.mockResolvedValue(null);
  ofertaService.cambiarCupo.mockResolvedValue({});
});

afterEach(cleanup);

describe('Disponibilidad del tutor', () => {
  it('muestra la disponibilidad y permite agregar un horario', async () => {
    renderizar();
    expect(await screen.findByText('Tutor Uno')).toBeTruthy();
    await screen.findByLabelText('Disponibilidad semanal');

    fireEvent.change(screen.getByLabelText('Día'), { target: { value: '2' } });
    fireEvent.click(screen.getByRole('button', { name: 'Agregar horario' }));

    await waitFor(() => expect(ofertaService.agregarSlots).toHaveBeenCalledWith({
      slots: [{ dia_semana: 2, inicio: '09:00', fin: '10:00', curso_id: 1 }],
    }));
    expect(await screen.findByText('Horario agregado a tu disponibilidad.')).toBeTruthy();
  });

  it('muestra los errores de validación y de la API al agregar', async () => {
    renderizar();
    await screen.findByLabelText('Disponibilidad semanal');

    fireEvent.click(screen.getByRole('button', { name: 'Agregar horario' }));
    expect((await screen.findByRole('alert')).textContent).toContain('solapa');
    expect(ofertaService.agregarSlots).not.toHaveBeenCalled();

    fireEvent.change(screen.getByLabelText('Día'), { target: { value: '2' } });
    ofertaService.agregarSlots.mockRejectedValueOnce({ campos: { inicio: 'Horario inválido.' } });
    fireEvent.click(screen.getByRole('button', { name: 'Agregar horario' }));
    expect((await screen.findByRole('alert')).textContent).toContain('Horario inválido.');
  });

  it('elimina un horario y cambia el cupo semanal', async () => {
    renderizar();
    await screen.findByLabelText('Disponibilidad semanal');

    fireEvent.click(screen.getByRole('button', { name: /Eliminar horario 09:00 del Lunes/i }));
    await waitFor(() => expect(ofertaService.eliminarSlot).toHaveBeenCalledWith(1));
    expect(await screen.findByText('Horario eliminado.')).toBeTruthy();

    const selector = screen.getByLabelText('Cupo semanal en minutos');
    fireEvent.change(selector, { target: { value: '180' } });
    expect(ofertaService.cambiarCupo).not.toHaveBeenCalled();
    fireEvent.change(selector, { target: { value: '240' } });
    await waitFor(() => expect(ofertaService.cambiarCupo).toHaveBeenCalledWith(240));
    expect(await screen.findByText('Cupo semanal actualizado.')).toBeTruthy();
  });

  it('informa fallos al cargar y al cambiar el cupo', async () => {
    ofertaService.obtenerDisponibilidad.mockRejectedValueOnce(new Error('Sin disponibilidad.'));
    renderizar();
    expect((await screen.findByRole('alert')).textContent).toContain('Sin disponibilidad.');

    ofertaService.obtenerDisponibilidad.mockResolvedValueOnce(disponibilidadInicial);
    fireEvent.change(screen.getByLabelText('Cupo semanal en minutos'), { target: { value: '240' } });
    await waitFor(() => expect(ofertaService.obtenerDisponibilidad).toHaveBeenCalledTimes(2));
  });

  it('deshabilita agregar horarios si no hay cursos aprobados', async () => {
    obtenerCatalogo.mockRejectedValueOnce(new Error('Catálogo no disponible.'));
    renderizar();
    expect(await screen.findByText('No hay cursos aprobados en el catálogo vigente.')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Agregar horario' }).disabled).toBe(true);
  });
});

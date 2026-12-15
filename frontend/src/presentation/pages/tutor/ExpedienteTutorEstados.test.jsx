// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';

vi.mock('../../../adapters/http/tutorApi.js', () => ({
  obtenerMiExpediente: vi.fn(),
  presentarExpediente: vi.fn(),
}));

import { obtenerMiExpediente, presentarExpediente } from '../../../adapters/http/tutorApi.js';
import ExpedienteTutor from './ExpedienteTutor.jsx';

function renderizar() {
  return render(
    <MemoryRouter>
      <ExpedienteTutor />
    </MemoryRouter>
  );
}

function llenarFormulario() {
  fireEvent.change(screen.getByLabelText('Nombre de uso y breve presentación'), {
    target: { value: 'Presentación nueva' },
  });
  fireEvent.change(screen.getByLabelText('Cursos o temas que puedes enseñar'), {
    target: { value: 'Álgebra' },
  });
  fireEvent.change(screen.getByLabelText('Experiencia o formación relevante'), {
    target: { value: 'Experiencia docente' },
  });
}

beforeEach(() => {
  vi.clearAllMocks();
  obtenerMiExpediente.mockRejectedValue({ estado: 404 });
  presentarExpediente.mockResolvedValue({ estado: 'pendiente', documentos: [] });
});

afterEach(cleanup);

describe('Expediente del tutor: estados y envío', () => {
  it('muestra el expediente pendiente y sus documentos', async () => {
    obtenerMiExpediente.mockResolvedValue({
      estado: 'pendiente',
      presentacion: 'Presentación',
      cursos: 'Álgebra',
      experiencia: 'Experiencia',
      documentos: [{ id: 'doc-1', nombre: 'carta.pdf' }],
    });
    renderizar();
    expect(await screen.findByText(/Coordinación revisará tu expediente/)).toBeTruthy();
    expect(screen.getByRole('link', { name: 'carta.pdf' }).getAttribute('href')).toContain('/api/tutor/documentos/doc-1');
  });

  it('muestra el expediente vencido y permite reenviarlo', async () => {
    obtenerMiExpediente.mockResolvedValue({
      estado: 'aprobado',
      vence_en: '2020-01-01T00:00:00Z',
      presentacion: 'Presentación',
      cursos: 'Álgebra',
      experiencia: 'Experiencia',
      documentos: [],
    });
    renderizar();
    expect(await screen.findByText(/Tu aprobación venció/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Volver a presentar' })).toBeTruthy();
  });

  it('muestra el rechazo y permite corregir el expediente', async () => {
    obtenerMiExpediente.mockResolvedValue({
      estado: 'rechazado',
      motivo_rechazo: 'Falta documento',
      presentacion: 'Presentación',
      cursos: 'Álgebra',
      experiencia: 'Experiencia',
      documentos: [],
    });
    renderizar();
    expect(await screen.findByText(/Tu expediente fue rechazado/)).toBeTruthy();
    expect(screen.getByText(/Puedes volver a presentar el expediente/)).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Volver a presentar' })).toBeTruthy();
  });

  it('envía documentos PDF válidos y limpia la lista', async () => {
    renderizar();
    await screen.findByRole('button', { name: 'Enviar a revisión' });
    llenarFormulario();
    const pdf = new File([new Uint8Array(2048)], 'carta.pdf', { type: 'application/pdf' });
    fireEvent.change(screen.getByLabelText(/Documentos de sustento/), { target: { files: [pdf] } });
    expect(screen.getByText(/carta\.pdf/)).toBeTruthy();
    fireEvent.submit(document.querySelector('form'));

    await waitFor(() => expect(presentarExpediente).toHaveBeenCalledTimes(1));
    expect(await screen.findByText(/Coordinación revisará tu expediente/)).toBeTruthy();
  });

  it('rechaza más de cinco documentos y muestra errores del servidor', async () => {
    renderizar();
    await screen.findByRole('button', { name: 'Enviar a revisión' });
    const archivos = Array.from({ length: 6 }, (_, i) => (
      new File(['%PDF'], `doc-${i}.pdf`, { type: 'application/pdf' })
    ));
    fireEvent.change(screen.getByLabelText(/Documentos de sustento/), { target: { files: archivos } });
    expect(await screen.findByText(/máximo 5 archivos PDF/)).toBeTruthy();

    const valido = new File(['%PDF'], 'carta.pdf', { type: 'application/pdf' });
    fireEvent.change(screen.getByLabelText(/Documentos de sustento/), { target: { files: [valido] } });
    llenarFormulario();
    presentarExpediente.mockRejectedValueOnce({
      message: 'No se pudo enviar.',
      campos: { presentacion: 'Revisa la presentación.' },
    });
    fireEvent.submit(document.querySelector('form'));
    expect((await screen.findByRole('alert')).textContent).toContain('No se pudo enviar.');
    expect(screen.getByText('Revisa la presentación.')).toBeTruthy();
  });
});

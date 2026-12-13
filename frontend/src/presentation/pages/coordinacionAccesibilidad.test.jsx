// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';

import Coordinacion from './acceso/Coordinacion.jsx';
import GestionarCoordinadores from './acceso/GestionarCoordinadores.jsx';
import Administracion from './acceso/Administracion.jsx';
import RevisarTutores from './tutor/RevisarTutores.jsx';
import TutoresAprobados from './tutor/TutoresAprobados.jsx';
import RevisionMinutos from './sesion/RevisionMinutos.jsx';
import ReporteMinutos from './sesion/ReporteMinutos.jsx';
import GestionarCatalogo from './catalogo/GestionarCatalogo.jsx';
import DisenoApp from '../components/DisenoApp.jsx';

import {
  listarAuditoriaCoordinacion,
  obtenerMetricasCoordinacion,
  obtenerPanelCoordinacion,
  crearCoordinador,
  eliminarCoordinador,
  listarCoordinadores,
} from '../../application/acceso/coordinacion.js';
import {
  crearGeneral,
  eliminarGeneral,
  listarGenerales,
  listarLogsAdministracion,
} from '../../application/acceso/administracion.js';
import { listarFacultades } from '../../application/acceso/registro.js';
import {
  obtenerAprobados,
  obtenerPendientes,
  revisarExpediente,
} from '../../adapters/http/tutorApi.js';
import { minutosApi } from '../../adapters/http/minutosApi.js';
import { reporteApi } from '../../adapters/http/reporteApi.js';
import {
  importarCatalogo,
  obtenerCursosPendientes,
  obtenerSolicitudesColegio,
  revisarCurso,
} from '../../adapters/http/catalogoApi.js';

vi.mock('../hooks/useSesion.js', () => ({
  useSesion: () => ({ usuario: { id: 'coord-1', rol: 'coordinador_general', nombre_uso: 'Coordinación' } }),
}));

vi.mock('../../application/acceso/coordinacion.js', () => ({
  obtenerPanelCoordinacion: vi.fn(),
  obtenerMetricasCoordinacion: vi.fn(),
  listarAuditoriaCoordinacion: vi.fn(),
  crearCoordinador: vi.fn(),
  eliminarCoordinador: vi.fn(),
  listarCoordinadores: vi.fn(),
}));

vi.mock('../../application/acceso/administracion.js', () => ({
  crearGeneral: vi.fn(),
  eliminarGeneral: vi.fn(),
  listarGenerales: vi.fn(),
  listarLogsAdministracion: vi.fn(),
}));

vi.mock('../../application/acceso/registro.js', () => ({
  listarFacultades: vi.fn(),
}));

vi.mock('../../adapters/http/tutorApi.js', () => ({
  obtenerPendientes: vi.fn(),
  revisarExpediente: vi.fn(),
  obtenerAprobados: vi.fn(),
}));

vi.mock('../../adapters/http/minutosApi.js', () => ({
  minutosApi: {
    pendientes: vi.fn(),
    aprobar: vi.fn(),
    ajustar: vi.fn(),
    resolver: vi.fn(),
    auditoria: vi.fn(),
  },
}));

vi.mock('../../adapters/http/reporteApi.js', () => ({
  reporteApi: {
    registro: vi.fn(),
    descargar: vi.fn(),
  },
}));

vi.mock('../../adapters/http/catalogoApi.js', () => ({
  importarCatalogo: vi.fn(),
  obtenerCursosPendientes: vi.fn(),
  obtenerSolicitudesColegio: vi.fn(),
  revisarCurso: vi.fn(),
}));

const expediente = {
  tutor_id: 't-1',
  presentacion: 'Presentación',
  cursos: 'Álgebra',
  experiencia: 'Experiencia',
  documentos: [{ id: 'd-1', nombre: 'constancia.pdf' }],
};

beforeEach(() => {
  vi.clearAllMocks();
  obtenerPanelCoordinacion.mockResolvedValue({ mensaje: 'Panel de coordinación' });
  obtenerMetricasCoordinacion.mockResolvedValue({
    reservas: { totales: 0, futuras: 0, finalizadas: 0 },
    asistencia: {
      sesiones_finalizadas: 0, con_asistencia_escolar: 0, con_asistencia_tutor: 0,
      tasa_escolar_porcentaje: 0, tasa_tutor_porcentaje: 0,
    },
    horas: { internas: 0 },
    gestion: {
      expedientes_pendientes: 0, incidentes_pendientes: 0,
      cursos_pendientes: 0, solicitudes_colegio_pendientes: 0,
    },
    actualizado_en: '2026-12-12T10:00:00Z',
  });
  listarAuditoriaCoordinacion.mockResolvedValue({ eventos: [] });
  listarGenerales.mockResolvedValue({ coordinadores_generales: [] });
  listarFacultades.mockResolvedValue({ facultades: [] });
  listarLogsAdministracion.mockResolvedValue({ logs: [] });
  listarCoordinadores.mockResolvedValue({ coordinadores: [] });
  crearCoordinador.mockResolvedValue({});
  eliminarCoordinador.mockResolvedValue(undefined);
  obtenerPendientes.mockResolvedValue({ expedientes: [expediente] });
  revisarExpediente.mockResolvedValue({});
  obtenerAprobados.mockResolvedValue({ expedientes: [] });
  minutosApi.pendientes.mockResolvedValue({ pendientes: [] });
  reporteApi.registro.mockResolvedValue({ reportes: [] });
  reporteApi.descargar.mockResolvedValue({ archivo: new Blob(['x']), nombre: 'r.csv', sha256: 'a'.repeat(64) });
  obtenerCursosPendientes.mockResolvedValue({ cursos: [] });
  obtenerSolicitudesColegio.mockResolvedValue({ solicitudes: [] });
  revisarCurso.mockResolvedValue({});
  importarCatalogo.mockResolvedValue({});
  crearGeneral.mockResolvedValue({});
  eliminarGeneral.mockResolvedValue(undefined);
});

afterEach(cleanup);

const pantallas = [
  ['Coordinación', <Coordinacion />],
  ['Gestionar coordinadores', <GestionarCoordinadores />],
  ['Administración', <Administracion />],
  ['Revisar tutores', <RevisarTutores />],
  ['Tutores aprobados', <TutoresAprobados />],
  ['Revisión de minutos', <RevisionMinutos />],
  ['Reporte de minutos', <ReporteMinutos />],
  ['Gestionar catálogo', <GestionarCatalogo />],
];

describe('I20: accesibilidad de las pantallas de coordinación', () => {
  it.each(pantallas)('%s tiene un landmark main y un único h1 con texto', async (_nombre, pantalla) => {
    const { container } = render(<MemoryRouter>{pantalla}</MemoryRouter>);
    const principal = await screen.findByRole('main');
    expect(principal).toBeTruthy();
    expect(container.querySelectorAll('main')).toHaveLength(1);
    const titulos = screen.getAllByRole('heading', { level: 1 });
    expect(titulos).toHaveLength(1);
    expect(titulos[0].textContent.trim().length).toBeGreaterThan(0);
    expect(container.querySelectorAll('[tabindex]:not([tabindex="0"]):not([tabindex="-1"])')).toHaveLength(0);
    for (const boton of screen.queryAllByRole('button')) {
      const nombre = (boton.textContent || boton.getAttribute('aria-label') || '').trim();
      expect(nombre.length).toBeGreaterThan(0);
    }
  });

  it('el enlace de salto lleva al contenido principal enfocable', () => {
    render(
      <MemoryRouter initialEntries={['/']}>
        <Routes>
          <Route element={<DisenoApp />}>
            <Route path="/" element={<p>Contenido</p>} />
          </Route>
        </Routes>
      </MemoryRouter>
    );
    const salto = screen.getByRole('link', { name: 'Saltar al contenido' });
    expect(salto.getAttribute('href')).toBe('#contenido-principal');
    const destino = document.getElementById('contenido-principal');
    expect(destino).not.toBeNull();
    expect(destino.getAttribute('tabindex')).toBe('-1');
  });

  it('el error de fecha en Revisar tutores se asocia al campo', async () => {
    revisarExpediente.mockRejectedValue({
      message: 'Revisa los datos.', campos: { vence_en: 'La fecha es obligatoria.' },
    });
    render(<MemoryRouter><RevisarTutores /></MemoryRouter>);
    await screen.findByText('Expediente t-1');
    const fecha = screen.getByLabelText(/Aprobado hasta/i);
    fireEvent.change(fecha, { target: { value: '2027-01-01' } });
    fireEvent.click(screen.getByRole('button', { name: 'Aprobar' }));

    const mensaje = await screen.findByText('La fecha es obligatoria.');
    expect(fecha.getAttribute('aria-invalid')).toBe('true');
    expect(fecha.getAttribute('aria-describedby')).toBe(mensaje.getAttribute('id'));
  });

  it('el error de correo en Gestionar coordinadores se asocia al campo', async () => {
    crearCoordinador.mockRejectedValue({
      message: 'Revisa los datos.', campos: { email: 'Correo no válido.' },
    });
    render(<MemoryRouter><GestionarCoordinadores /></MemoryRouter>);
    await screen.findByRole('heading', { name: 'Gestionar coordinadores' });
    fireEvent.change(screen.getByLabelText('Correo'), { target: { value: 'mal@example.test' } });
    fireEvent.change(screen.getByLabelText('Nombre de uso'), { target: { value: 'Nuevo' } });
    fireEvent.change(screen.getByLabelText('Clave inicial'), { target: { value: 'Clave-Segura-2026!' } });
    fireEvent.click(screen.getByRole('button', { name: 'Crear coordinador' }));

    const mensaje = await screen.findByText('Correo no válido.');
    const correo = screen.getByLabelText('Correo');
    expect(correo.getAttribute('aria-describedby')).toBe(mensaje.getAttribute('id'));
  });
});

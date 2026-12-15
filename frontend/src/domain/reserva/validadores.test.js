import { describe, expect, it } from 'vitest';

import {
  ADJUNTO_MAX_BYTES,
  MAX_ADJUNTOS,
  adjuntosDeArchivos,
  contarCaracteres,
  cumpleAnticipacion,
  formatearEnLima,
  formatearTamano,
  validarAdjunto,
  validarReserva,
} from './validadores.js';

const reservaValida = {
  slot_id: 'slot-1',
  tema: 'Ecuaciones lineales',
  objetivo: 'Resolver ejercicios de ecuaciones lineales',
  grado: '5to de secundaria',
  adjuntos: [],
};

describe('validadores de reserva', () => {
  it('acepta una reserva completa y cuenta caracteres con emojis', () => {
    expect(validarReserva(reservaValida)).toEqual({});
    expect(contarCaracteres(null)).toBe(0);
    expect(contarCaracteres('a😀')).toBe(2);
  });

  it('informa los campos obligatorios y sus rangos', () => {
    const errores = validarReserva({
      slot_id: '  ',
      tema: 'corto',
      objetivo: 'corto',
      grado: '',
    });
    expect(errores.slot_id).toBeTruthy();
    expect(errores.tema).toBeTruthy();
    expect(errores.objetivo).toBeTruthy();
    expect(errores.grado).toBeTruthy();
  });

  it('rechaza demasiados adjuntos o el primero inválido', () => {
    const demasiados = Array.from({ length: MAX_ADJUNTOS + 1 }, (_, i) => ({
      nombre: `a-${i}.pdf`,
      tamano_bytes: 10,
    }));
    expect(validarReserva({ ...reservaValida, adjuntos: demasiados }).adjuntos).toContain('máximo');
    expect(validarReserva({
      ...reservaValida,
      adjuntos: [{ nombre: 'a.pdf', tamano_bytes: 10 }, { nombre: '', tamano_bytes: 10 }],
    }).adjuntos).toBe('Cada adjunto necesita un nombre');
  });
});

describe('validación individual de adjuntos', () => {
  it('rechaza nombre vacío, tamaño inválido y exceso de peso', () => {
    expect(validarAdjunto({ nombre: ' ', tamano_bytes: 1 })).toBe('Cada adjunto necesita un nombre');
    expect(validarAdjunto({ nombre: 'a.pdf', tamano_bytes: 0 })).toBe('El adjunto está vacío');
    expect(validarAdjunto({ nombre: 'a.pdf', tamano_bytes: 'no-numero' })).toBe('El adjunto está vacío');
    expect(validarAdjunto({ nombre: 'a.pdf', tamano_bytes: ADJUNTO_MAX_BYTES + 1 })).toContain('10 MB');
    expect(validarAdjunto({ nombre: 'a.pdf', tamano_bytes: 1024 })).toBe('');
  });

  it('convierte archivos del navegador y usa tipo por defecto', () => {
    expect(adjuntosDeArchivos(null)).toEqual([]);
    expect(adjuntosDeArchivos([{ name: 'a.pdf', type: '', size: 10 }])).toEqual([
      { nombre: 'a.pdf', tipo: 'application/octet-stream', tamano_bytes: 10 },
    ]);
  });
});

describe('utilidades de fecha y tamaño', () => {
  it('formatea la fecha en hora de Lima y verifica anticipación', () => {
    expect(formatearEnLima('2026-11-24T15:00:00Z')).toContain('2026');
    const ahora = new Date('2026-11-24T15:00:00Z');
    expect(cumpleAnticipacion('2026-11-26T16:00:00Z', ahora)).toBe(true);
    expect(cumpleAnticipacion('2026-11-26T14:00:00Z', ahora)).toBe(false);
  });

  it('formatea bytes en B, KB y MB', () => {
    expect(formatearTamano(0)).toBe('0 B');
    expect(formatearTamano(100)).toBe('100 B');
    expect(formatearTamano(2048)).toBe('2 KB');
    expect(formatearTamano(5 * 1024 * 1024)).toBe('5.0 MB');
  });
});

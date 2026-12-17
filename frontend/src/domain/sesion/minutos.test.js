import { describe, expect, it } from 'vitest';

import { minutosValidos, motivoValido, puedeDisputar } from './minutos.js';

describe('validación de minutos: entradas no numéricas', () => {
  it('no debe aceptar una entrada vacía como cero minutos', () => {
    expect(minutosValidos('', 0)).toBe(false);
    expect(minutosValidos('   ', 0)).toBe(false);
  });

  it('no debe aceptar booleanos ni arreglos como minutos', () => {
    expect(minutosValidos(true)).toBe(false);
    expect(minutosValidos([5])).toBe(false);
  });

  it('no debe aceptar un motivo formado solo por espacios de ancho cero', () => {
    expect(motivoValido('\u200b')).toBe(false);
  });
});

describe('disputa de minutos', () => {
  const base = { tutor_id: 'tutor-1', escolar_id: 'escolar-1', minutos_propuestos: 50 };

  it('el escolar puede disputar lo propuesto', () => {
    expect(puedeDisputar({ ...base, estado: 'propuesto', minutos_verificados: null }, 'escolar-1')).toBe(true);
  });

  it('el tutor puede disputar un ajuste a la baja todavía no resuelto', () => {
    expect(puedeDisputar({ ...base, estado: 'verificado', minutos_verificados: 30, resuelto: false }, 'tutor-1')).toBe(true);
  });

  it('nadie puede volver a disputar después de una resolución', () => {
    const resuelto = { ...base, estado: 'verificado', minutos_verificados: 40, resuelto: true };
    expect(puedeDisputar(resuelto, 'tutor-1')).toBe(false);
    expect(puedeDisputar(resuelto, 'escolar-1')).toBe(false);
  });
});

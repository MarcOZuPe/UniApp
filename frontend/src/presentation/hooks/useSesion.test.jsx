// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { act, renderHook } from '@testing-library/react';

import { almacenSesion } from '../../application/acceso/almacenSesion.js';
import { useSesion } from './useSesion.js';

afterEach(() => {
  almacenSesion.set({ usuario: null, cargando: false });
});

describe('useSesion', () => {
  it('lee el estado compartido y se actualiza al cambiar la sesión', () => {
    almacenSesion.set({ usuario: null, cargando: true });
    const { result, unmount } = renderHook(() => useSesion());
    expect(result.current).toEqual({ usuario: null, cargando: true });

    act(() => {
      almacenSesion.set({ usuario: { id: 'u-1', rol: 'escolar' }, cargando: false });
    });
    expect(result.current.usuario.id).toBe('u-1');
    unmount();
  });
});

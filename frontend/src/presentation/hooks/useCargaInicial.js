import { useEffect } from 'react';

export function useCargaInicial(cargar, { onDatos, onError, onFinalizar } = {}) {
  useEffect(() => {
    let vigente = true;
    cargar()
      .then((datos) => {
        if (vigente) onDatos?.(datos);
      })
      .catch((error) => {
        if (vigente) onError?.(error);
      })
      .finally(() => {
        if (vigente) onFinalizar?.();
      });
    return () => {
      vigente = false;
    };
  }, []);
}

import { useState } from 'react';

export function useFormularioConErrores(valoresIniciales) {
  const [formulario, setFormulario] = useState(valoresIniciales);
  const [errores, setErrores] = useState({});

  function cambiarCampo(campo, valor) {
    setFormulario((actual) => ({ ...actual, [campo]: valor }));
    setErrores((actual) => ({ ...actual, [campo]: '' }));
  }

  return { formulario, setFormulario, errores, setErrores, cambiarCampo };
}

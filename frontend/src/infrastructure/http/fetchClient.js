export class ErrorApi extends Error {
  constructor(estado, cuerpo) {
    super(cuerpo?.mensaje || 'No se pudo completar la solicitud.');
    this.estado = estado;
    this.codigo = cuerpo?.codigo;
    this.campos = cuerpo?.campos || {};
  }
}

const CABECERAS_JSON = { 'Content-Type': 'application/json' };
const ERROR_DE_RED = { codigo: 'red', mensaje: 'No hay conexión con el servidor.' };


function construirCuerpo(cuerpo, formulario) {
  if (!cuerpo) return undefined;
  if (formulario) return cuerpo;
  return JSON.stringify(cuerpo);
}

function construirPeticion(metodo, cuerpo, formulario = false) {
  return {
    method: metodo,
    credentials: 'same-origin',
    headers: cuerpo && !formulario ? CABECERAS_JSON : {},
    body: construirCuerpo(cuerpo, formulario),
    signal: AbortSignal.timeout(15000),
  };
}

async function enviar(implementacionFetch, url, opciones) {
  try {
    return await implementacionFetch(url, opciones);
  } catch {
    throw new ErrorApi(0, ERROR_DE_RED);
  }
}

async function interpretarCuerpo(respuesta) {
  const texto = await respuesta.text();
  if (!texto) return null;
  try {
    return JSON.parse(texto);
  } catch {
    throw new ErrorApi(respuesta.status || 500, {
      codigo: 'respuesta_invalida',
      mensaje: 'El servidor devolvió una respuesta no válida.',
    });
  }
}

export function crearClienteHttp(implementacionFetch = (...argumentos) => fetch(...argumentos), base = '') {
  async function pedir(metodo, ruta, cuerpo, formulario = false) {
    const respuesta = await enviar(implementacionFetch, base + ruta, construirPeticion(metodo, cuerpo, formulario));
    const datos = await interpretarCuerpo(respuesta);
    if (!respuesta.ok) throw new ErrorApi(respuesta.status, datos);
    return datos;
  }
  return {
    get: (ruta) => pedir('GET', ruta),
    post: (ruta, cuerpo) => pedir('POST', ruta, cuerpo),
    postFormulario: (ruta, formulario) => pedir('POST', ruta, formulario, true),
    put: (ruta, cuerpo) => pedir('PUT', ruta, cuerpo),
    delete: (ruta) => pedir('DELETE', ruta),
  };
}

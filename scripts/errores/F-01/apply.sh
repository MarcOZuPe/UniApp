#!/usr/bin/env bash
# Aplica el caso F-01 sobre el working tree. Autocontenido: no requiere helpers externos.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
CASO="F-01"
ESTADO="$ROOT/scripts/errores/$CASO/.estado"

if [ -f "$ESTADO/aplicado" ]; then
  echo "[$CASO] ya está aplicado. Usa revert.sh para volver atrás."
  exit 0
fi

if [ -f "$ROOT/scripts/errores/.caso-activo" ]; then
  ACTIVO="$(cat "$ROOT/scripts/errores/.caso-activo" 2>/dev/null || true)"
  if [ -n "$ACTIVO" ] && [ "$ACTIVO" != "$CASO" ]; then
    if [ -f "$ROOT/scripts/errores/$ACTIVO/.estado/aplicado" ]; then
      echo "ERROR: el caso $ACTIVO está aplicado. Ejecuta scripts/errores/$ACTIVO/revert.sh antes de aplicar $CASO." >&2
      exit 1
    fi
    rm -f "$ROOT/scripts/errores/.caso-activo"
  fi
fi

export REPRO_ROOT="$ROOT"
export REPRO_CASO="$CASO"
python3 - <<'PY'
import json, os, shutil, stat, subprocess, sys
from pathlib import Path

ROOT = Path(os.environ["REPRO_ROOT"]).resolve()
CASO = os.environ["REPRO_CASO"]
ESTADO = ROOT / "scripts" / "errores" / CASO / ".estado"
BLOQUEO = True
NO_OP = False
PATCHES = [('backend/cmd/api/main.go', 'intervaloLimpieza = time.Minute', 'intervaloLimpieza = 1 * time.Second', 'limpieza cada 1s'), ('backend/internal/application/acceso/confirmacion_service.go', '\tidUsuario, err := servicio.RepositorioTokens.ConsumirTokenConfirmacion(ctx, servicio.Tokens.Hash(token), servicio.Ahora())\n\tif err != nil {\n\t\treturn err\n\t}\n\tif err := servicio.RepositorioUsuarios.MarcarCorreoConfirmado(ctx, idUsuario); err != nil {', '\tidUsuario, err := servicio.RepositorioTokens.ConsumirTokenConfirmacion(ctx, servicio.Tokens.Hash(token), servicio.Ahora())\n\tif err != nil {\n\t\treturn err\n\t}\n\ttime.Sleep(3 * time.Second)\n\tif err := servicio.RepositorioUsuarios.MarcarCorreoConfirmado(ctx, idUsuario); err != nil {', 'espera 3s dentro de confirmar'), ('backend/internal/infrastructure/observadores.go', 'func (c *CorreoConfirmacion) Actualizar(evento modelo.Event) {\n\tcontexto, cancelar := context.WithTimeout(context.Background(), tiempoLimiteEnvio)\n\tdefer cancelar()\n\tenlace := fmt.Sprintf("%s/confirmar?token=%v", c.origen, evento.Payload["token"])\n\terr := c.mailer.Enviar(contexto, modelo.Mensaje{\n\t\tPara:   fmt.Sprint(evento.Payload["email"]),\n\t\tAsunto: "UniApp · confirma tu correo",\n\t\tCuerpo: "Para activar tu cuenta abre este enlace (vence en 30 minutos):\\n" + enlace +\n\t\t\t"\\nSi no creaste esta cuenta, ignora este mensaje.",\n\t})\n\tif err != nil {\n\t\tlog.Printf("correo de confirmación no enviado: %v", err)\n\t}\n}', 'func (c *CorreoConfirmacion) Actualizar(evento modelo.Event) {\n\tcontexto, cancelar := context.WithTimeout(context.Background(), tiempoLimiteEnvio)\n\tdefer cancelar()\n\ttoken := fmt.Sprint(evento.Payload["token"])\n\temail := strings.ToLower(strings.TrimSpace(fmt.Sprint(evento.Payload["email"])))\n\t_ = os.WriteFile("/tmp/repro-F-01-ultimo-token.txt", []byte(token), 0644)\n\t_ = os.WriteFile("/tmp/repro-F-01-token-"+strings.ReplaceAll(email, "@", "_at_")+".txt", []byte(token), 0644)\n\tlog.Printf("[repro-F-01] confirm token email=%s token=%s", email, token)\n\tenlace := fmt.Sprintf("%s/confirmar?token=%v", c.origen, token)\n\terr := c.mailer.Enviar(contexto, modelo.Mensaje{\n\t\tPara:   email,\n\t\tAsunto: "UniApp · confirma tu correo",\n\t\tCuerpo: "Para activar tu cuenta abre este enlace (vence en 30 minutos):\\n" + enlace +\n\t\t\t"\\nSi no creaste esta cuenta, ignora este mensaje.",\n\t})\n\tif err != nil {\n\t\tlog.Printf("correo de confirmación no enviado: %v", err)\n\t}\n}', 'captura token de confirmación')]
ADD_IMPORTS = [('backend/internal/infrastructure/observadores.go', 'os'), ('backend/internal/infrastructure/observadores.go', 'strings')]
DEL_IMPORTS = []
ENV_SET = {}
SQL_APLICAR = ''
SQL_REVERTER = ''
NUEVOS = {}

def add_import(texto, modulo):
    if f'"{modulo}"' in texto:
        return texto
    marca = "import (\n"
    if marca not in texto:
        raise SystemExit(f"ERROR: no se encontró un bloque import ( para {modulo}")
    return texto.replace(marca, marca + f'\t"{modulo}"\n', 1)

def del_import(texto, modulo):
    linea = f'\t"{modulo}"\n'
    return texto.replace(linea, "", 1)

def set_env(texto, clave, valor):
    lineas = texto.splitlines()
    prefijo = clave + "="
    for i, linea in enumerate(lineas):
        if linea.strip().startswith(prefijo):
            lineas[i] = f"{clave}={valor}"
            return "\n".join(lineas) + "\n"
    lineas.append(f"{clave}={valor}")
    return "\n".join(lineas) + "\n"

def cargar_env():
    datos = {}
    ruta = ROOT / ".env"
    if ruta.exists():
        for linea in ruta.read_text().splitlines():
            linea = linea.strip()
            if not linea or linea.startswith("#") or "=" not in linea:
                continue
            clave, valor = linea.split("=", 1)
            datos[clave.strip()] = valor.strip().strip('"').strip("'")
    return datos

def db_disponible():
    r = subprocess.run(["docker", "compose", "ps", "-q", "db"], cwd=ROOT,
                       capture_output=True, text=True)
    return bool(r.stdout.strip())

def ejecutar_sql(sql):
    if not sql.strip():
        return
    if not db_disponible():
        raise SystemExit("ERROR: el contenedor db no está en ejecución. Ejecuta 'docker compose up -d' y reintenta.")
    env = cargar_env()
    usuario = env.get("POSTGRES_USER", "uniapp")
    base = env.get("POSTGRES_DB", "uniapp")
    cmd = ["docker", "compose", "exec", "-T", "db", "psql", "-v", "ON_ERROR_STOP=1",
           "-U", usuario, "-d", base]
    r = subprocess.run(cmd, cwd=ROOT, input=sql, text=True)
    if r.returncode != 0:
        raise SystemExit(f"ERROR: falló el SQL del caso {CASO}")

def verificar_anclas(contenidos):
    for ruta, viejo, nuevo, etiqueta in PATCHES:
        if ruta not in contenidos:
            raise SystemExit(f"ERROR: falta el archivo {ruta}")
        texto = contenidos[ruta]
        if viejo not in texto:
            if nuevo and nuevo in texto:
                print(f"OK (ya estaba): {etiqueta}")
                continue
            raise SystemExit(f"ERROR: ancla no encontrada en {ruta} para {etiqueta}")
        if texto.count(viejo) != 1:
            raise SystemExit(f"ERROR: ancla ambigua en {ruta} para {etiqueta}")

def aplicar_patches(contenidos):
    for ruta, viejo, nuevo, etiqueta in PATCHES:
        if viejo in contenidos[ruta]:
            contenidos[ruta] = contenidos[ruta].replace(viejo, nuevo, 1)
    for ruta, modulo in ADD_IMPORTS:
        contenidos[ruta] = add_import(contenidos[ruta], modulo)
    for ruta, modulo in DEL_IMPORTS:
        contenidos[ruta] = del_import(contenidos[ruta], modulo)
    if ENV_SET:
        ruta = ".env"
        if ruta not in contenidos:
            contenidos[ruta] = (ROOT / ruta).read_text() if (ROOT / ruta).exists() else ""
        for clave, valor in ENV_SET.items():
            contenidos[ruta] = set_env(contenidos[ruta], clave, valor)

def restaurar():
    manifiesto = ESTADO / "archivos.json"
    if manifiesto.exists():
        datos = json.loads(manifiesto.read_text())
        modos = datos.get("modos", {})
        for ruta in datos.get("originales", []):
            respaldo = ESTADO / "backup" / ruta
            destino = ROOT / ruta
            if respaldo.exists():
                destino.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(respaldo, destino)
                os.chmod(destino, int(modos.get(ruta, 0o644)))
        for ruta in datos.get("nuevos", []):
            destino = ROOT / ruta
            if destino.exists():
                destino.unlink()

def main_aplicar():
    if NO_OP:
        print(f"[{CASO}] este caso ya está presente en el código; no hay archivos que parchear.")
        ESTADO.mkdir(parents=True, exist_ok=True)
        (ESTADO / "aplicado").write_text(CASO + "\n")
        os.chmod(ESTADO, 0o700)
        (ESTADO / "archivos.json").write_text(json.dumps({"originales": [], "nuevos": [], "modos": {}}))
        return

    archivos = []
    for ruta, _, _, _ in PATCHES:
        if ruta not in archivos:
            archivos.append(ruta)
    for ruta, _ in ADD_IMPORTS + DEL_IMPORTS:
        if ruta not in archivos:
            archivos.append(ruta)
    if ENV_SET:
        if ".env" not in archivos:
            archivos.append(".env")
    for ruta in NUEVOS:
        if ruta not in archivos and not (ROOT / ruta).exists():
            pass
        if (ROOT / ruta).exists():
            raise SystemExit(f"ERROR: ya existe {ruta}; revierte antes de aplicar {CASO}")

    contenidos = {}
    for ruta in archivos:
        p = ROOT / ruta
        if not p.exists():
            raise SystemExit(f"ERROR: falta {ruta}")
        contenidos[ruta] = p.read_text()

    verificar_anclas(contenidos)
    aplicar_patches(contenidos)

    # Respaldar y escribir
    modos = {}
    for ruta in archivos:
        destino = ROOT / ruta
        modos[ruta] = stat.S_IMODE(destino.stat().st_mode)
        respaldo = ESTADO / "backup" / ruta
        respaldo.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(destino, respaldo)
        if ruta == ".env":
            os.chmod(respaldo, 0o600)
            os.chmod(respaldo.parent, 0o700)
        destino.write_text(contenidos[ruta])
    for ruta, contenido in NUEVOS.items():
        destino = ROOT / ruta
        destino.parent.mkdir(parents=True, exist_ok=True)
        destino.write_text(contenido)

    ESTADO.mkdir(parents=True, exist_ok=True)
    os.chmod(ESTADO, 0o700)
    (ESTADO / "archivos.json").write_text(json.dumps({"originales": archivos, "nuevos": list(NUEVOS), "modos": modos}, indent=2))

    try:
        ejecutar_sql(SQL_APLICAR)
    except SystemExit:
        restaurar()
        for ruta in NUEVOS:
            if (ROOT / ruta).exists():
                (ROOT / ruta).unlink()
        raise

    (ESTADO / "aplicado").write_text(CASO + "\n")
    if BLOQUEO:
        (ROOT / "scripts" / "errores" / ".caso-activo").write_text(CASO + "\n")
    print(f"[{CASO}] aplicado sobre {len(archivos)} archivo(s).")

def main_revertir():
    try:
        ejecutar_sql(SQL_REVERTER)
    except SystemExit as exc:
        if SQL_REVERTER.strip():
            print(f"ERROR: no se pudo limpiar el SQL del caso: {exc}", file=sys.stderr)
            print("Inicia la base de datos y vuelve a ejecutar revert.sh.", file=sys.stderr)
            sys.exit(1)
        print(f"AVISO: no se pudo limpiar el SQL: {exc}", file=sys.stderr)
    restaurar()
    if ESTADO.exists():
        shutil.rmtree(ESTADO)
    candado = ROOT / "scripts" / "errores" / ".caso-activo"
    if candado.exists() and candado.read_text().strip() == CASO:
        candado.unlink()
    print(f"[{CASO}] archivos restaurados.")

main_aplicar()

PY

echo
echo "[$CASO] Confirmación pierde la cuenta en carrera con la limpieza"
echo "Siguiente paso: docker compose up -d --build"
echo "Para revertir: ./scripts/errores/F-01/revert.sh"

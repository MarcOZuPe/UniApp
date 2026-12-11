# API local de UniApp: aplica migraciones y siembra datos sinteticos.
# Requiere Go en el PATH o en GO_BIN. Escribe en backend/data.
$ErrorActionPreference = "Stop"
$raiz = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location (Join-Path $raiz "backend")

New-Item -ItemType Directory -Force -Path "./data/tutor-documents", "./data/reserva-adjuntos", "./data/incidente-evidencias" | Out-Null

$claveBase = "uniapp_local_pwd"
$env:DATABASE_URL = "postgres://uniapp:" + $claveBase + "@localhost:5432/uniapp?sslmode=disable"
$env:APP_ENV = "dev"
$env:FRONTEND_ORIGIN = "http://localhost:5173"
$env:COOKIE_SECURE = "false"
$env:SESSION_SECRET = "local-dev-secret-para-firmar-sesiones-2026"
$env:SEED_SYNTHETIC = "true"
$env:SEED_PASSWORD = "Dev-Passw0rd!2026"
$env:BACKEND_PORT = "8080"
$env:SWAGGER_PORT = "8081"
$env:TUTOR_DOCUMENTS_DIR = "./data/tutor-documents"
$env:RESERVA_ATTACHMENTS_DIR = "./data/reserva-adjuntos"
$env:INCIDENT_EVIDENCE_DIR = "./data/incidente-evidencias"
$env:RESERVA_ATTACHMENTS_SCAN = "basico"
$env:SMTP_FROM = "no-responder@uniapp.test"

$go = Get-Command go -ErrorAction SilentlyContinue
if ($go) { $goBin = $go.Source }
elseif ($env:GO_BIN) { $goBin = $env:GO_BIN }
else { throw "No se encontro go. Instala Go o define GO_BIN con la ruta al ejecutable." }

Write-Host "API en http://localhost:8080 (Swagger en :8081)" -ForegroundColor Cyan
& $goBin run ./cmd/api

# Levanta UniApp completo en local: base en Docker, API y frontend en ventanas aparte.
$ErrorActionPreference = "Stop"
$raiz = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$scripts = Join-Path $raiz "scripts"

Write-Host "[1/3] Docker" -ForegroundColor Cyan
docker ps 2>&1 | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host "  Abriendo Docker Desktop..."
    Start-Process "C:\Program Files\Docker\Docker\Docker Desktop.exe" -ArgumentList "--minimized"
    $listo = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Seconds 5
        docker ps 2>&1 | Out-Null
        if ($LASTEXITCODE -eq 0) { $listo = $true; break }
    }
    if (-not $listo) { throw "Docker no arranco. Abre Docker Desktop y vuelve a intentar." }
}

Write-Host "[2/3] Base de datos" -ForegroundColor Cyan
$existe = docker ps -a --filter "name=^uniapp-db-local$" --format "{{.Names}}"
if (-not $existe) {
    docker run -d --name uniapp-db-local -e POSTGRES_USER=uniapp -e POSTGRES_PASSWORD=uniapp_local_pwd -e POSTGRES_DB=uniapp -p 5432:5432 postgres:16 | Out-Null
    Write-Host "  Contenedor creado."
} else {
    docker start uniapp-db-local | Out-Null
    Write-Host "  Contenedor arrancado."
}
Start-Sleep -Seconds 4

Write-Host "[3/3] API y frontend" -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-ExecutionPolicy", "Bypass", "-File", (Join-Path $scripts "local-api.ps1")
Start-Sleep -Seconds 3
Start-Process powershell -ArgumentList "-NoExit", "-ExecutionPolicy", "Bypass", "-File", (Join-Path $scripts "local-web.ps1")

Write-Host ""
Write-Host "Aplicacion : http://localhost:5173" -ForegroundColor Green
Write-Host "API salud  : http://localhost:8080/api/salud"
Write-Host "Swagger    : http://localhost:8081/swagger/"
Write-Host "Clave de todas las cuentas: Dev-Passw0rd!2026"

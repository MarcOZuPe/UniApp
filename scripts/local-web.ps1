# Frontend local de UniApp (Vite con proxy a la API).
$ErrorActionPreference = "Stop"
$raiz = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location (Join-Path $raiz "frontend")
$env:UNIAPP_API_TARGET = "http://localhost:8080"
Write-Host "Frontend en http://localhost:5173" -ForegroundColor Cyan
npm run dev

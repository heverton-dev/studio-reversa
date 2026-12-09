@echo off
setlocal
if not exist bin mkdir bin

echo [1/4] Gerando assets graficos do Design System Studio Reversa...
python scripts\gen_installer_assets.py
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [2/4] Gerando recursos PE (.syso) para studio-reversa.exe...
go-winres make --in cmd/server/winres/winres.json --out cmd/server/rsrc --arch amd64
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [3/4] Compilando studio-reversa.exe (Windows GUI sem terminal exposto)...
set CGO_ENABLED=0
go build -trimpath -ldflags="-H=windowsgui -s -w -X main.version=4.0.0" -o bin\studio-reversa.exe .\cmd\server
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [4/4] Empacotando instalador .msi personalizado via WiX 4...
for /f %%P in ('powershell -NoProfile -Command "[int](((Get-Date) - [datetime]'2026-12-01').TotalMinutes / 10)"') do set PATCH=%%P
wix build -d Patch=%PATCH% -ext WixToolset.UI.wixext -arch x64 installer\studio-reversa.wxs -o bin\studio-reversa-4.0.0-x64.msi
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo Build concluido: bin\studio-reversa.exe e bin\studio-reversa-4.0.0-x64.msi

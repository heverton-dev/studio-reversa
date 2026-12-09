@echo off
setlocal
if not exist bin mkdir bin

set /p APPVER=<VERSION
for /f "tokens=* delims= " %%a in ("%APPVER%") do set APPVER=%%a
if "%APPVER%"=="" (
  echo Erro: arquivo VERSION vazio ou ausente.
  exit /b 1
)

echo [1/6] Sincronizando versao unica v%APPVER% em todos os manifestos...
python scripts\sync_version.py
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [2/6] Gerando assets graficos e icones PWA do Design System v%APPVER%...
python scripts\gen_installer_assets.py
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [3/6] Gerando recursos PE (.syso) para studio-reversa.exe...
go-winres make --in cmd/server/winres/winres.json --out cmd/server/rsrc --arch amd64
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [4/6] Compilando studio-reversa.exe v%APPVER% (Windows GUI sem terminal exposto)...
set CGO_ENABLED=0
go build -trimpath -ldflags="-H=windowsgui -s -w -X main.version=%APPVER%" -o bin\studio-reversa.exe .\cmd\server
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [5/6] Empacotando instalador .msi personalizado v%APPVER% via WiX 4...
for %%F in (bin\studio-reversa-*-x64.msi) do del /q "%%F"
wix build -d AppVersion=%APPVER%.0 -ext WixToolset.UI.wixext -arch x64 installer\studio-reversa.wxs -o bin\studio-reversa-%APPVER%-x64.msi
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo [6/6] Gerando pacote universal para Launcher (bin\studio-reversa.zip v%APPVER%)...
python scripts\pack_launcher_zip.py
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%

echo Build concluido (v%APPVER%): bin\studio-reversa.exe, bin\studio-reversa-%APPVER%-x64.msi e bin\studio-reversa.zip

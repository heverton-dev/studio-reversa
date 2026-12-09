@echo off
setlocal
if not exist bin mkdir bin
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w -X main.version=1.0.0" -o bin\studio-reversa.exe .\cmd\server
if %ERRORLEVEL% neq 0 exit /b %ERRORLEVEL%
echo Build local concluido: bin\studio-reversa.exe

@echo off
REM Compilar servidorImagenes.go para Windows (amd64)
set GOOS=windows
set GOARCH=amd64
go build -o srvimgwindows.exe servidorImagenes.go
if %errorlevel% == 0 (
    echo [OK] Compilacion exitosa: srvimgwindows.exe
) else (
    echo [ERROR] Fallo la compilacion
)

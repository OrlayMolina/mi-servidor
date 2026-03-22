@echo off
REM Compilar servidorImagenes.go para Linux (amd64)
set GOOS=linux
set GOARCH=amd64
go build -o srvimglinux servidorImagenes.go
if %errorlevel% == 0 (
    echo [OK] Compilacion exitosa: srvimglinux
) else (
    echo [ERROR] Fallo la compilacion
)

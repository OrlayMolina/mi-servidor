# Servidor de imágenes

## Requisitos

Para ejecutar el proyecto en modo local (sin compilar), es necesario tener instalado:

* Go (Golang)

## Ejecución en local

Para realizar pruebas en el host (máquina local), ejecuta:

```bash
go run servidorImagenes.go 8000 ./fotos
```

## Generar ejecutable

### Linux

```bash
compilarlinux.bat
```

### Windows

```bash
compilarwindows.bat
```

## Ejecución del ejecutable

En Windows y Linux, para ejecutar el servidor es necesario indicar:

* El puerto en el que se ejecutará
* El nombre de la carpeta que contiene las imágenes (ubicada en la raíz del proyecto)
* El template para la pagina web que se mostrará en el navegador template.tmpl

Ejemplo en Linux:

```bash
./srvimglinux 8000 ./fotos
```

Ejemplo en Windows:

```bash
srvimgwindows.exe 8000 ./fotos
```

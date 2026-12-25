@echo off
title Crear NeoDoc
rem Crea NeoDoc.exe (Windows) y NeoDoc-linux (Linux) a partir de NeoDoc.go.
rem Solo hace falta tener Go instalado.

set "ORIGEN=%~dp0"
set "TRABAJO=%TEMP%\neodoc-compilar"

if not exist "%ORIGEN%NeoDoc.go" goto sin_codigo
for %%G in (go.exe) do if "%%~$PATH:G"=="" goto sin_go

set "HACER_WINDOWS=S"
set "HACER_LINUX=S"
if exist "%ORIGEN%NeoDoc.exe" call :preguntar NeoDoc.exe HACER_WINDOWS
if exist "%ORIGEN%NeoDoc-linux" call :preguntar NeoDoc-linux HACER_LINUX
if /i not "%HACER_WINDOWS%"=="S" if /i not "%HACER_LINUX%"=="S" goto cancelado

echo.
echo Compilando. La primera vez puede tardar unos minutos...
if exist "%TRABAJO%" rmdir /s /q "%TRABAJO%"
mkdir "%TRABAJO%"
copy /y "%ORIGEN%NeoDoc.go" "%TRABAJO%\NeoDoc.go" >nul
if not exist "%TRABAJO%\NeoDoc.go" goto error

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
pushd "%TRABAJO%"
go mod init neodoc 2>nul
if errorlevel 1 goto error_dentro
go get golang.org/x/net/html@v0.65.0
if errorlevel 1 goto error_dentro
if /i not "%HACER_WINDOWS%"=="S" goto linux
go run . recursos
if errorlevel 1 goto error_dentro
go build -trimpath -ldflags "-s -w -H windowsgui" -o NeoDoc.exe .
if errorlevel 1 goto error_dentro

:linux
if /i not "%HACER_LINUX%"=="S" goto colocar
set GOOS=linux
go build -trimpath -ldflags "-s -w" -o NeoDoc-linux .
if errorlevel 1 goto error_dentro

:colocar
popd
echo.
if /i "%HACER_WINDOWS%"=="S" call :mover NeoDoc.exe
if /i "%HACER_LINUX%"=="S" call :mover NeoDoc-linux
rmdir /s /q "%TRABAJO%"
goto fin

:preguntar
echo Ya existe %1. Si has escrito algo dentro, vas a perderlo.
set "%2="
set /p "%2=Escribe S para sustituirlo: "
goto :eof

:mover
if exist "%ORIGEN%%1" del /q "%ORIGEN%%1" 2>nul
if exist "%ORIGEN%%1" goto en_uso
move /y "%TRABAJO%\%1" "%ORIGEN%%1" >nul
if not exist "%ORIGEN%%1" goto sin_mover
echo Listo: %1
goto :eof

:en_uso
echo No se pudo sustituir %1. Cierra su ventana, espera unos segundos y vuelve a probar.
goto :eof

:sin_mover
echo No se pudo guardar %1 en esta carpeta.
goto :eof

:sin_go
echo No tienes Go instalado. Se descarga de https://go.dev/dl/
echo Cuando lo instales, vuelve a abrir este archivo.
goto fin

:sin_codigo
echo No se encuentra NeoDoc.go. Tiene que estar en la misma carpeta que este archivo.
goto fin

:cancelado
echo No se ha cambiado nada.
goto fin

:error_dentro
popd
:error
echo.
echo No se pudo compilar. El motivo aparece arriba.

:fin
echo.
pause

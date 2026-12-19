@echo off
setlocal

set "INPUT=%~1"
set "OUTPUT=%~2"

if "%INPUT%"=="" (
    echo Usage: compile.bat fichier.sm [sortie.go]
    exit /b 1
)

if "%OUTPUT%"=="" set "OUTPUT=main.go"

if not exist "out" mkdir out

lg-sm.exe --filename "%INPUT%" --output "%OUTPUT%"

if errorlevel 1 (
    echo Erreur de compilation LG-SM
    exit /b 1
)

cd out

go build -o main.exe "%OUTPUT%"

if errorlevel 1 (
    echo Erreur de compilation Go
    cd ..
    exit /b 1
)

main.exe

cd ..
endlocal

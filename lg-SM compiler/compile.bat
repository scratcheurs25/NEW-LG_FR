
@echo off
setlocal

set "INPUT="
set "OUTPUT="
set "NOGO=0"
set "LIBS=0"
set "ISLIBS=0"

:parse_args
if "%~1"=="" goto args_done

if "%~1"=="--noGoComp" (
    set "NOGO=1"
    shift
    goto parse_args
)


if "%~1"=="--Libs" (
    set "LIBS=1"
    shift
    goto parse_args
)

if "%~1"=="--IsLibs" (
    set "ISLIBS=1"
    shift
    goto parse_args
)

if not defined INPUT (
    set "INPUT=%~1"
    shift
    goto parse_args
)

if not defined OUTPUT (
    set "OUTPUT=%~1"
    shift
    goto parse_args
)

shift
goto parse_args

:args_done

if "%INPUT%"=="" (
    echo Usage: compile.bat fichier.sm [sortie.go] [--noGoComp]
    exit /b 1
)

if "%OUTPUT%"=="" set "OUTPUT=out/main.go"

if not exist "out" mkdir out

if "%ISLIBS%" == "1" goto lgsmlibs
lg-sm.exe --filename "%INPUT%" --output "%OUTPUT%"
goto after
:lgsmlibs
lg-sm.exe --filename "%INPUT%" --output "%OUTPUT%" --Libs
:after

if errorlevel 1 (
    echo Erreur de compilation LG-SM
    exit /b 1
)

if "%NOGO%"=="1" goto nogo


goto continue

:nogo
echo Compilation Go ignoree (--noGoComp)
exit /b 0

:continue
cd out
if "%LIBS%"=="1" goto libs

go build "%OUTPUT%"
goto after
:libs
go build "%OUTPUT%" libs.go

:after

if errorlevel 1 (
    echo Erreur de compilation Go
    cd ..
    exit /b 1
)

main.exe

cd ..
endlocal

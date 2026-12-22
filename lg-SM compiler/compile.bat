
@echo off
setlocal EnableExtensions DisableDelayedExpansion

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
if not defined INPUT (
    echo Usage: compile.bat fichier.sm [sortie.go] [--noGoComp] [--Libs] [--IsLibs]
    exit /b 1
)

if not defined OUTPUT set "OUTPUT=out/main.go"
if not exist "out" mkdir "out"

if "%ISLIBS%"=="1" (
    lg-sm.exe --filename "%INPUT%" --output "%OUTPUT%" --Libs
) else (
    lg-sm.exe --filename "%INPUT%" --output "%OUTPUT%"
)
if errorlevel 1 (
    echo Erreur de compilation LG-SM
    exit /b 1
)

if "%NOGO%"=="1" (
    echo Compilation Go ignoree ^(--noGoComp^)
    exit /b 0
)
if "%ISLIBS%"=="1" exit /b 0

rem Resolve the Go source relative to the same folder as lg-sm.exe.
if "%LIBS%"=="1" (
    go build -o "out\main.exe" "%OUTPUT%" "out/libs.go"
) else (
    go build -o "out\main.exe" "%OUTPUT%"
)
if errorlevel 1 (
    echo Erreur de compilation Go
    exit /b 1
)

rem LG-SM programs use out as their working directory for data files.
pushd "out" || exit /b 1
.\main.exe
set "RESULT=%ERRORLEVEL%"
popd
exit /b %RESULT%

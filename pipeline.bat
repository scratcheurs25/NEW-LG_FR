@echo off
setlocal EnableExtensions DisableDelayedExpansion

if "%~1"=="" goto usage
if not "%~2"=="" goto usage
if /i not "%~x1"==".lfr" goto usage
if not exist "%~f1" goto missing
if exist "%~f1\" goto missing
where.exe go.exe >nul 2>&1 || (
    echo Go est introuvable. Installe Go 1.25.5 ou plus recent et verifie le PATH. 1>&2
    exit /b 1
)

rem Chaque execution dispose de ses propres fichiers intermediaires.
if not defined TEMP goto temp_error
set "work=%TEMP%\lgfr-%RANDOM%-%RANDOM%"
mkdir "%work%" 2>nul || goto temp_error

rem Utiliser les sources actuelles et masquer les traces des compilateurs.
set "step=LG-FR vers LG-SM"
go -C "%~dp0lg-FR compiler" run LG-FR.go --filename "%~f1" --output "%work%\programme.sm" >nul
if errorlevel 1 goto failed

set "step=LG-SM vers Go"
go -C "%~dp0lg-SM compiler" run lg-sm.go --filename "%work%\programme.sm" --output "%work%\programme.go" >nul
if errorlevel 1 goto failed

set "step=Go vers executable"
go -C "%~dp0lg-SM compiler" build -o "%work%\programme.exe" "%work%\programme.go"
if errorlevel 1 goto failed

rem Garder le terminal et le dossier de lancement pour le programme.
"%work%\programme.exe"
set "result=%errorlevel%"
goto cleanup

:failed
set "result=%errorlevel%"
echo Echec de la compilation LG-FR ^(%step%^). 1>&2

:cleanup
for %%F in (programme.sm programme.go programme.exe) do if exist "%work%\%%F" del /q "%work%\%%F"
rmdir "%work%"
exit /b %result%

:usage
echo Utilisation : pipeline.bat "chemin\programme.lfr" 1>&2
exit /b 2

:missing
echo Fichier LG-FR introuvable : "%~f1" 1>&2
exit /b 2

:temp_error
echo Impossible de creer le dossier temporaire de compilation. 1>&2
exit /b 1

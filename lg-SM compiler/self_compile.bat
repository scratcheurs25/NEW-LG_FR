@echo off
setlocal
cd /d "%~dp0" || exit /b 1

rem Definition des variables
set "SOURCE=self_hosting/generator.sm"
set "OUTPUT=generator\generator.go"
set "BACKUP=%OUTPUT%.bak"

rem Verification du fichier source
if not exist "%SOURCE%" (
    echo ERREUR - generator.sm introuvable
    exit /b 1
)

rem Ne pas ecraser une ancienne sauvegarde
if exist "%BACKUP%" (
    echo ERREUR - Sauvegarde deja presente
    exit /b 1
)

rem Sauvegarde du generateur actuel
copy /b /y "%OUTPUT%" "%BACKUP%" >nul
if errorlevel 1 exit /b 1

rem Compilation LG-SM
echo [1/2] Compilation de generator.sm

lg-sm.exe --filename "%SOURCE%" --output "%OUTPUT%" --package generator --Libs

if errorlevel 1 goto :restaurer

rem Compilation Go
echo [2/2] Compilation de LG-SM

go build -o lg-sm.exe lg-sm.go

if errorlevel 1 goto :restaurer

rem Suppression de la sauvegarde devenue inutile
del /q "%BACKUP%"

echo Compilation reussie !
exit /b 0

:restaurer
set "rc=%errorlevel%"

echo La compilation a echoue !
echo Restauration du generateur...

move /y "%BACKUP%" "%OUTPUT%" >nul

if errorlevel 1 (
    echo ERREUR - Restauration impossible
) else (
    echo Ancien generateur restaure !
)

exit /b %rc%

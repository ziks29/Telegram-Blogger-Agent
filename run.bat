@echo off
REM Telegram Blogger Agent - Windows Launcher
REM Quick commands for Windows users (alternative to Makefile)

if "%1"=="" goto help
if "%1"=="help" goto help
if "%1"=="build" goto build
if "%1"=="clean" goto clean
if "%1"=="run-web" goto run-web
if "%1"=="run-console" goto run-console
if "%1"=="run-api" goto run-api
if "%1"=="dev" goto dev
if "%1"=="dev-console" goto dev-console
if "%1"=="dev-api" goto dev-api
if "%1"=="install-air" goto install-air
if "%1"=="deps" goto deps
goto help

:help
echo Telegram Blogger Agent - Available Commands
echo.
echo Build:
echo   run.bat build          - Build the application
echo   run.bat clean          - Remove built binaries
echo.
echo Run (Production):
echo   run.bat run-web        - Run web UI + API
echo   run.bat run-console    - Run console mode
echo   run.bat run-api        - Run API only
echo.
echo Development (Hot Reload with Air):
echo   run.bat dev            - Dev mode with Web UI (recommended)
echo   run.bat dev-console    - Dev mode with console
echo   run.bat dev-api        - Dev mode with API only
echo.
echo Setup:
echo   run.bat install-air    - Install Air for hot reload
echo   run.bat deps           - Download Go dependencies
goto end

:build
echo Building blogger-agent.exe...
go build -o blogger-agent.exe main.go
if %errorlevel% equ 0 (
    echo ✅ Built: blogger-agent.exe
) else (
    echo ❌ Build failed
)
goto end

:clean
echo Cleaning build artifacts...
if exist blogger-agent.exe del blogger-agent.exe
if exist blogger-server.exe del blogger-server.exe
if exist tmp rmdir /s /q tmp
if exist build-errors.log del build-errors.log
echo ✅ Cleaned
goto end

:run-web
call :build
if %errorlevel% equ 0 (
    echo Starting Web UI + API...
    blogger-agent.exe web api webui
)
goto end

:run-console
call :build
if %errorlevel% equ 0 (
    echo Starting console mode...
    blogger-agent.exe console
)
goto end

:run-api
call :build
if %errorlevel% equ 0 (
    echo Starting API server...
    blogger-agent.exe web api
)
goto end

:dev
echo Starting development mode with Web UI...
echo URL: http://localhost:8080
air -c .air.web.toml
goto end

:dev-console
echo Starting development mode with console...
air -c .air.toml
goto end

:dev-api
echo Starting development mode with API...
echo API: http://localhost:8080/api
air -c .air.api.toml
goto end

:install-air
echo Installing Air...
go install github.com/air-verse/air@latest
if %errorlevel% equ 0 (
    echo ✅ Air installed. Run 'run.bat dev' to start
) else (
    echo ❌ Failed to install Air
)
goto end

:deps
echo Downloading dependencies...
go mod download
go mod tidy
echo ✅ Dependencies updated
goto end

:end

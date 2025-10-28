@echo off
echo Setting up Transfer Service for local development...
echo.

REM Check if .env file exists
if not exist .env (
    echo Creating .env file from template...
    copy .env.example .env
    echo .env file created. Please edit it with your database settings.
    echo.
) else (
    echo .env file already exists.
    echo.
)

REM Run database migrations
echo Running database migrations...
go run cmd/migrate/main.go
if errorlevel 1 (
    echo Failed to run migrations
    pause
    exit /b 1
)

echo.
echo Setup completed successfully!
echo.
echo To start the server, run:
echo   go run cmd/server/main.go
echo.
echo Or use make commands:
echo   make dev    (run migrations + start server)
echo   make run    (start server only)
echo   make test   (run tests)
echo.
pause
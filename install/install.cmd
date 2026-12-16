@echo off
rem triagem installer: double-click. Runs install.ps1 without changing the system execution policy.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
if errorlevel 1 echo.& echo Installation failed; see the message above.
echo.
pause

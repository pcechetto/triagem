@echo off
rem Instalador da triagem: dois cliques. Roda install.ps1 sem mudar a politica de execucao do sistema.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
if errorlevel 1 echo.& echo A instalacao falhou; veja a mensagem acima.
echo.
pause

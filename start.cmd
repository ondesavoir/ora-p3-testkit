@echo off
cd /d "%~dp0"
ora-p3.exe
if errorlevel 1 pause

@echo off
setlocal
cd /d "%~dp0"
if /I "%~1"=="start" goto start
if /I "%~1"=="test" goto test
if /I "%~1"=="stop" goto stop
if /I "%~1"=="ledger" goto ledger
echo Usage: lab.cmd start ^| test ^| ledger ^| stop
exit /b 2
:start
wsl.exe --exec /bin/bash wsl/start.sh
if errorlevel 1 exit /b 1
echo START PASS
exit /b 0
:test
wsl.exe --exec /bin/bash wsl/roundtrip.sh
if errorlevel 1 exit /b 1
echo ROUNDTRIP PASS private=17 company=11 duplicates=2
exit /b 0
:ledger
echo gateway_private plugin_private plugin_company probes missing
wsl.exe --exec /bin/bash wsl/ledger.sh
exit /b %errorlevel%
:stop
wsl.exe --exec /bin/bash wsl/stop.sh
if errorlevel 1 exit /b 1
echo STOP PASS

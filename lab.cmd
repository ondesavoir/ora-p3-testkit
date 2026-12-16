@echo off
setlocal
cd /d "%~dp0"
if /I "%~1"=="cache-check" goto cachecheck
if /I "%~1"=="cache-http" goto cachehttp
if /I "%~1"=="cache" goto cache
if /I "%~1"=="live-http" goto livehttp
if /I "%~1"=="live" goto live
if /I "%~1"=="live-check" goto livecheck
if /I "%~1"=="desktop" goto desktop
if /I "%~1"=="p3" goto p3
if /I "%~1"=="policy" goto policy
if /I "%~1"=="real-one" goto one
if /I "%~1"=="route" goto route
if /I "%~1"=="usage" goto usage
if /I "%~1"=="strict" goto strict
if /I "%~1"=="replay" goto replay
if /I "%~1"=="real" goto real
if /I "%~1"=="project" goto matrix
if /I "%~1"=="project-model" goto model
if /I "%~1"=="project-url" goto url
if /I "%~1"=="project-key" goto key
if /I "%~1"=="project-all" goto project
if /I "%~1"=="cancel3" goto triple
if /I "%~1"=="cancel" goto cancel
if /I "%~1"=="trace" goto trace
if /I "%~1"=="fault-cli" goto faultcli
if /I "%~1"=="fault" goto fault
if /I "%~1"=="no-replay" goto noreplay
if /I "%~1"=="refuse" goto refuse
if /I "%~1"=="managed" goto managed
if /I "%~1"=="setup" goto setup
if /I "%~1"=="verify" goto verify
if /I "%~1"=="start" goto start
if /I "%~1"=="test" goto test
if /I "%~1"=="stop" goto stop
if /I "%~1"=="ledger" goto ledger
echo Usage: lab.cmd cache-check ^| cache-http ^| cache ^| live-check ^| live ^| live-http ^| desktop ^| p3 ^| setup ^| verify ^| trace ^| fault-cli ^| fault ^| no-replay ^| refuse ^| managed ^| policy ^| real-one ^| usage ^| route ^| strict ^| replay ^| real ^| project ^| project-model ^| project-url ^| project-key ^| project-all ^| cancel ^| cancel3 ^| start ^| test ^| ledger ^| stop
exit /b 2
:cachecheck
wsl.exe --exec python3 -B wsl/live.py --cache-self
exit /b %errorlevel%
:cachehttp
wsl.exe --exec python3 -B wsl/live.py --cache-http
exit /b %errorlevel%
:cache
wsl.exe --exec python3 -B wsl/live.py --cache
exit /b %errorlevel%
:livecheck
wsl.exe --exec python3 -B wsl/live.py --self
exit /b %errorlevel%
:livehttp
wsl.exe --exec python3 -B wsl/live.py --http
exit /b %errorlevel%
:live
wsl.exe --exec python3 -B wsl/live.py
exit /b %errorlevel%
:desktop
echo ORA-P3/1.0.19 DESKTOP
wsl.exe --exec python3 wsl/stack.py fresh
if errorlevel 1 goto starterror
wsl.exe --exec python3 wsl/stack.py baseline desktop
if errorlevel 1 goto managederror
ora-p3.exe --desktop-lab "%~2"
set "rc=%errorlevel%"
wsl.exe --exec python3 wsl/stack.py desktop
if errorlevel 1 set "rc=1"
call :stop
if errorlevel 1 goto starterror
echo END
exit /b %rc%
:p3
set "failed=0"
for %%G in (managed trace fault no-replay refuse real fault-cli cancel) do (
  call "%~f0" %%G
  if errorlevel 1 set "failed=1"
)
exit /b %failed%
:policy
echo ORA-P3/1.0.19 POLICY
wsl.exe --exec python3 wsl/stack.py fresh
if errorlevel 1 goto starterror
wsl.exe --exec python3 wsl/stack.py policy
if errorlevel 1 goto managederror
ora-p3.exe --lab-policy
set "policyrc=%errorlevel%"
call :stop
if errorlevel 1 goto starterror
echo END
exit /b %policyrc%
:one
set "scenario=real-one"
goto labcli
:route
set "scenario=route"
goto labcli
:usage
set "scenario=usage"
goto labcli
:strict
set "scenario=strict"
goto labcli
:replay
set "scenario=replay"
goto labcli
:real
set "scenario=real"
goto labcli
:matrix
set "failed=0"
for %%G in (project-model project-url project-key project-all) do (
  call "%~f0" %%G
  if errorlevel 1 set "failed=1"
)
exit /b %failed%
:model
set "scenario=project-model"
goto labcli
:url
set "scenario=project-url"
goto labcli
:key
set "scenario=project-key"
goto labcli
:faultcli
set "scenario=fault-cli"
goto labcli
:triple
set "scenario=cancel3"
goto labcli
:project
set "scenario=project-all"
goto labcli
:cancel
set "scenario=cancel"
:labcli
echo ORA-P3/1.0.19 CLI %scenario%
wsl.exe --exec python3 wsl/stack.py fresh
if errorlevel 1 goto starterror
wsl.exe --exec python3 wsl/stack.py baseline %scenario%
if errorlevel 1 goto managederror
ora-p3.exe --lab-cli %scenario%
set "clirc=%errorlevel%"
wsl.exe --exec python3 wsl/stack.py inspect %scenario% %clirc%
if errorlevel 1 goto managederror
if not "%clirc%"=="0" goto managederror
call :stop
if errorlevel 1 goto starterror
echo END
exit /b 0
:trace
set "P3_MOCK_CASE=trace"
goto mocklab
:fault
set "P3_MOCK_CASE=fault"
goto mocklab
:noreplay
set "P3_MOCK_CASE=no-replay"
goto mocklab
:refuse
set "P3_MOCK_CASE=refuse"
goto mocklab
:managed
set "P3_MOCK_CASE=managed"
:mocklab
echo ORA-P3/1.0.19 MOCK %P3_MOCK_CASE%
wsl.exe --exec python3 wsl/stack.py fresh
if errorlevel 1 goto starterror
wsl.exe --exec python3 wsl/stack.py baseline %P3_MOCK_CASE%
if errorlevel 1 goto managederror
ora-p3.exe --managed-lab
if errorlevel 1 goto managederror
if "%P3_MOCK_CASE%"=="managed" (
wsl.exe --exec python3 wsl/stack.py reconcile
) else (
wsl.exe --exec python3 wsl/stack.py mockcheck %P3_MOCK_CASE%
)
if errorlevel 1 goto managederror
call :stop
if errorlevel 1 goto starterror
echo END
exit /b 0
:managederror
call :stop
:starterror
echo MANAGED FAIL
echo END
exit /b 1
:setup
wsl.exe --exec /bin/bash wsl/setup.sh
exit /b %errorlevel%
:verify
wsl.exe --exec python3 wsl/verify.py
exit /b %errorlevel%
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
exit /b 0

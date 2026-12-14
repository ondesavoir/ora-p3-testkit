$ErrorActionPreference = "Stop"
Set-Location -LiteralPath $PSScriptRoot
$actual = (Get-FileHash -Algorithm SHA256 .\ora-p3.exe).Hash
if ($actual -ne (Get-Content .\SHA256SUMS -Raw).Trim().Split(' ')[0]) {throw "Checksum mismatch"}
& .\ora-p3.exe

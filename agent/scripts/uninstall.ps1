# Probe Agent Windows Uninstaller
$ErrorActionPreference = "SilentlyContinue"
Write-Host "=== Probe Agent Windows Uninstaller ==="
Unregister-ScheduledTask -TaskName "ProbeAgent" -Confirm:$false
Remove-Item -Recurse -Force "C:\Program Files\ProbeAgent"
Remove-Item -Recurse -Force "C:\ProgramData\ProbeAgent"
Write-Host "=== Agent uninstalled successfully ==="

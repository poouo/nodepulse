# NodePulse Agent Windows Installer
$ErrorActionPreference = "Stop"
Write-Host "=== NodePulse Agent Windows Installer ==="
$AgentDir = "C:\Program Files\ProbeAgent"
$ConfigDir = "C:\ProgramData\ProbeAgent"
$PanelUrl = "{{PANEL_URL}}"
$ServerId = "{{SERVER_ID}}"

New-Item -ItemType Directory -Force -Path $AgentDir, $ConfigDir | Out-Null

Write-Host "Downloading agent binary..."
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
Invoke-WebRequest -Uri "$PanelUrl/api/agent/binary/windows-amd64" -OutFile "$AgentDir\probe-agent.exe"

Write-Host "Fetching API key..."
try {
    $serverInfo = Invoke-RestMethod -Uri "$PanelUrl/api/servers/$ServerId"
    $apiKey = $serverInfo.server.api_key
} catch {
    Write-Host "Warning: Could not auto-fetch API key. Configure manually in $ConfigDir\config.json"
    $apiKey = ""
}

$config = @{
    panel_url = $PanelUrl
    api_key = $apiKey
    poll_interval = 2
    heartbeat_interval = 30
} | ConvertTo-Json
$config | Set-Content "$ConfigDir\config.json"

$action = New-ScheduledTaskAction -Execute "$AgentDir\probe-agent.exe" -Argument "-config `"$ConfigDir\config.json`""
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -LogonType ServiceAccount -RunLevel Highest
Register-ScheduledTask -TaskName "ProbeAgent" -Action $action -Trigger $trigger -Principal $principal -Force | Out-Null
Start-ScheduledTask -TaskName "ProbeAgent"

Write-Host "=== Agent installed and started! ==="
Write-Host "Check Task Scheduler for 'ProbeAgent' task"

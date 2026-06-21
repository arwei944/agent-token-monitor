$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$exe = Join-Path $root 'agent-token-monitor.exe'
if (-not (Test-Path $exe)) {
  Push-Location $root
  go build -o agent-token-monitor.exe .
  Pop-Location
}
Get-Process -Name 'agent-token-monitor' -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1
$action = New-ScheduledTaskAction -Execute $exe -WorkingDirectory $root -Argument '-addr :8092'
$trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -ExecutionTimeLimit (New-TimeSpan -Days 3650)
Register-ScheduledTask -TaskName 'AgentTokenMonitor' -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Start-Process -FilePath $exe -WorkingDirectory $root -ArgumentList '-addr :8092' -WindowStyle Hidden
Write-Host 'AgentTokenMonitor: task registered + process started'
Write-Host 'URL: http://127.0.0.1:8092/'
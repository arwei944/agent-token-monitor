$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$exe = Join-Path $root 'agent-token-monitor.exe'
if (-not (Test-Path $exe)) {
  Push-Location $root
  go build -o agent-token-monitor.exe .
  Pop-Location
}
$action = New-ScheduledTaskAction -Execute $exe -WorkingDirectory $root
$trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable
Register-ScheduledTask -TaskName 'AgentTokenMonitor' -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Write-Host "Registered scheduled task: AgentTokenMonitor"
Write-Host "URL: http://127.0.0.1:8092/"
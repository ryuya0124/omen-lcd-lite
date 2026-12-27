<# Removes what Install.ps1 added. The settings in %APPDATA%\omen-lcd-lite are kept. #>
$ErrorActionPreference = 'Stop'
$me = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if (-not $me.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    $p = Start-Process (Get-Process -Id $PID).Path '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "`"$PSCommandPath`"" -Verb RunAs -WindowStyle Hidden -Wait -PassThru
    exit $p.ExitCode
}
$target = "$env:ProgramFiles\omen-lcd-lite"
if (Test-Path "$target\omen-lcd-lite.exe") {
    Start-Process "$target\omen-lcd-lite.exe" stop -WindowStyle Hidden -Wait
    Start-Sleep -Seconds 2 # lets it resume a helper it has paused
}
Unregister-ScheduledTask -TaskName 'OMEN LCD Lite' -Confirm:$false -ErrorAction SilentlyContinue
foreach ($p in "$env:ProgramData\Microsoft\Windows\Start Menu\Programs\OMEN LCD Lite.lnk", "$env:ProgramData\omen-lcd-lite", $target) {
    if (Test-Path -LiteralPath $p) { Remove-Item -LiteralPath $p -Recurse -Force }
}

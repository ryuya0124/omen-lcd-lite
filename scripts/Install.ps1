<#
.SYNOPSIS
Installs omen-lcd-lite and starts it at logon with administrator rights.
.DESCRIPTION
Asks for elevation once. Everything that runs elevated is kept in Program Files,
which only administrators can change. Uninstall.ps1 undoes all of it.
#>
param(
    [string]$UserSid = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value,
    [string]$Engine = "$PSScriptRoot\..\omen-lcd-lite.exe",
    [string]$Ui = "$PSScriptRoot\..\ui\bin\Release\net11.0-windows10.0.26100.0\win-x64"
)
$ErrorActionPreference = 'Stop'
$taskName = 'OMEN LCD Lite'
$target = "$env:ProgramFiles\omen-lcd-lite"
$data = "$env:ProgramData\omen-lcd-lite"

foreach ($p in $Engine, "$Ui\OmenLcdLite.Settings.exe") {
    if (-not (Test-Path -LiteralPath $p)) { throw "Build first, missing: $p" }
}
$Engine = (Resolve-Path -LiteralPath $Engine).Path
$Ui = (Resolve-Path -LiteralPath $Ui).Path

$me = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if (-not $me.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    $list = '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "`"$PSCommandPath`"", '-UserSid', $UserSid, '-Engine', "`"$Engine`"", '-Ui', "`"$Ui`""
    $p = Start-Process (Get-Process -Id $PID).Path $list -Verb RunAs -WindowStyle Hidden -Wait -PassThru
    if (Test-Path "$data\install.txt") { Get-Content "$data\install.txt" }
    exit $p.ExitCode
}

function Reset-Folder([string]$path) {
    # Start clean, so that nothing prepared by another user is kept.
    if (Test-Path -LiteralPath $path) {
        if ((Get-Item -LiteralPath $path -Force).LinkType) { throw "$path is a link" }
        Remove-Item -LiteralPath $path -Recurse -Force
    }
    $null = New-Item -ItemType Directory $path
    & "$env:SystemRoot\System32\icacls.exe" $path /inheritance:r /grant '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX' | Out-Null
    if ($LASTEXITCODE) { throw "icacls failed for $path" }
}

$log = [Collections.Generic.List[string]]::new()
$code = 0
try {
    Reset-Folder $data

    # Stop a running copy; the mutex allows only one.
    Start-Process $Engine stop -WindowStyle Hidden -Wait
    for ($i = 0; $i -lt 20 -and (Get-Process omen-lcd-lite -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 250 }

    Reset-Folder $target
    Copy-Item -LiteralPath $Engine "$target\omen-lcd-lite.exe"
    Copy-Item -LiteralPath $Ui "$target\ui" -Recurse
    Copy-Item -LiteralPath "$PSScriptRoot\Uninstall.ps1" $target

    $user = ([Security.Principal.SecurityIdentifier]$UserSid).Translate([Security.Principal.NTAccount]).Value
    $action = New-ScheduledTaskAction -Execute "$target\omen-lcd-lite.exe" -Argument "run --status-file `"$data\status.txt`"" -WorkingDirectory $target
    $trigger = New-ScheduledTaskTrigger -AtLogOn -User $user
    $trigger.Delay = 'PT20S'
    $principal = New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Highest
    $settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
    $null = Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force
    # The user may start and query the task without elevation, but not change it.
    $service = New-Object -ComObject Schedule.Service
    $service.Connect()
    $service.GetFolder('\').GetTask($taskName).SetSecurityDescriptor("D:P(A;;FA;;;BA)(A;;FA;;;SY)(A;;FRFX;;;$UserSid)", 0)

    $link = (New-Object -ComObject WScript.Shell).CreateShortcut("$env:ProgramData\Microsoft\Windows\Start Menu\Programs\OMEN LCD Lite.lnk")
    $link.TargetPath = "$target\ui\OmenLcdLite.Settings.exe"
    $link.WorkingDirectory = "$target\ui"
    $link.Save()

    Start-ScheduledTask -TaskName $taskName
    Start-Sleep -Seconds 8
    $log.Add("INSTALLED $target")
    $log.Add('STATUS ' + (Get-Content "$data\status.txt" -Raw -ErrorAction SilentlyContinue))
} catch {
    $code = 1
    $log.Add("FAILED $($_.Exception.Message) (line $($_.InvocationInfo.ScriptLineNumber))")
}
if (Test-Path $data) { $log | Out-File "$data\install.txt" -Encoding utf8 }
exit $code

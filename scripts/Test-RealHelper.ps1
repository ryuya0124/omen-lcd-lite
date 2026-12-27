<#
.SYNOPSIS
Checks "--on-helper suspend" against HP's real helper.
.DESCRIPTION
Expects the helper to be suspended already. It runs for a few seconds in total
and is suspended again at the end, whatever happens. Commands that piled up while it
was suspended are carried out then, "Sleep" for example turns the screen off.
Look at the LCD afterwards: successful sending does not prove a visible picture.
#>
param(
    [Parameter(Mandatory)][string]$Engine,
    [string]$Status = "$env:TEMP\omen-lcd-lite-helper-test.txt",
    [string]$AudioState = "$env:LOCALAPPDATA\LineInputLowLatency\state.json"
)
$ErrorActionPreference = 'Stop'
Add-Type -Namespace Win -Name Nt -MemberDefinition @'
[DllImport("ntdll.dll")] public static extern int NtSuspendProcess(IntPtr p);
[DllImport("ntdll.dll")] public static extern int NtResumeProcess(IntPtr p);
[DllImport("kernel32.dll")] public static extern bool QueryProcessCycleTime(IntPtr p, out ulong cycles);
'@
$helper = Get-Process OMENLCDDisplayHelper
$handle = $helper.Handle
# Thread states are misleading: a suspended thread can still show a kernel wait.
function Test-Suspended {
    [uint64]$a = 0; [uint64]$b = 0
    $null = [Win.Nt]::QueryProcessCycleTime($handle, [ref]$a)
    Start-Sleep -Milliseconds 600
    $null = [Win.Nt]::QueryProcessCycleTime($handle, [ref]$b)
    $b - $a -lt 1000000
}
function Wait-State([bool]$suspended, [int]$ms) {
    $w = [Diagnostics.Stopwatch]::StartNew()
    while ((Test-Suspended) -ne $suspended) {
        if ($w.ElapsedMilliseconds -gt $ms) { return "NO after $ms ms" }
    }
    "yes after $($w.ElapsedMilliseconds) ms"
}
function Show([string]$what) {
    $a = if (Test-Path $AudioState) { Get-Content $AudioState -Raw | ConvertFrom-Json }
    '{0:HH:mm:ss.f} {1} | {2} | late={3} resync={4} queue={5:n0}' -f (Get-Date), $what, "$(Get-Content $Status -ErrorAction SilentlyContinue)", $a.lateOutput, $a.resyncs, $a.queueMs
}
$run = "run --on-helper suspend --status-file `"$Status`""
if (-not (Test-Suspended)) { throw 'the helper is not suspended' }
$mine = $false # whether this script holds a suspension of its own
try {
    $cpu = $helper.TotalProcessorTime
    $p = Start-Process $Engine $run -PassThru
    Start-Sleep 6
    Show 'engine started, helper suspended by someone else'

    $null = [Win.Nt]::NtResumeProcess($handle)
    Show "helper resumed; paused by the engine: $(Wait-State $true 8000)"
    Start-Sleep 2
    Show 'display after the pause'

    $p.Kill()
    Show "engine killed; helper continues by itself: $(Wait-State $false 3000)"
    $p = Start-Process $Engine $run -PassThru
    Show "engine started beside a running helper; paused: $(Wait-State $true 8000)"
    Start-Sleep 2
    Show 'display after the pause'

    $null = [Win.Nt]::NtSuspendProcess($handle); $mine = $true
    Start-Process $Engine stop -Wait
    Start-Sleep 1
    Show "engine stopped; helper kept suspended by this script: $(Test-Suspended)"
    $helper.Refresh()
    "helper CPU used in the test: $(($helper.TotalProcessorTime - $cpu).TotalMilliseconds) ms"
} finally {
    if (-not $mine) { $null = [Win.Nt]::NtSuspendProcess($handle) }
    if ($p -and -not $p.HasExited) { Start-Process $Engine stop -Wait }
}

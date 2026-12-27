<#
.SYNOPSIS
Measures CPU time and writes of processes from their kernel counters. Read-only.
.DESCRIPTION
The write counters contain every WriteFile: disk, pipes and USB HID alike.
Protected processes such as MsMpEng may show no counters without elevation.
.EXAMPLE
.\Measure.ps1 omen-lcd-lite, OMENLCDDisplayHelper, dwm -Seconds 60
#>
param([Parameter(Mandatory)][string[]]$Name, [int]$Seconds = 60)
function Get-Counters {
    Get-CimInstance Win32_Process | Where-Object { [IO.Path]::GetFileNameWithoutExtension($_.Name) -in $Name }
}
$watch = [Diagnostics.Stopwatch]::StartNew()
$before = @{}
Get-Counters | ForEach-Object { $before[$_.ProcessId] = $_ }
Start-Sleep -Seconds $Seconds
$after = Get-Counters
$s = $watch.Elapsed.TotalSeconds
foreach ($b in $after) {
    $a = $before[$b.ProcessId]
    if (-not $a) { continue }
    [pscustomobject]@{
        Name         = $b.Name
        Id           = $b.ProcessId
        CpuPercent   = [Math]::Round((($b.KernelModeTime + $b.UserModeTime) - ($a.KernelModeTime + $a.UserModeTime)) / 1e5 / $s, 2) # of one thread
        WriteKBps    = [Math]::Round(($b.WriteTransferCount - $a.WriteTransferCount) / 1e3 / $s, 1)
        WriteOpsPerS = [Math]::Round(($b.WriteOperationCount - $a.WriteOperationCount) / $s, 1)
        PrivateMB    = [Math]::Round($b.PrivatePageCount / 1MB, 1)
    }
}

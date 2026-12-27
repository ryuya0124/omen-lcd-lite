<#
.SYNOPSIS
Compares the audio of LineInputLowLatency with and without the LCD program.
.DESCRIPTION
Alternates between a pause and a run, so that other load on the PC hits both.
Counts late output, resyncs and stalls: moments in which the queue grew by more
than 12 ms. Choose a length that does not divide the rhythm of other stalls on
the PC, or they always hit the same side. It ends early when late output or resyncs grow during a run.
.EXAMPLE
.\Compare-Audio.ps1 .\omen-lcd-lite.exe '--fps 30 --template reactor'
#>
param([Parameter(Mandatory)][string]$Exe, [string]$Arguments = '--fps 30 --every-frame', [int]$Rounds = 6, [int]$Seconds = 45,
    [string]$State = "$env:LOCALAPPDATA\LineInputLowLatency\state.json")
$self = Get-Process -Id $PID
$self.PriorityClass = 'BelowNormal'
function Read-State { try { [IO.File]::ReadAllText($State) | ConvertFrom-Json } catch { $null } }
$status = Join-Path ([IO.Path]::GetTempPath()) 'omen-lcd-lite-compare.txt'
for ($i = 0; $i -lt 2 * $Rounds; $i++) {
    $run = $i % 2 -eq 1
    if ($run) {
        $p = Start-Process $Exe "run $Arguments --idle-off 0 --max-time ${Seconds}s --status-file `"$status`"" -PassThru
        $null = $p.Handle
    }
    $clock = [Diagnostics.Stopwatch]::StartNew()
    $first = $last = Read-State
    $begin = Get-Date
    $stalls = @(); $most = 0; $sum = 0; $n = 0
    while ($clock.Elapsed.TotalSeconds -lt $Seconds) {
        Start-Sleep -Milliseconds 200
        $s = Read-State
        if (-not $s) { continue }
        if ($s.queueMs - $last.queueMs -gt 12) { $stalls += '{0:HH:mm:ss}={1:N0}ms' -f (Get-Date), $s.queueMs }
        $most = [Math]::Max($most, $s.queueMs); $sum += $s.queueMs; $n++
        $last = $s
    }
    $end = ''
    $cpu = 0
    if ($run) {
        if (-not $p.WaitForExit(5000)) { $p.Kill() }
        $cpu = 100 * $p.TotalProcessorTime.TotalSeconds / $Seconds
        $end = [IO.File]::ReadAllText($status).Trim() -replace '^\S+ ' -replace ' (packets|yields|pauses|darkened|maxSensor)=\S+'
    }
    $late = $last.lateOutput - $first.lateOutput
    $resync = $last.resyncs - $first.resyncs
    '{0:HH:mm:ss} {1} late+{2} resync+{3} stalls={4} queue avg={5:N1} max={6:N1} cpu={7:N2}% {8} {9}' -f $begin, ($run ? 'RUN  ' : 'PAUSE'), $late, $resync, $stalls.Count, ($sum / [Math]::Max($n, 1)), $most, $cpu, ($stalls -join ','), $end
    if ($run -and $late + $resync -gt 0) { 'STOPPED: audio got worse during a run'; break }
}
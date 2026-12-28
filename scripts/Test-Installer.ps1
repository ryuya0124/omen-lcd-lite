<#
.SYNOPSIS
Installs, updates and removes the program on a throw-away PC and checks the result.
.DESCRIPTION
Uses a stand-in for HP's helper. Refuses to run outside GitHub Actions, because
it would replace a real installation.
#>
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'
if (-not $env:GITHUB_ACTIONS) { throw 'only for a throw-away PC' }
Add-Type -Namespace Win -Name Nt -MemberDefinition '[DllImport("ntdll.dll")] public static extern int NtSuspendProcess(IntPtr p);'
$app = "$env:ProgramFiles\omen-lcd-lite"
$data = "$env:ProgramData\omen-lcd-lite"
$config = "$env:APPDATA\omen-lcd-lite"
$link = "$env:ProgramData\Microsoft\Windows\Start Menu\Programs\OMEN LCD Lite.lnk"
Add-Type -Namespace Win -Name Shell -MemberDefinition '[DllImport("shell32.dll", CharSet = CharSet.Unicode)] public static extern uint ExtractIconEx(string file, int index, IntPtr[] large, IntPtr[] small, uint count);'
$script:failed = 0
function Check([string]$what, [bool]$ok) {
    if (-not $ok) { $script:failed++ }
    '{0} {1}' -f $(if ($ok) { 'ok  ' } else { 'FAIL' }), $what
}
function Invoke-Setup([string]$file, [string[]]$options) {
    $log = "$env:RUNNER_TEMP\setup-$([IO.Path]::GetRandomFileName()).log"
    $p = Start-Process $file (@('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/LOG=`"$log`"") + $options) -Wait -PassThru
    if ($p.ExitCode) { Get-Content $log -Tail 40 | Out-Host }
    $p.ExitCode
}
function Wait-Until([scriptblock]$test, [int]$seconds = 20) {
    for ($i = 0; $i -lt $seconds * 2; $i++) { if (& $test) { return $true }; Start-Sleep -Milliseconds 500 }
    $false
}
function Get-Task { Get-ScheduledTask 'OMEN LCD Lite' -ErrorAction SilentlyContinue }
function Uninstall {
    # The uninstaller continues from a copy of itself, so wait for the files.
    $code = Invoke-Setup "$app\unins000.exe"
    Check "uninstaller exit code $code" ($code -eq 0)
    Check 'program folder removed' (Wait-Until { -not (Test-Path $app) })
    Check 'task removed' (-not (Get-Task))
    Check 'shared data removed' (-not (Test-Path $data))
    Check 'shortcut removed' (-not (Test-Path $link))
    Check 'no process left' (-not (Get-Process omen-lcd-lite, OmenLcdLite.Settings -ErrorAction SilentlyContinue))
}

$fakeExe = "$env:RUNNER_TEMP\OMENLCDDisplayHelper.exe"
Copy-Item "$env:SystemRoot\System32\ping.exe" $fakeExe
$fake = Start-Process $fakeExe '-t -w 200 127.0.0.1' -WindowStyle Hidden -PassThru
function Test-FakeSuspended {
    $fake.Refresh()
    @($fake.Threads | Where-Object { $_.ThreadState -eq 'Wait' -and $_.WaitReason -eq 'Suspended' }).Count * 2 -gt $fake.Threads.Count
}

'== PC without the LCD'
$log = "$env:RUNNER_TEMP\refused.log"
$p = Start-Process $Setup '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/LOG=`"$log`"" -Wait -PassThru
Check "setup refuses (exit code $($p.ExitCode))" ($p.ExitCode -ne 0)
Check 'nothing installed' (-not (Test-Path $app) -and -not (Get-Task))

'== first installation'
$code = Invoke-Setup $Setup '/HELPER=suspend', '/NOLCD=1'
Check "setup exit code $code" ($code -eq 0)
Check 'engine installed' (Test-Path "$app\omen-lcd-lite.exe")
Check '.NET runtime included' (Test-Path "$app\ui\coreclr.dll")
Check 'choice stored' ((Get-Content "$app\defaults.json" -Raw | ConvertFrom-Json).'on-helper' -eq 'suspend')
$task = Get-Task
Check 'task runs elevated' ($task.Principal.RunLevel -eq 'Highest')
Check 'task starts 20 s after logon' ($task.Triggers[0].CimClass.CimClassName -eq 'MSFT_TaskLogonTrigger' -and $task.Triggers[0].Delay -eq 'PT20S')
Check 'task uses the installed program' ($task.Actions[0].Execute -eq "$app\omen-lcd-lite.exe")
$writers = (Get-Acl $data).Access | Where-Object { $_.FileSystemRights -match 'Write|Modify|FullControl' -and $_.IdentityReference -notmatch 'Administrators|SYSTEM' }
Check 'shared data is protected' (-not $writers)
Check 'listed in installed apps' ((Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*').DisplayName -contains 'OMEN LCD Lite')
Check 'shortcut' (Test-Path $link)
Check 'icon of the shortcut' ((New-Object -ComObject WScript.Shell).CreateShortcut($link).IconLocation -eq "$app\ui\app.ico,0" -and (Test-Path "$app\ui\app.ico"))
foreach ($f in $Setup, "$app\omen-lcd-lite.exe", "$app\ui\OmenLcdLite.Settings.exe") {
    Check "icon in $(Split-Path $f -Leaf)" ([Win.Shell]::ExtractIconEx($f, -1, $null, $null, 0) -ge 1)
}
$engine = Start-Process "$app\omen-lcd-lite.exe" run -PassThru
$null = $engine.Handle
$touched = $false
$ended = Wait-Until { if (Test-FakeSuspended) { $script:touched = $true }; $engine.HasExited } 45
Check "engine ends without the LCD (exit code $($engine.ExitCode))" ($ended -and $engine.ExitCode -in 3, 8) # 3: the task was first
Check 'engine leaves the helper alone' (-not $touched)
Check 'no engine left' (Wait-Until { -not (Get-Process omen-lcd-lite -ErrorAction SilentlyContinue) } 45)
Get-Content "$data\status.txt", "$env:LOCALAPPDATA\omen-lcd-lite\status.txt" -ErrorAction SilentlyContinue
Check 'licences included' (@(Get-ChildItem "$app\licenses").Count -eq 4 -and (Test-Path "$app\THIRD-PARTY-NOTICES.txt"))
$null = New-Item -ItemType Directory $config -Force
'{"template": "terminal", "variant": 3, "font": "square"}' | Set-Content "$config\config.json"
# Large enough for the whole window, where the PC allows it.
if (Get-Command Set-DisplayResolution -ErrorAction SilentlyContinue) { try { Set-DisplayResolution -Width 1600 -Height 1200 -Force } catch { "$_" } }
$ui = Start-Process "$app\ui\OmenLcdLite.Settings.exe" -PassThru
Check 'settings window opens' (Wait-Until { $ui.Refresh(); -not $ui.HasExited -and $ui.MainWindowHandle -ne 0 })
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, System.Windows.Forms, System.Drawing
$auto = [Windows.Automation.AutomationElement]
function Find-Element([string]$id) {
    $auto::FromHandle($ui.MainWindowHandle).FindFirst('Descendants', [Windows.Automation.PropertyCondition]::new($auto::AutomationIdProperty, $id))
}
Check 'colors of the template offered' (Wait-Until { Find-Element 'VariantBox' })
Check 'font selector offered' ([bool](Find-Element 'FontBox'))
Check 'choice of cores offered' ([bool](Find-Element 'CoreBox'))
Check 'general colors hidden' (-not (Find-Element 'ColorBox'))
Start-Sleep 8 # previews
$screen = $auto::FromHandle($ui.MainWindowHandle).Current.BoundingRectangle
"window: $screen"
$shot = [Drawing.Bitmap]::new([int]$screen.Width, [int]$screen.Height)
[Drawing.Graphics]::FromImage($shot).CopyFromScreen([int]$screen.X, [int]$screen.Y, 0, 0, $shot.Size)
$shot.Save("$env:RUNNER_TEMP\settings.png")
$list = (Find-Element 'VariantBox').GetCurrentPattern([Windows.Automation.ExpandCollapsePattern]::Pattern)
$list.Expand(); Start-Sleep 1
$entry = $auto::RootElement.FindAll('Descendants', [Windows.Automation.PropertyCondition]::new($auto::NameProperty, 'ホワイト')) | Select-Object -First 1
if ($entry) { $entry.GetCurrentPattern([Windows.Automation.SelectionItemPattern]::Pattern).Select() }
Check 'chosen color saved' (Wait-Until { (Get-Content "$config\config.json" -Raw | ConvertFrom-Json).variant -eq 4 })
Check 'font kept on color change' ((Get-Content "$config\config.json" -Raw | ConvertFrom-Json).font -eq 'square')

'== update while everything is running'
$null = New-Item -ItemType Directory $config -Force
'{"template": "clock", "on-helper": "suspend"}' | Set-Content "$config\config.json"
$code = Invoke-Setup $Setup '/NOLCD=1'
Check "setup exit code $code" ($code -eq 0)
Check 'choice kept' ((Get-Content "$app\defaults.json" -Raw | ConvertFrom-Json).'on-helper' -eq 'suspend')

'== removal'
Uninstall
Check 'helper still works' (-not (Test-FakeSuspended))
Check 'settings kept' (Test-Path "$config\config.json")

'== helper that was left suspended by hand, no autostart'
Remove-Item $config -Recurse
$code = Invoke-Setup $Setup '/TASKS=""', '/NOLCD=1'
Check "setup exit code $code" ($code -eq 0)
Check 'no task without autostart' (-not (Get-Task))
Check 'safe default' ((Get-Content "$app\defaults.json" -Raw | ConvertFrom-Json).'on-helper' -eq 'wait')
$null = [Win.Nt]::NtSuspendProcess($fake.Handle)
Check 'helper suspended by hand' (Wait-Until { Test-FakeSuspended })
Uninstall
Check 'helper works again' (-not (Test-FakeSuspended))

$fake.Kill()
if ($script:failed) { throw "$script:failed checks failed" }
'all checks passed'

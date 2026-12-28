<#
.SYNOPSIS
Builds dist\omen-lcd-lite-setup-<version>.exe. Needs Go, the .NET SDK and Inno Setup 6.
#>
param([string]$Version = '0.0.0')
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot\.."
$app = 'dist\app'
if (Test-Path dist) { Remove-Item dist -Recurse -Force }
$null = New-Item -ItemType Directory $app

go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o "$app\omen-lcd-lite.exe" ./cmd/omen-lcd-lite
# Self-contained: the target PC needs no .NET runtime.
dotnet build ui\OmenLcdLite.Settings.csproj -c Release --self-contained true -p:SelfContained=true -p:Version=$Version -p:UseSharedCompilation=false -o "$app\ui" -v q -nologo
Get-ChildItem "$app\ui" -Recurse -Filter *.pdb | Remove-Item

Copy-Item LICENSE, THIRD-PARTY-NOTICES.txt $app
$licenses = New-Item -ItemType Directory "$app\licenses"
$dotnet = Split-Path (Get-Command dotnet).Source
foreach ($n in 'LICENSE.txt', 'ThirdPartyNotices.txt') { Copy-Item "$dotnet\$n" "$licenses\dotnet-$n" }
$sdk = ([xml](Get-Content ui\OmenLcdLite.Settings.csproj -Raw)).SelectSingleNode('//PackageReference[@Include="Microsoft.WindowsAppSDK"]').Version
$packages = if ($env:NUGET_PACKAGES) { $env:NUGET_PACKAGES } else { "$env:USERPROFILE\.nuget\packages" }
foreach ($n in 'license.txt', 'NOTICE.txt') { Copy-Item "$packages\microsoft.windowsappsdk\$sdk\$n" "$licenses\windowsappsdk-$n" }

$iscc = @((Get-Command iscc -ErrorAction SilentlyContinue).Source, "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe", "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe") |
    Where-Object { $_ -and (Test-Path $_) } | Select-Object -First 1
if (-not $iscc) { throw 'Inno Setup 6 not found: https://jrsoftware.org/isinfo.php' }
& $iscc /Qp "/DAppVersion=$Version" installer\omen-lcd-lite.iss
Get-ChildItem dist\*.exe | ForEach-Object { '{0} {1:n1} MB' -f $_.FullName, ($_.Length / 1MB) }

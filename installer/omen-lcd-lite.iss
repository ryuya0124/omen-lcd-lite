; Inno Setup 6. Build with scripts\Build-Installer.ps1.
#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#define Engine "omen-lcd-lite.exe"
#define Ui "OmenLcdLite.Settings.exe"

[Setup]
AppId={{6E0B7C52-3B0E-4C1B-9D5A-5B0C7A0D7397}
AppName=OMEN LCD Lite
AppVersion={#AppVersion}
AppPublisher=ryuya0124
AppPublisherURL=https://github.com/ryuya0124/omen-lcd-lite
VersionInfoVersion={#AppVersion}
; The logon task runs elevated, so the program must stay where only
; administrators can change it. The folder cannot be chosen for that reason.
PrivilegesRequired=admin
DefaultDirName={autopf}\omen-lcd-lite
DisableDirPage=yes
DisableProgramGroupPage=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.19041
CloseApplications=force
RestartApplications=no
UninstallDisplayName=OMEN LCD Lite
UninstallDisplayIcon={app}\ui\{#Ui}
OutputDir=..\dist
OutputBaseFilename=omen-lcd-lite-setup-{#AppVersion}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
SetupIconFile=..\ui\app.ico
WizardSmallImageFile=wizard.bmp

[Languages]
Name: "ja"; MessagesFile: "compiler:Languages\Japanese.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"

[CustomMessages]
ja.Autostart=ログオン時に自動で表示を始める（推奨）
en.Autostart=Start the display at logon (recommended)
ja.OpenSettings=設定画面を開く
en.OpenSettings=Open the settings
ja.HelperTitle=純正の表示との競合
en.HelperTitle=HP's own display
ja.HelperText=HPの表示プログラムが動いているときの動作を選びます。
en.HelperText=Choose what happens while HP's display program is running.
ja.HelperNote=あとから設定画面で変えられます。アンインストールすると純正の表示は元どおり動きます。
en.HelperNote=You can change this later in the settings. Uninstalling brings HP's display back.
ja.HelperWait=純正を優先し、動いている間は待つ
en.HelperWait=Give way to HP's program and wait
ja.HelperSuspend=純正を一時停止して、このツールで表示する
en.HelperSuspend=Pause HP's program and show this display
ja.SetupFailed=ログオン時の自動起動を登録できませんでした。プログラムは入っています。セットアップをもう一度実行してください。
en.SetupFailed=The logon task could not be registered. The program is installed. Please run the setup again.
ja.NoLCD=対応するLCD（USB 03F0:7397、HP OMENの水冷ヘッドなど）が見つかりません。このツールはLCDのあるPCでだけ使えるため、インストールを中止します。
en.NoLCD=No supported LCD (USB 03F0:7397, such as the HP OMEN cooler) was found. This program only works with it, so the setup stops here.
ja.RemoveSettings=設定も削除しますか？
en.RemoveSettings=Remove your settings too?

[Tasks]
Name: "autostart"; Description: "{cm:Autostart}"

[InstallDelete]
Type: filesandordirs; Name: "{app}\ui"
Type: files; Name: "{app}\Uninstall.ps1"

[Files]
; First, so that the check before the installation can unpack it quickly.
Source: "..\dist\app\{#Engine}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\app\*"; Excludes: "\{#Engine}"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{commonprograms}\OMEN LCD Lite"; Filename: "{app}\ui\{#Ui}"; WorkingDir: "{app}\ui"; IconFilename: "{app}\ui\app.ico"

[Run]
Filename: "{app}\ui\{#Ui}"; Description: "{cm:OpenSettings}"; Flags: postinstall nowait skipifsilent runasoriginaluser

[UninstallDelete]
Type: files; Name: "{app}\defaults.json"

[Code]
var
  HelperPage: TInputOptionWizardPage;

function Quiet(const FileName, Params: String): Integer;
begin
  if not Exec(FileName, Params, '', SW_HIDE, ewWaitUntilTerminated, Result) then
    Result := -1;
  Log(Format('%s %s -> %d', [FileName, Params, Result]));
end;

{ A normal stop also continues a paused HP helper. Windows does the same when
  the program has to be ended by force. }
procedure StopPrograms;
begin
  if FileExists(ExpandConstant('{app}\{#Engine}')) then
  begin
    Quiet(ExpandConstant('{app}\{#Engine}'), 'stop');
    Sleep(2000);
  end;
  Quiet(ExpandConstant('{sys}\taskkill.exe'), '/f /im {#Engine}');
  Quiet(ExpandConstant('{sys}\taskkill.exe'), '/f /im {#Ui}');
end;

{ Looks for the LCD before anything is changed. /NOLCD=1 is for tests. }
function InitializeSetup: Boolean;
begin
  Result := ExpandConstant('{param:NOLCD|0}') = '1';
  if Result then
    exit;
  ExtractTemporaryFile('{#Engine}');
  Result := Quiet(ExpandConstant('{tmp}\{#Engine}'), 'check') = 0;
  if not Result then
    SuppressibleMsgBox(CustomMessage('NoLCD'), mbError, MB_OK, IDOK);
end;

procedure InitializeWizard;
begin
  HelperPage := CreateInputOptionPage(wpSelectTasks, CustomMessage('HelperTitle'), CustomMessage('HelperText'), CustomMessage('HelperNote'), True, False);
  HelperPage.Add(CustomMessage('HelperWait'));
  HelperPage.Add(CustomMessage('HelperSuspend'));
  HelperPage.SelectedValueIndex := 0;
  if CompareText(ExpandConstant('{param:HELPER|wait}'), 'suspend') = 0 then
    HelperPage.SelectedValueIndex := 1;
end;

{ An existing choice is kept on updates. }
function HasChoice: Boolean;
begin
  Result := (ExpandConstant('{param:HELPER|}') = '') and
    (FileExists(ExpandConstant('{app}\defaults.json')) or FileExists(ExpandConstant('{userappdata}\omen-lcd-lite\config.json')));
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (PageID = HelperPage.ID) and HasChoice;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  StopPrograms;
  Result := '';
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Choice: String;
begin
  if CurStep <> ssPostInstall then
    exit;
  if not HasChoice then
  begin
    Choice := 'wait';
    if HelperPage.SelectedValueIndex = 1 then
      Choice := 'suspend';
    SaveStringToFile(ExpandConstant('{app}\defaults.json'), '{"on-helper": "' + Choice + '"}' + #13#10, False);
  end;
  if WizardIsTaskSelected('autostart') then
  begin
    if Quiet(ExpandConstant('{app}\{#Engine}'), 'setup') = 0 then
      Quiet(ExpandConstant('{sys}\schtasks.exe'), '/run /tn "OMEN LCD Lite"')
    else
      SuppressibleMsgBox(CustomMessage('SetupFailed'), mbError, MB_OK, IDOK);
  end
  else
    Quiet(ExpandConstant('{sys}\schtasks.exe'), '/delete /f /tn "OMEN LCD Lite"');
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
  begin
    Quiet(ExpandConstant('{app}\{#Engine}'), 'unsetup');
    StopPrograms;
  end;
  if (CurUninstallStep = usPostUninstall) and
    (DirExists(ExpandConstant('{userappdata}\omen-lcd-lite')) or DirExists(ExpandConstant('{localappdata}\omen-lcd-lite'))) and
    (SuppressibleMsgBox(CustomMessage('RemoveSettings'), mbConfirmation, MB_YESNO or MB_DEFBUTTON2, IDNO) = IDYES) then
  begin
    DelTree(ExpandConstant('{userappdata}\omen-lcd-lite'), True, True, True);
    DelTree(ExpandConstant('{localappdata}\omen-lcd-lite'), True, True, True);
  end;
end;

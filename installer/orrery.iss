; The Windows installer. It copies Orrery and registers it with Windows, and
; leaves the rest to Orrery's own install window. installer/build.sh builds it.

#ifndef Version
  #define Version "0.0.0"
#endif
#ifndef Bin
  #define Bin "..\dist\bin"
#endif

[Setup]
AppId={{6B1D2E0C-5A0B-4B57-9C0E-0F2B6C1C7D55}
AppName=Orrery
AppVersion={#Version}
AppPublisher=Orrery contributors
AppPublisherURL=https://github.com/connect-orrery/orrery
AppSupportURL=https://github.com/connect-orrery/orrery/issues
VersionInfoVersion={#Version}
DefaultDirName={autopf}\Orrery
DisableWelcomePage=yes
DisableDirPage=yes
DisableProgramGroupPage=yes
DisableReadyPage=yes
DisableFinishedPage=yes
ShowLanguageDialog=no
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.19041
SetupIconFile=orrery.ico
UninstallDisplayName=Orrery
UninstallDisplayIcon={app}\orrery-desktop.exe
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
CloseApplications=no
OutputDir=..\dist
OutputBaseFilename=OrrerySetup
SetupLogging=yes

; One for each language in core\words. They are for the uninstaller; the
; install window has its own texts.
[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"
Name: "ja"; MessagesFile: "compiler:Languages\Japanese.isl"
Name: "ko"; MessagesFile: "compiler:Languages\Korean.isl"
Name: "pt"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "zh"; MessagesFile: "ChineseSimplified.isl"
Name: "zh_tw"; MessagesFile: "ChineseTraditional.isl"

[Files]
Source: "{#Bin}\orrery.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Bin}\orrery-desktop.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[UninstallRun]
Filename: "{app}\orrery.exe"; Parameters: "uninstall --yes"; Flags: runhidden; RunOnceId: "engine"

; The window's browser data. What the owner saved goes with "uninstall".
[UninstallDelete]
Type: filesandordirs; Name: "{localappdata}\Orrery"
Type: filesandordirs; Name: "{app}\update"
Type: filesandordirs; Name: "{app}\update-engine"
Type: filesandordirs; Name: "{app}\restart-engine"
Type: dirifempty; Name: "{userappdata}\Orrery"
Type: files; Name: "{%USERPROFILE}\.orrery\orrery.sock"
Type: dirifempty; Name: "{%USERPROFILE}\.orrery"

[Code]
const
  BM_CLICK = $00F5;
  SetupMutex = 'OrrerySetup';
  // The install window's exit codes.
  InstallDone = 0;
  InstallAddDevice = 3;
  InstallOpen = 4;

var
  // Ended is the exit code of the install window.
  Ended: Integer;
  Update: Boolean;
  // Stopped means that Orrery was closed for the installation.
  Stopped: Boolean;

function SetForegroundWindow(Window: HWND): BOOL;
external 'SetForegroundWindow@user32.dll stdcall';

// Unattended means that the owner started this update from a phone. It runs with
// the rights that Orrery has from Windows for that.
function Unattended: Boolean;
begin
  Result := ExpandConstant('{param:unattended|0}') = '1';
end;

// Reopen opens Orrery on a page with the rights of the signed-in user. What this
// program starts by itself would have administrator rights.
procedure Reopen(Page: String);
var
  Code: Integer;
begin
  Exec(ExpandConstant('{app}\orrery-desktop.exe'), 'reopen ' + Page, '', SW_HIDE, ewNoWait, Code);
end;

procedure StopOrrery;
var
  Code: Integer;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/f /im orrery.exe /im orrery-desktop.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
  Sleep(1000); // until Windows lets go of its file
end;

function InitializeSetup: Boolean;
var
  State: AnsiString;
begin
  // A second start would stop the first one halfway, so show that instead.
  Result := not CheckForMutexes(SetupMutex);
  if not Result then
  begin
    SetForegroundWindow(FindWindowByWindowName('Orrery'));
    Exit;
  end;
  CreateMutex(SetupMutex);
  // Orrery saves its access to the engine here at the end of setup, so this is
  // an update.
  Update := LoadStringFromFile(ExpandConstant('{userappdata}\Orrery\state.json'), State) and (Pos('"token"', State) > 0);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  StopOrrery;
  Stopped := True;
  Result := '';
end;

// Orrery has a window of its own, so this one works out of sight. Setup centers
// it again when it shows it.
procedure HideWizard;
begin
  WizardForm.Left := -10000;
  WizardForm.Top := -10000;
end;

procedure InitializeWizard;
begin
  WizardForm.Position := poDesigned;
  HideWizard;
end;

// Setup always shows one page before it installs, so press its button.
procedure CurPageChanged(CurPageID: Integer);
begin
  HideWizard;
  if not WizardSilent and ((CurPageID = wpWelcome) or (CurPageID = wpReady)) then
    PostMessage(WizardForm.NextButton.Handle, BM_CLICK, 0, 0);
end;

// SetUp sets up streaming in Orrery's install window. A silent installation
// shows nothing and asks nothing. Its log and its exit code tell how it went.
procedure SetUp;
var
  Args: String;
begin
  if WizardSilent then
  begin
    Args := 'setup --yes';
    if Unattended then
      Args := Args + ' --admin-steps';
    if not ExecAndLogOutput(ExpandConstant('{app}\orrery.exe'), Args, '', SW_HIDE, ewWaitUntilTerminated, Ended, nil) then
      Ended := 1;
    Exit;
  end;
  Args := 'install';
  if Update then
    Args := 'install update';
  WizardForm.Hide;
  if not Exec(ExpandConstant('{app}\orrery-desktop.exe'), Args, '', SW_SHOWNORMAL, ewWaitUntilTerminated, Ended) then
    Ended := 1;
end;

function GetCustomSetupExitCode: Integer;
begin
  Result := 0;
  if WizardSilent then
    Result := Ended;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Page: String;
  Code: Integer;
begin
  if CurStep = ssPostInstall then
    SetUp;
  if (CurStep <> ssDone) or Unattended then
    Exit;
  if Update or (Ended = InstallDone) or (Ended = InstallAddDevice) or (Ended = InstallOpen) then
  begin
    Page := 'background';
    if Ended = InstallAddDevice then
      Page := 'add'
    else if Ended = InstallOpen then
      Page := '';
    Reopen(Page);
  end
  else
    // The owner changed their mind, so take the files away again.
    Exec(ExpandConstant('{uninstallexe}'), '/VERYSILENT', '', SW_HIDE, ewNoWait, Code);
end;

// The owner is away and needs Orrery, whether or not the update went well.
procedure DeinitializeSetup;
begin
  if Unattended and Stopped then
    Reopen('background');
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    StopOrrery;
end;

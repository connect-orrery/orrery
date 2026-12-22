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
; The streaming engine and its drivers do not run on ARM.
ArchitecturesAllowed=x64os
ArchitecturesInstallIn64BitMode=x64os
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

; What stays has to be said before it is too late.
[Messages]
en.ConfirmUninstall=Remove Orrery from this PC?%n%nVibepollo, which does the streaming, stays on the PC, and so does Tailscale. Devices you added can still connect. If you don't want that, remove Vibepollo under Settings > Apps too.%n%nApps that an add-on turned off on a TV stay off. To bring them back, choose No and turn them on in Orrery first.
de.ConfirmUninstall=Orrery von diesem PC entfernen?%n%nVibepollo, das für das Streaming sorgt, bleibt auf dem PC, ebenso Tailscale. Hinzugefügte Geräte können sich weiterhin verbinden. Wenn du das nicht willst, entferne auch Vibepollo unter Einstellungen > Apps.%n%nApps, die ein Add-on auf einem Fernseher abgeschaltet hat, bleiben aus. Wenn du sie zurückhaben willst, wähle Nein und schalte sie vorher in Orrery wieder ein.
es.ConfirmUninstall=¿Quitar Orrery de este PC?%n%nVibepollo, que se encarga de la transmisión, se queda en el PC, igual que Tailscale. Los dispositivos que añadiste podrán seguir conectándose. Si no quieres eso, quita también Vibepollo en Configuración > Aplicaciones.%n%nLas aplicaciones que un complemento desactivó en una tele seguirán así. Si quieres recuperarlas, elige No y actívalas antes en Orrery.
fr.ConfirmUninstall=Supprimer Orrery de ce PC ?%n%nVibepollo, qui assure le streaming, reste sur le PC, tout comme Tailscale. Les appareils ajoutés peuvent encore se connecter. Si vous ne le voulez pas, supprimez aussi Vibepollo dans Paramètres > Applications.%n%nLes applications qu’un module a désactivées sur une télé le restent. Pour les récupérer, choisissez Non et réactivez-les d’abord dans Orrery.
ja.ConfirmUninstall=この PC から Orrery を削除しますか？%n%nストリーミングを担当する Vibepollo と Tailscale は PC に残り、追加したデバイスは引き続き接続できます。接続させたくない場合は、「設定 > アプリ」で Vibepollo も削除してください。%n%nアドオンがテレビでオフにしたアプリはオフのままです。使いたいアプリがあれば「いいえ」を選び、先に Orrery でオンに戻してください。
ko.ConfirmUninstall=이 PC에서 Orrery를 제거할까요?%n%n스트리밍을 맡는 Vibepollo와 Tailscale은 PC에 남고, 추가한 기기는 계속 연결할 수 있습니다. 원하지 않으면 설정 > 앱에서 Vibepollo도 제거하세요.%n%n애드온이 TV에서 끈 앱은 꺼진 채로 남습니다. 다시 쓰고 싶으면 '아니요'를 선택하고 먼저 Orrery에서 켜 주세요.
pt.ConfirmUninstall=Remover o Orrery deste PC?%n%nO Vibepollo, que faz a transmissão, continua no PC, assim como o Tailscale. Os dispositivos adicionados ainda podem se conectar. Se não quiser isso, remova também o Vibepollo em Configurações > Aplicativos.%n%nOs apps que um complemento desativou em uma TV continuam desativados. Para reativá-los, escolha Não e faça isso antes no Orrery.
zh.ConfirmUninstall=要从这台电脑上卸载 Orrery 吗？%n%n负责串流的 Vibepollo 和 Tailscale 会留在电脑上，已添加的设备仍然可以连接。不想这样的话，请在「设置 > 应用」里把 Vibepollo 也卸载。%n%nAdd-on 在电视上停用的应用会保持停用。想恢复的话，请选「否」，先在 Orrery 里恢复它们。
zh_tw.ConfirmUninstall=要從這台電腦解除安裝 Orrery 嗎？%n%n負責串流的 Vibepollo 和 Tailscale 會留在電腦上，已加入的裝置仍然可以連線。不想這樣的話，請在「設定 > 應用程式」裡把 Vibepollo 也解除安裝。%n%nAdd-on 在電視上停用的應用程式會維持停用。要恢復的話，請選「否」，先在 Orrery 裡恢復它們。

[Files]
Source: "{#Bin}\orrery.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Bin}\orrery-desktop.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[UninstallRun]
Filename: "{app}\orrery.exe"; Parameters: "uninstall --yes"; Flags: runhidden; RunOnceId: "engine"

; What the owner saved goes with "uninstall". The folder "addons" stays if it says
; how to undo what add-ons changed on a TV, for an Orrery that is installed again.
[UninstallDelete]
Type: filesandordirs; Name: "{localappdata}\Orrery\webview"
Type: filesandordirs; Name: "{localappdata}\Orrery\tls"
Type: filesandordirs; Name: "{localappdata}\Orrery\update"
Type: files; Name: "{localappdata}\Orrery\*"
Type: dirifempty; Name: "{localappdata}\Orrery\addons\android-tv\device-insight"
Type: dirifempty; Name: "{localappdata}\Orrery\addons\android-tv\home-screen"
Type: dirifempty; Name: "{localappdata}\Orrery\addons\android-tv\system-debloat"
Type: dirifempty; Name: "{localappdata}\Orrery\addons\android-tv"
Type: dirifempty; Name: "{localappdata}\Orrery\addons"
Type: dirifempty; Name: "{localappdata}\Orrery"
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
  // Before means that Orrery was on this PC already.
  Before: Boolean;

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
  Before := FileExists(ExpandConstant('{app}\orrery.exe'));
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
  if Update or Before or (Ended = InstallDone) or (Ended = InstallAddDevice) or (Ended = InstallOpen) then
  begin
    Page := 'background';
    if Ended = InstallAddDevice then
      Page := 'add'
    else if Ended = InstallOpen then
      Page := '';
    Reopen(Page);
  end
  else
    // The owner changed their mind, so take the files away again. Those of an
    // earlier installation stay: another account of this PC may use them.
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

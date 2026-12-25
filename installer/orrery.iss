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
#ifdef Small
OutputBaseFilename=OrreryUpdate
#else
OutputBaseFilename=OrrerySetup
#endif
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
en.ConfirmUninstall=Remove Orrery from this PC?%n%nThe Tailscale app stays on the PC, if it is there.%n%nApps that an add-on turned off on a TV stay off. To bring them back, choose No and turn them on in Orrery first.
de.ConfirmUninstall=Orrery von diesem PC entfernen?%n%nDie App Tailscale bleibt auf dem PC, falls sie da ist.%n%nApps, die ein Add-on auf einem Fernseher abgeschaltet hat, bleiben aus. Wenn du sie zurückhaben willst, wähle Nein und schalte sie vorher in Orrery wieder ein.
es.ConfirmUninstall=¿Quitar Orrery de este PC?%n%nLa aplicación Tailscale, si está instalada, se queda en el PC.%n%nLas aplicaciones que un complemento desactivó en una tele seguirán así. Si quieres recuperarlas, elige No y actívalas antes en Orrery.
fr.ConfirmUninstall=Supprimer Orrery de ce PC ?%n%nL’application Tailscale, si elle est installée, reste sur le PC.%n%nLes applications qu’un module a désactivées sur une télé le restent. Pour les récupérer, choisissez Non et réactivez-les d’abord dans Orrery.
ja.ConfirmUninstall=この PC から Orrery を削除しますか？%n%nTailscale アプリが入っている場合は、PC に残ります。%n%nアドオンがテレビでオフにしたアプリはオフのままです。使いたいアプリがあれば「いいえ」を選び、先に Orrery でオンに戻してください。
ko.ConfirmUninstall=이 PC에서 Orrery를 제거할까요?%n%nTailscale 앱이 설치되어 있다면 PC에 남습니다.%n%n애드온이 TV에서 끈 앱은 꺼진 채로 남습니다. 다시 쓰고 싶으면 '아니요'를 선택하고 먼저 Orrery에서 켜 주세요.
pt.ConfirmUninstall=Remover o Orrery deste PC?%n%nO app do Tailscale, se estiver instalado, continua no PC.%n%nOs apps que um complemento desativou em uma TV continuam desativados. Para reativá-los, escolha Não e faça isso antes no Orrery.
zh.ConfirmUninstall=要从这台电脑上卸载 Orrery 吗？%n%n如果电脑上装了 Tailscale 应用，它会留下。%n%nAdd-on 在电视上停用的应用会保持停用。想恢复的话，请选「否」，先在 Orrery 里恢复它们。
zh_tw.ConfirmUninstall=要從這台電腦解除安裝 Orrery 嗎？%n%n如果電腦上裝了 Tailscale 應用程式，它會留下。%n%nAdd-on 在電視上停用的應用程式會維持停用。要恢復的話，請選「否」，先在 Orrery 裡恢復它們。

; The question about the streaming engine. The second line of an answer says what
; it means.
[CustomMessages]
en.EngineToo=Remove the streaming engine too?
en.EngineAbout=Vibepollo sends this PC's picture to your devices for Orrery.
en.EngineRemove=Remove it too%nNo device can connect to this PC any more.
en.EngineKeep=Keep it%nDevices you added can still connect. You can remove Vibepollo later under Settings > Apps.
en.EngineStays=Vibepollo is still on this PC, so devices you added can still connect. Remove it under Settings > Apps.
de.EngineToo=Auch das Streamingprogramm entfernen?
de.EngineAbout=Vibepollo schickt für Orrery das Bild dieses PCs an deine Geräte.
de.EngineRemove=Auch entfernen%nDann kann sich kein Gerät mehr mit diesem PC verbinden.
de.EngineKeep=Behalten%nHinzugefügte Geräte können sich weiterhin verbinden. Du kannst Vibepollo später unter Einstellungen > Apps entfernen.
de.EngineStays=Vibepollo ist noch auf diesem PC, hinzugefügte Geräte können sich also weiterhin verbinden. Entferne es unter Einstellungen > Apps.
es.EngineToo=¿Quitar también el programa de transmisión?
es.EngineAbout=Vibepollo envía la imagen de este PC a tus dispositivos para Orrery.
es.EngineRemove=Quitarlo también%nNingún dispositivo podrá conectarse ya a este PC.
es.EngineKeep=Conservarlo%nLos dispositivos que añadiste podrán seguir conectándose. Puedes quitar Vibepollo más tarde en Configuración > Aplicaciones.
es.EngineStays=Vibepollo sigue en este PC, así que los dispositivos que añadiste aún pueden conectarse. Quítalo en Configuración > Aplicaciones.
fr.EngineToo=Supprimer aussi le programme de streaming ?
fr.EngineAbout=Vibepollo envoie l’image de ce PC à vos appareils pour Orrery.
fr.EngineRemove=Le supprimer aussi%nPlus aucun appareil ne pourra se connecter à ce PC.
fr.EngineKeep=Le garder%nLes appareils ajoutés peuvent encore se connecter. Vous pourrez supprimer Vibepollo plus tard dans Paramètres > Applications.
fr.EngineStays=Vibepollo est toujours sur ce PC, les appareils ajoutés peuvent donc encore se connecter. Supprimez-le dans Paramètres > Applications.
ja.EngineToo=ストリーミング用のプログラムも削除しますか？
ja.EngineAbout=Vibepollo は、Orrery のためにこの PC の画面をデバイスへ送っています。
ja.EngineRemove=一緒に削除する%nどのデバイスもこの PC に接続できなくなります。
ja.EngineKeep=残しておく%n追加したデバイスは引き続き接続できます。Vibepollo はあとから「設定 > アプリ」で削除できます。
ja.EngineStays=Vibepollo がまだこの PC にあるため、追加したデバイスは引き続き接続できます。「設定 > アプリ」で削除してください。
ko.EngineToo=스트리밍 프로그램도 제거할까요?
ko.EngineAbout=Vibepollo는 Orrery를 위해 이 PC의 화면을 기기로 보냅니다.
ko.EngineRemove=함께 제거%n더 이상 어떤 기기도 이 PC에 연결할 수 없습니다.
ko.EngineKeep=그대로 두기%n추가한 기기는 계속 연결할 수 있습니다. Vibepollo는 나중에 설정 > 앱에서 제거할 수 있습니다.
ko.EngineStays=Vibepollo가 아직 이 PC에 있어서 추가한 기기가 계속 연결할 수 있습니다. 설정 > 앱에서 제거하세요.
pt.EngineToo=Remover também o programa de transmissão?
pt.EngineAbout=O Vibepollo envia a imagem deste PC aos seus dispositivos para o Orrery.
pt.EngineRemove=Remover também%nNenhum dispositivo poderá mais se conectar a este PC.
pt.EngineKeep=Manter%nOs dispositivos adicionados ainda podem se conectar. Você pode remover o Vibepollo depois em Configurações > Aplicativos.
pt.EngineStays=O Vibepollo ainda está neste PC, então os dispositivos adicionados ainda podem se conectar. Remova-o em Configurações > Aplicativos.
zh.EngineToo=把串流引擎也一起卸载吗？
zh.EngineAbout=Orrery 靠 Vibepollo 把这台电脑的画面传到你的设备上。
zh.EngineRemove=一起卸载%n之后任何设备都连不上这台电脑。
zh.EngineKeep=留着%n已添加的设备仍然可以连接。以后可以在「设置 > 应用」里卸载 Vibepollo。
zh.EngineStays=Vibepollo 还在这台电脑上，已添加的设备仍然可以连接。请在「设置 > 应用」里卸载它。
zh_tw.EngineToo=要一起解除安裝串流引擎嗎？
zh_tw.EngineAbout=Orrery 靠 Vibepollo 把這台電腦的畫面傳到你的裝置上。
zh_tw.EngineRemove=一起解除安裝%n之後任何裝置都連不上這台電腦。
zh_tw.EngineKeep=保留%n已加入的裝置仍然可以連線。之後可以在「設定 > 應用程式」裡解除安裝 Vibepollo。
zh_tw.EngineStays=Vibepollo 還在這台電腦上，已加入的裝置仍然可以連線。請在「設定 > 應用程式」裡解除安裝它。

[Files]
Source: "{#Bin}\orrery.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Bin}\orrery-desktop.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Bin}\orrery-direct.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Bin}\orrery-direct.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
; Tailscale's service may be running, and an update may come through it. So it only
; ends for a program that is really different.
Source: "..\dist\tailscale\tailscaled.exe"; DestDir: "{app}\tailscale"; Flags: ignoreversion; Check: NewTailscale
Source: "..\dist\tailscale\wintun.dll"; DestDir: "{app}\tailscale"; Flags: ignoreversion; Check: NewTailscale
Source: "..\dist\tailscale\LICENSES.txt"; DestDir: "{app}\tailscale"; Flags: ignoreversion
#ifndef Small
; Setup takes this out again once the engine is installed.
Source: "..\dist\engine\VibepolloSetup.exe"; DestDir: "{app}"; Flags: ignoreversion nocompression solidbreak; Check: not HasEngine
#endif

; What the owner saved goes with "orrery uninstall". The folder "addons" stays if it says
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
Type: files; Name: "{%USERPROFILE}\.orrery\line.sock"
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
  // TailscaleStopped means that the built-in Tailscale has to start again.
  TailscaleStopped: Boolean;
  // EngineRemover is the program that removes the streaming engine, if it goes
  // with Orrery.
  EngineRemover: String;

function SetForegroundWindow(Window: HWND): BOOL;
external 'SetForegroundWindow@user32.dll stdcall';

// HasEngine looks for the streaming engine and sets EngineRemover.
function HasEngine: Boolean;
begin
  EngineRemover := '';
  if RegQueryStringValue(HKLM64, 'SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Vibepollo', 'UninstallString', EngineRemover) then
    EngineRemover := RemoveQuotes(EngineRemover);
  Result := FileExists(EngineRemover);
  if not Result then
    EngineRemover := '';
end;

// NewTailscale reports whether this installer has another Tailscale than the one
// that is there.
function NewTailscale: Boolean;
var
  Dir: String;
begin
  Dir := ExpandConstant('{app}\tailscale\');
  Result := not FileExists(Dir + 'tailscaled.exe') or not FileExists(Dir + 'wintun.dll') or
    (GetSHA256OfFile(Dir + 'tailscaled.exe') <> '{#GetSHA256OfFile("..\dist\tailscale\tailscaled.exe")}') or
    (GetSHA256OfFile(Dir + 'wintun.dll') <> '{#GetSHA256OfFile("..\dist\tailscale\wintun.dll")}');
end;

// StopTailscale ends the service that keeps the built-in Tailscale's files open.
procedure StopTailscale;
var
  Command: String;
  Code: Integer;
begin
  if not RegQueryStringValue(HKLM64, 'SYSTEM\CurrentControlSet\Services\Tailscale', 'ImagePath', Command) or
    (CompareText(RemoveQuotes(Command), ExpandConstant('{app}\tailscale\tailscaled.exe')) <> 0) or not NewTailscale then
    Exit;
  TailscaleStopped := True;
  Exec(ExpandConstant('{sys}\net.exe'), 'stop Tailscale', '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

procedure StartTailscale;
var
  Code: Integer;
begin
  if TailscaleStopped then
    Exec(ExpandConstant('{sys}\net.exe'), 'start Tailscale', '', SW_HIDE, ewWaitUntilTerminated, Code);
  TailscaleStopped := False;
end;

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
  Code, Tries: Integer;
  Direct: String;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/f /im orrery.exe /im orrery-desktop.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
  Sleep(1000); // until Windows lets go of its file
  // This one ends with Orrery, after it has closed the router again. Until then
  // its file cannot be written to.
  Direct := ExpandConstant('{app}\orrery-direct.exe');
  Tries := 0;
  while FileExists(Direct) and not SaveStringToFile(Direct, '', True) and (Tries < 28) do
  begin
    Sleep(250);
    Tries := Tries + 1;
  end;
  if Tries = 28 then
    Exec(ExpandConstant('{sys}\taskkill.exe'), '/f /im orrery-direct.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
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
  StopTailscale;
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
  begin
    StartTailscale;
    SetUp;
  end;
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
  StartTailscale;
  if Unattended and Stopped then
    Reopen('background');
end;

// Answer is a button of a question. What it means goes on the line right below.
function Answer(Name: String): String;
begin
  Result := CustomMessage(Name);
  StringChangeEx(Result, #13#10, #10, True);
end;

// AskAboutEngine asks whether the streaming engine goes too. An uninstallation
// that shows nothing keeps it, unless /engine=remove says otherwise.
procedure AskAboutEngine;
var
  Remove: Boolean;
begin
  if not HasEngine then
    Exit;
  if UninstallSilent then
    Remove := ExpandConstant('{param:engine|keep}') = 'remove'
  else
    Remove := TaskDialogMsgBox(CustomMessage('EngineToo'), CustomMessage('EngineAbout'),
      mbConfirmation, MB_YESNO, [Answer('EngineRemove'), Answer('EngineKeep')], 0) = IDYES;
  if not Remove then
    EngineRemover := '';
end;

// RemoveEngine runs the engine's own uninstaller. Windows may still have to
// restart afterwards to delete the last files, which can wait.
procedure RemoveEngine;
var
  Code: Integer;
begin
  if not Exec(EngineRemover, '/quiet', '', SW_HIDE, ewWaitUntilTerminated, Code) then
    Code := 1;
  Log(Format('The streaming engine was removed with code %d.', [Code]));
  if (Code <> 0) and (Code <> 3010) and not UninstallSilent then
    MsgBox(CustomMessage('EngineStays'), mbError, MB_OK);
end;

// The work is done while the window with the progress is there.
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Args: String;
  Code: Integer;
begin
  if CurUninstallStep <> usUninstall then
    Exit;
  AskAboutEngine;
  Args := 'uninstall --yes';
  if EngineRemover <> '' then
    Args := Args + ' --engine-goes';
  UninstallProgressForm.ProgressBar.Style := npbstMarquee;
  StopOrrery;
  // It shuts the guests out, also in case the engine is installed again.
  Exec(ExpandConstant('{app}\orrery.exe'), Args, '', SW_HIDE, ewWaitUntilTerminated, Code);
  if EngineRemover <> '' then
    RemoveEngine;
  UninstallProgressForm.ProgressBar.Style := npbstNormal;
end;

; Скрипт установщика Windows (Inno Setup 6+) для «Единый Диск»
; ВАЖНО: при обновлении поверх старой версии пользовательские диски, имена папок
; и настройки в %LOCALAPPDATA%\OneDisk и Windows Credential Manager НЕ удаляются.

#define MyAppName "Единый Диск"
#ifndef MyAppVersion
  #define MyAppVersion "0.1.0"
#endif
#define MyAppExeName "onedisk_app.exe"
#define MyCoreExeName "onedisk-core.exe"

[Setup]
AppId={{8E92D47C-4A61-4E53-9F02-2C9B7C5E8A11}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
DefaultDirName={autopf}\OneDisk
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
OutputDir=..\..\dist
OutputBaseFilename=OneDisk-Setup-{#MyAppVersion}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
; При обновлении закрывает запущенное приложение корректно и сохраняет все данные:
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Tasks]
Name: "desktopicon"; Description: "Создать ярлык на рабочем столе"; GroupDescription: "Дополнительно:"
Name: "autostart"; Description: "Запускать вместе с Windows"; GroupDescription: "Дополнительно:"

[Files]
; Заменяются ТОЛЬКО файлы программы — %LOCALAPPDATA%\OneDisk не затрагивается.
Source: "..\..\build\windows-release\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "..\..\build\{#MyCoreExeName}"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "OneDisk"; ValueData: """{app}\{#MyAppExeName}"" --minimized"; Flags: uninsdeletevalue; Tasks: autostart

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "Запустить {#MyAppName}"; Flags: nowait postinstall skipifsilent

[Code]
// При полном удалении программы спрашиваем, оставлять ли список подключённых дисков.
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  DataDir: String;
begin
  if CurUninstallStep = usPostUninstall then
  begin
    DataDir := ExpandConstant('{localappdata}\OneDisk');
    if DirExists(DataDir) then
    begin
      if MsgBox('Удалить также список подключённых дисков и настройки?' + #13#10 +
                '(Выберите «Нет», если планируете установить новую версию позже.)',
                mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
      begin
        DelTree(DataDir, True, True, True);
      end;
    end;
  end;
end;

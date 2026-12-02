; Inno Setup Installer for Dromadaire par INTELLIGENCE PRIVEE
; Fork de confidentialite base sur Ollama — aucune telemetrie, aucun cloud
;
; Build (leger, sans modeles) :
;   "C:\Program Files (x86)\Inno Setup 6\ISCC.exe" /DARCH=amd64 .\dromadaire.iss
;
; Build (complet, avec modeles) :
;   "C:\Program Files (x86)\Inno Setup 6\ISCC.exe" /DARCH=amd64 /DBUNDLE_MODELS .\dromadaire.iss

#define MyAppName "Dromadaire"
#define MyAppVersion "7.9.0"
#define MyAppPublisher "INTELLIGENCE PRIVEE"
#define MyAppURL "https://github.com/ayinedjimi/dromadaire"
#define MyAppExeName "dromadaire.exe"
#define MyServerExeName "ollama.exe"
#define MyIcon ".\assets\app.ico"

[Setup]
AppId={{B7F3A2E1-9D4C-4E5F-A8B6-1C2D3E4F5A6B}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
VersionInfoVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
DefaultDirName={localappdata}\Programs\{#MyAppName}
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
#ifdef BUNDLE_MODELS
OutputBaseFilename=DromadaireSetup-Full
DiskSpanning=yes
DiskSliceSize=1900000000
#else
OutputBaseFilename=DromadaireSetup
#endif
SetupIconFile={#MyIcon}
UninstallDisplayIcon={app}\app.ico
Compression=lzma2/ultra64
LZMAUseSeparateProcess=yes
LZMANumBlockThreads=8
SolidCompression=yes
WizardStyle=modern
ChangesEnvironment=yes
OutputDir=..\dist\

SetupLogging=yes
CloseApplications=no
RestartApplications=no
RestartIfNeededByRun=no

WizardSmallImageFile=.\assets\setup.bmp

; Windows 10 minimum
MinVersion=10.0.10240

; Pages simplifiees pour installation rapide
DisableDirPage=no
DisableFinishedPage=no
DisableReadyMemo=yes
DisableReadyPage=yes
DisableStartupPrompt=yes

SetupMutex=DromadaireSetupMutex

[Languages]
Name: "french"; MessagesFile: "compiler:Languages\French.isl"

[LangOptions]
DialogFontSize=12

[Components]
Name: "main"; Description: "Application Dromadaire"; Types: full compact custom; Flags: fixed
#ifdef BUNDLE_MODELS
Name: "models"; Description: "Modeles IA pre-installes"; Types: full
Name: "models\embedding"; Description: "Embedding RAG (snowflake-arctic-embed:33m, 65 Mo)"; Types: full
Name: "models\smollm2_135m"; Description: "SmolLM2 135M (ultra-leger, 270 Mo)"; Types: full
Name: "models\smollm2_360m"; Description: "SmolLM2 360M (leger, meilleur, 725 Mo)"; Types: full
Name: "models\qwen05b"; Description: "Qwen2.5 0.5B (397 Mo)"; Types: full
Name: "models\qwen15b"; Description: "Qwen2.5 1.5B (986 Mo)"; Types: full
Name: "models\qwen3b"; Description: "Qwen2.5 3B (1.9 Go)"; Types: full
Name: "models\qwen05b_abl"; Description: "Qwen2.5 0.5B abliterated - sans censure (397 Mo)"; Types: full
Name: "models\qwen15b_abl"; Description: "Qwen2.5 1.5B abliterated - sans censure (986 Mo)"; Types: full
Name: "models\qwen3b_abl"; Description: "Qwen2.5 3B abliterated - sans censure (2.1 Go)"; Types: full
#endif

[Dirs]
Name: "{app}\models"

[Tasks]
Name: "desktopicon"; Description: "Creer un raccourci sur le Bureau"; GroupDescription: "Raccourcis :"; Flags: checkedonce

[Files]
; Application GUI Dromadaire
Source: "..\dist\dromadaire.exe"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion 64bit; BeforeInstall: TaskKill('{#MyAppExeName}')

; Serveur Ollama (moteur d'inference)
Source: "..\dist\windows-amd64\ollama.exe"; DestDir: "{app}"; DestName: "{#MyServerExeName}"; Flags: ignoreversion 64bit; BeforeInstall: TaskKill('{#MyServerExeName}')

; Bibliotheques backend (CPU, CUDA, etc.)
Source: "..\dist\windows-amd64\lib\ollama\*"; DestDir: "{app}\lib\ollama\"; Flags: ignoreversion 64bit recursesubdirs

; Moteurs CPU lamazero : llama.cpp officiel + fork TurboQuant (runtime VC++ requis)
Source: "..\dist\windows-amd64\lib\lamazero\*.dll"; DestDir: "{app}\lib\lamazero\"; Flags: ignoreversion 64bit

; VC++ Redistributable (si necessaire)
#if FileExists("..\dist\windows-amd64\vc_redist.x64.exe")
Source: "..\dist\windows-amd64\vc_redist.x64.exe"; DestDir: "{tmp}"; Check: vc_redist_needed(); Flags: deleteafterinstall
#endif

#ifdef BUNDLE_MODELS
; --- Modeles pre-installes (blobs partages + manifestes par composant) ---
; Les blobs sont partages entre modeles (SHA-256) ; on les installe tous,
; onlyifdoesntexist evite d'ecraser ceux deja presents.
#if DirExists("..\dist\bundled-models\blobs")
Source: "..\dist\bundled-models\blobs\*"; DestDir: "{app}\models\blobs\"; Components: models; Flags: ignoreversion onlyifdoesntexist
#endif

; snowflake-arctic-embed:33m (embedding RAG)
#if DirExists("..\dist\bundled-models\manifests\registry.ollama.ai\library\snowflake-arctic-embed")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\library\snowflake-arctic-embed\*"; DestDir: "{app}\models\manifests\registry.ollama.ai\library\snowflake-arctic-embed\"; Components: models\embedding; Flags: ignoreversion recursesubdirs createallsubdirs onlyifdoesntexist
#endif

; qwen2.5-0.5b abliterated (HuggingFace) - manifestes sous hf.co/
#if DirExists("..\dist\bundled-models\manifests\hf.co\mradermacher\Qwen2.5-0.5B-Instruct-abliterated-GGUF")
Source: "..\dist\bundled-models\manifests\hf.co\mradermacher\Qwen2.5-0.5B-Instruct-abliterated-GGUF\*"; DestDir: "{app}\models\manifests\hf.co\mradermacher\Qwen2.5-0.5B-Instruct-abliterated-GGUF\"; Components: models\qwen05b_abl; Flags: ignoreversion recursesubdirs createallsubdirs onlyifdoesntexist
#endif

; qwen2.5-1.5b abliterated (HuggingFace)
#if DirExists("..\dist\bundled-models\manifests\hf.co\mradermacher\Qwen2.5-1.5B-Instruct-abliterated-GGUF")
Source: "..\dist\bundled-models\manifests\hf.co\mradermacher\Qwen2.5-1.5B-Instruct-abliterated-GGUF\*"; DestDir: "{app}\models\manifests\hf.co\mradermacher\Qwen2.5-1.5B-Instruct-abliterated-GGUF\"; Components: models\qwen15b_abl; Flags: ignoreversion recursesubdirs createallsubdirs onlyifdoesntexist
#endif

; qwen2.5-3b abliterated (HuggingFace)
#if DirExists("..\dist\bundled-models\manifests\hf.co\mradermacher\Qwen2.5-3B-Instruct-abliterated-GGUF")
Source: "..\dist\bundled-models\manifests\hf.co\mradermacher\Qwen2.5-3B-Instruct-abliterated-GGUF\*"; DestDir: "{app}\models\manifests\hf.co\mradermacher\Qwen2.5-3B-Instruct-abliterated-GGUF\"; Components: models\qwen3b_abl; Flags: ignoreversion recursesubdirs createallsubdirs onlyifdoesntexist
#endif

; smollm2:135m (manifeste tag)
#if FileExists("..\dist\bundled-models\manifests\registry.ollama.ai\library\smollm2\135m")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\library\smollm2\135m"; DestDir: "{app}\models\manifests\registry.ollama.ai\library\smollm2\"; Components: models\smollm2_135m; Flags: ignoreversion onlyifdoesntexist
#endif

; smollm2:360m (manifeste tag)
#if FileExists("..\dist\bundled-models\manifests\registry.ollama.ai\library\smollm2\360m")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\library\smollm2\360m"; DestDir: "{app}\models\manifests\registry.ollama.ai\library\smollm2\"; Components: models\smollm2_360m; Flags: ignoreversion onlyifdoesntexist
#endif

; qwen2.5:0.5b (manifeste tag)
#if FileExists("..\dist\bundled-models\manifests\registry.ollama.ai\library\qwen2.5\0.5b")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\library\qwen2.5\0.5b"; DestDir: "{app}\models\manifests\registry.ollama.ai\library\qwen2.5\"; Components: models\qwen05b; Flags: ignoreversion onlyifdoesntexist
#endif

; qwen2.5:1.5b (manifeste tag)
#if FileExists("..\dist\bundled-models\manifests\registry.ollama.ai\library\qwen2.5\1.5b")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\library\qwen2.5\1.5b"; DestDir: "{app}\models\manifests\registry.ollama.ai\library\qwen2.5\"; Components: models\qwen15b; Flags: ignoreversion onlyifdoesntexist
#endif

; qwen2.5:3b (manifeste tag)
#if FileExists("..\dist\bundled-models\manifests\registry.ollama.ai\library\qwen2.5\3b")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\library\qwen2.5\3b"; DestDir: "{app}\models\manifests\registry.ollama.ai\library\qwen2.5\"; Components: models\qwen3b; Flags: ignoreversion onlyifdoesntexist
#endif

; Alias lamazero/ (manifestes seuls, blobs partages)
#if DirExists("..\dist\bundled-models\manifests\registry.ollama.ai\lamazero")
Source: "..\dist\bundled-models\manifests\registry.ollama.ai\lamazero\*"; DestDir: "{app}\models\manifests\registry.ollama.ai\lamazero\"; Components: models; Flags: ignoreversion recursesubdirs createallsubdirs onlyifdoesntexist
#endif
#endif

; Icone
Source: ".\assets\app.ico"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
; Menu Demarrer
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\app.ico"
Name: "{userprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\app.ico"

; Raccourci Bureau (optionnel)
Name: "{userdesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\app.ico"; Tasks: desktopicon

[InstallDelete]
Type: filesandordirs; Name: "{app}\lib\ollama"
Type: filesandordirs; Name: "{app}\lib\lamazero"

[Run]
; Installer VC++ Redistributable si necessaire
#if FileExists("..\dist\windows-amd64\vc_redist.x64.exe")
Filename: "{tmp}\vc_redist.x64.exe"; Parameters: "/install /passive /norestart"; Check: vc_redist_needed(); StatusMsg: "Installation des composants Visual C++..."; Flags: waituntilterminated
#endif

; Lancer Dromadaire apres installation
Filename: "{app}\{#MyAppExeName}"; Description: "Lancer {#MyAppName}"; Flags: postinstall nowait skipifsilent

[UninstallRun]
Filename: "taskkill"; Parameters: "/im ""{#MyAppExeName}"" /f /t"; Flags: runhidden
Filename: "taskkill"; Parameters: "/im ""{#MyServerExeName}"" /f /t"; Flags: runhidden
Filename: "{cmd}"; Parameters: "/c timeout 5"; Flags: runhidden

[UninstallDelete]
Type: filesandordirs; Name: "{%TEMP}\ollama*"
Type: filesandordirs; Name: "{%LOCALAPPDATA}\Ollama"
Type: filesandordirs; Name: "{app}\models"

[Registry]
; Ajouter au PATH utilisateur
Root: HKCU; Subkey: "Environment"; \
    ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; \
    Check: NeedsAddPath('{app}')

[Messages]
WelcomeLabel1=Bienvenue dans l'installation de Dromadaire
WelcomeLabel2=Dromadaire v7.9 par INTELLIGENCE PRIVEE%n%nVotre assistant IA local et confidentiel.%nAucune telemetrie, aucune donnee envoyee.%n%nCliquez sur Suivant pour continuer.
FinishedHeadingLabel=Installation terminee
FinishedLabel=Dromadaire a ete installe avec succes.%n%nVous pouvez maintenant lancer l'application depuis le Bureau ou le menu Demarrer.

[Code]

function NeedsAddPath(Param: string): boolean;
var
  OrigPath: string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER,
    'Environment',
    'Path', OrigPath)
  then begin
    Result := True;
    exit;
  end;
  Result := Pos(';' + ExpandConstant(Param) + ';', ';' + OrigPath + ';') = 0;
end;

{ --- Detection du VC++ Runtime --- }
const VCRTL_MIN_V1 = 14;
const VCRTL_MIN_V2 = 40;
const VCRTL_MIN_V3 = 33807;
const VCRTL_MIN_V4 = 0;

function vc_redist_needed(): Boolean;
var
  sRegKey: string;
  v1: Cardinal;
  v2: Cardinal;
  v3: Cardinal;
  v4: Cardinal;
begin
  sRegKey := 'SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\x64';
  if (RegQueryDWordValue(HKEY_LOCAL_MACHINE, sRegKey, 'Major', v1) and
      RegQueryDWordValue(HKEY_LOCAL_MACHINE, sRegKey, 'Minor', v2) and
      RegQueryDWordValue(HKEY_LOCAL_MACHINE, sRegKey, 'Bld', v3) and
      RegQueryDWordValue(HKEY_LOCAL_MACHINE, sRegKey, 'RBld', v4)) then
  begin
    Log('VC Redist version: ' + IntToStr(v1) +
        '.' + IntToStr(v2) + '.' + IntToStr(v3) +
        '.' + IntToStr(v4));
    Result := not (
        (v1 > VCRTL_MIN_V1) or ((v1 = VCRTL_MIN_V1) and
         ((v2 > VCRTL_MIN_V2) or ((v2 = VCRTL_MIN_V2) and
          ((v3 > VCRTL_MIN_V3) or ((v3 = VCRTL_MIN_V3) and
           (v4 >= VCRTL_MIN_V4)))))));
  end
  else
    Result := TRUE;
end;

{ --- Taille du dossier modeles pour desinstallation --- }
function GetDirSize(Path: String): Int64;
var
  FindRec: TFindRec;
  FilePath: string;
  Size: Int64;
begin
  if FindFirst(Path + '\*', FindRec) then begin
    Result := 0;
    try
      repeat
        if (FindRec.Name <> '.') and (FindRec.Name <> '..') then begin
          FilePath := Path + '\' + FindRec.Name;
          if (FindRec.Attributes and FILE_ATTRIBUTE_DIRECTORY) <> 0 then begin
            Size := GetDirSize(FilePath);
          end else begin
            Size := Int64(FindRec.SizeHigh) shl 32 + FindRec.SizeLow;
          end;
          Result := Result + Size;
        end;
      until not FindNext(FindRec);
    finally
      FindClose(FindRec);
    end;
  end else begin
    Log(Format('Failed to list %s', [Path]));
    Result := -1;
  end;
end;

var
  DeleteModelsChecked: Boolean;
  ModelsDir: string;

procedure InitializeUninstallProgressForm();
var
  UninstallPage: TNewNotebookPage;
  UninstallButton: TNewButton;
  DeleteModelsCheckbox: TNewCheckBox;
  OriginalCancelButtonEnabled: Boolean;
  OriginalCancelButtonModalResult: Integer;
  ctrl: TWinControl;
  ModelsSize: Int64;
begin
  if not UninstallSilent then begin
    ctrl := UninstallProgressForm.CancelButton;
    UninstallButton := TNewButton.Create(UninstallProgressForm);
    UninstallButton.Parent := UninstallProgressForm;
    UninstallButton.Left := ctrl.Left - ctrl.Width - ScaleX(10);
    UninstallButton.Top := ctrl.Top;
    UninstallButton.Width := ctrl.Width;
    UninstallButton.Height := ctrl.Height;
    UninstallButton.TabOrder := ctrl.TabOrder;
    UninstallButton.Caption := 'Desinstaller';
    UninstallButton.ModalResult := mrOK;
    UninstallProgressForm.CancelButton.TabOrder := UninstallButton.TabOrder + 1;

    UninstallPage := TNewNotebookPage.Create(UninstallProgressForm);
    UninstallPage.Notebook := UninstallProgressForm.InnerNotebook;
    UninstallPage.Parent := UninstallProgressForm.InnerNotebook;
    UninstallPage.Align := alClient;
    UninstallProgressForm.InnerNotebook.ActivePage := UninstallPage;

    ctrl := UninstallProgressForm.StatusLabel;
    with TNewStaticText.Create(UninstallProgressForm) do begin
      Parent := UninstallPage;
      Top := ctrl.Top;
      Left := ctrl.Left;
      Width := ctrl.Width;
      Height := ctrl.Height;
      AutoSize := False;
      ShowAccelChar := False;
      Caption := '';
    end;

    ModelsDir := ExpandConstant('{app}\models');
    if (DirExists(ModelsDir + '\blobs')) then begin
      ModelsSize := GetDirSize(ModelsDir);
    end;

    DeleteModelsCheckbox := TNewCheckBox.Create(UninstallProgressForm);
    DeleteModelsCheckbox.Parent := UninstallPage;
    DeleteModelsCheckbox.Top := ctrl.Top + ScaleY(30);
    DeleteModelsCheckbox.Left := ctrl.Left;
    DeleteModelsCheckbox.Width := ScaleX(400);
    if ModelsSize > 1024*1024*1024 then begin
      DeleteModelsCheckbox.Caption := 'Supprimer les modeles (' + IntToStr(ModelsSize/(1024*1024*1024)) + ' Go)';
    end else if ModelsSize > 1024*1024 then begin
      DeleteModelsCheckbox.Caption := 'Supprimer les modeles (' + IntToStr(ModelsSize/(1024*1024)) + ' Mo)';
    end else begin
      DeleteModelsCheckbox.Caption := 'Supprimer les modeles';
    end;
    DeleteModelsCheckbox.Checked := False;

    OriginalCancelButtonEnabled := UninstallProgressForm.CancelButton.Enabled;
    OriginalCancelButtonModalResult := UninstallProgressForm.CancelButton.ModalResult;

    UninstallProgressForm.PageNameLabel.Caption := '';
    UninstallProgressForm.PageDescriptionLabel.Caption := '';
    UninstallProgressForm.CancelButton.Enabled := True;
    UninstallProgressForm.CancelButton.ModalResult := mrCancel;

    if UninstallProgressForm.ShowModal = mrCancel then Abort;

    UninstallButton.Visible := False;
    UninstallProgressForm.CancelButton.Enabled := OriginalCancelButtonEnabled;
    UninstallProgressForm.CancelButton.ModalResult := OriginalCancelButtonModalResult;
    UninstallProgressForm.InnerNotebook.ActivePage := UninstallProgressForm.InstallingPage;

    DeleteModelsChecked := DeleteModelsCheckbox.Checked;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usDone then begin
    if DeleteModelsChecked then begin
      Log('Nettoyage des modeles demande');
      DelTree(ModelsDir + '\blobs', True, True, True);
      DelTree(ModelsDir + '\manifests', True, True, True);
    end else begin
      Log('Conservation des modeles');
    end;
  end;
end;

procedure TaskKill(FileName: String);
var
  ResultCode: Integer;
begin
  Exec('taskkill.exe', '/f /im ' + '"' + FileName + '"', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
end;

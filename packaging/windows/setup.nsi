Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "FILM2GETHER"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\FILM2GETHER"
RequestExecutionLevel user
SetCompressor /SOLID lzma
VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1033 "ProductName" "FILM2GETHER"
VIAddVersionKey /LANG=1033 "FileDescription" "FILM2GETHER Setup"
VIAddVersionKey /LANG=1033 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1033 "LegalCopyright" "Copyright (c) 2026 Ashirwad Upadhyay and FILM2GETHER contributors"
!define MUI_ICON "film2gether.ico"
!define MUI_UNICON "film2gether.ico"
!define MUI_WELCOMEPAGE_TITLE "Install FILM2GETHER ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Host a movie night from your computer. Setup adds shortcuts to your desktop and Start menu.$\r$\n$\r$\nOn first launch, FILM2GETHER checks for FFmpeg, FFprobe and Cloudflare Tunnel. It asks permission to download missing tools (up to 175 MB). Allow about 500 MB of free space for setup."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\FILM2GETHER.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\FILM2GETHER"
!define OLDKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Cinelink"
!define OLDAPP "$LOCALAPPDATA\Programs\Cinelink"
!macro CheckEvent app
  System::Call 'kernel32::OpenEventW(i 0x100000, i 0, w "Local\${app}.Cinema.Activate") p.r0'
  ${If} $0 != 0
    System::Call 'kernel32::CloseHandle(p r0)'
    MessageBox MB_OK|MB_ICONEXCLAMATION "Exit ${app} from the tray. Then run setup again." /SD IDOK
    Abort
  ${EndIf}
!macroend
!macro RequireClosed
  !insertmacro CheckEvent FILM2GETHER
  !insertmacro CheckEvent Cinelink
!macroend
Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK "FILM2GETHER requires 64-bit Windows." /SD IDOK
    Abort
  ${EndIf}
  !insertmacro RequireClosed
FunctionEnd
Function un.onInit
  !insertmacro RequireClosed
FunctionEnd
Section "FILM2GETHER"
  !insertmacro RequireClosed
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  File "/oname=FILM2GETHER.exe" "${BINARY}"
  File "..\..\LICENSE"
  File "..\..\THIRD_PARTY_NOTICES.txt"
  File "..\..\docs\FILM2GETHER-Guide.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$DESKTOP\FILM2GETHER.lnk" "$INSTDIR\FILM2GETHER.exe"
  CreateShortcut "$SMPROGRAMS\FILM2GETHER.lnk" "$INSTDIR\FILM2GETHER.exe"
  WriteRegStr HKCU "${KEY}" "DisplayName" "FILM2GETHER"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\FILM2GETHER.exe"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
  ; Keep tools and user files. Only retire the known per-user installation.
  ReadRegStr $1 HKCU "${OLDKEY}" "UninstallString"
  ${If} $1 == '"${OLDAPP}\Uninstall.exe"'
    ClearErrors
    Delete "${OLDAPP}\Cinelink.exe"
    ${If} ${Errors}
      MessageBox MB_OK|MB_ICONEXCLAMATION "Exit Cinelink and run Setup again to finish the upgrade." /SD IDOK
      Abort
    ${EndIf}
    Delete "$DESKTOP\Cinelink.lnk"
    Delete "$SMPROGRAMS\Cinelink.lnk"
    Delete "${OLDAPP}\Cinelink-Guide.txt"
    Delete "${OLDAPP}\LICENSE"
    Delete "${OLDAPP}\THIRD_PARTY_NOTICES.txt"
    Delete "${OLDAPP}\Uninstall.exe"
    RMDir "${OLDAPP}"
    DeleteRegKey HKCU "${OLDKEY}"
  ${EndIf}
SectionEnd
Section "Uninstall"
  SetShellVarContext current
  Delete "$DESKTOP\FILM2GETHER.lnk"
  Delete "$SMPROGRAMS\FILM2GETHER.lnk"
  Delete "$INSTDIR\FILM2GETHER.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.txt"
  Delete "$INSTDIR\FILM2GETHER-Guide.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$LOCALAPPDATA\FILM2GETHER\tools\ffmpeg-9.1\ffmpeg.exe"
  Delete "$LOCALAPPDATA\FILM2GETHER\tools\ffmpeg-9.1\ffprobe.exe"
  Delete "$LOCALAPPDATA\FILM2GETHER\tools\cloudflared-2026.12.0\cloudflared.exe"
  RMDir "$LOCALAPPDATA\FILM2GETHER\tools\ffmpeg-9.1"
  RMDir "$LOCALAPPDATA\FILM2GETHER\tools\cloudflared-2026.12.0"
  RMDir "$LOCALAPPDATA\FILM2GETHER\tools"
  RMDir "$LOCALAPPDATA\FILM2GETHER"
  DeleteRegKey HKCU "${KEY}"
SectionEnd

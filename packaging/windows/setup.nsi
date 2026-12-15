Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "Cinelink"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\Cinelink"
RequestExecutionLevel user
SetCompressor /SOLID lzma
VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1033 "ProductName" "Cinelink"
VIAddVersionKey /LANG=1033 "FileDescription" "Cinelink Setup"
VIAddVersionKey /LANG=1033 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1033 "LegalCopyright" "Copyright (c) 2026 Ashirwad Upadhyay and Cinelink contributors"
!define MUI_ICON "cinelink.ico"
!define MUI_UNICON "cinelink.ico"
!define MUI_WELCOMEPAGE_TITLE "Install Cinelink ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Host a movie night from your computer. Setup adds shortcuts to your desktop and Start menu.$\r$\n$\r$\nOn first launch, Cinelink checks for FFmpeg, FFprobe and Cloudflare Tunnel. It asks permission to download missing tools (up to 175 MB). Allow about 500 MB of free space for setup."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\Cinelink.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Cinelink"
!macro RequireClosed
  System::Call 'kernel32::OpenEventW(i 0x100000, i 0, w "Local\Cinelink.Cinema.Activate") p.r0'
  ${If} $0 != 0
    System::Call 'kernel32::CloseHandle(p r0)'
    MessageBox MB_OK|MB_ICONEXCLAMATION "Right-click the Cinelink tray icon and select Exit Cinelink. Then run setup again." /SD IDOK
    Abort
  ${EndIf}
!macroend
Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK "Cinelink requires 64-bit Windows." /SD IDOK
    Abort
  ${EndIf}
  !insertmacro RequireClosed
FunctionEnd
Function un.onInit
  !insertmacro RequireClosed
FunctionEnd
Section "Cinelink"
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  File "/oname=Cinelink.exe" "${BINARY}"
  File "..\..\LICENSE"
  File "..\..\THIRD_PARTY_NOTICES.txt"
  File "..\..\docs\Cinelink-Guide.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$DESKTOP\Cinelink.lnk" "$INSTDIR\Cinelink.exe"
  CreateShortcut "$SMPROGRAMS\Cinelink.lnk" "$INSTDIR\Cinelink.exe"
  WriteRegStr HKCU "${KEY}" "DisplayName" "Cinelink"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\Cinelink.exe"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
SectionEnd
Section "Uninstall"
  SetShellVarContext current
  Delete "$DESKTOP\Cinelink.lnk"
  Delete "$SMPROGRAMS\Cinelink.lnk"
  Delete "$INSTDIR\Cinelink.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.txt"
  Delete "$INSTDIR\Cinelink-Guide.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$LOCALAPPDATA\Cinelink\tools\ffmpeg-9.1\ffmpeg.exe"
  Delete "$LOCALAPPDATA\Cinelink\tools\ffmpeg-9.1\ffprobe.exe"
  Delete "$LOCALAPPDATA\Cinelink\tools\cloudflared-2026.12.0\cloudflared.exe"
  RMDir "$LOCALAPPDATA\Cinelink\tools\ffmpeg-9.1"
  RMDir "$LOCALAPPDATA\Cinelink\tools\cloudflared-2026.12.0"
  RMDir "$LOCALAPPDATA\Cinelink\tools"
  RMDir "$LOCALAPPDATA\Cinelink"
  DeleteRegKey HKCU "${KEY}"
SectionEnd

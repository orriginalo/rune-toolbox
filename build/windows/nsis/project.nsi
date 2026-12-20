Unicode true
!define INFO_PROJECTNAME "rune-toolbox"
!define INFO_COMPANYNAME "runedeluxe"
!define INFO_PRODUCTNAME "Rune Toolbox"
!define INFO_PRODUCTVERSION "0.24.1"
!define INFO_COPYRIGHT "© 2026 runedeluxe"
!define PRODUCT_EXECUTABLE "rune-toolbox.exe"
!define WAILS_INSTALL_SCOPE "user"
!define REQUEST_EXECUTION_LEVEL "user"
!include "wails_tools.nsh"
!include "MUI2.nsh"

!ifndef OUTPUT_FILE
 !define OUTPUT_FILE "..\..\..\bin\RuneToolbox-${INFO_PRODUCTVERSION}-windows-amd64-installer.exe"
!endif
Name "Rune Toolbox"
OutFile "${OUTPUT_FILE}"
InstallDir "$LOCALAPPDATA\runedeluxe\programs\rune-toolbox"
ManifestDPIAware true
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIAddVersionKey "ProductName" "Rune Toolbox"
VIAddVersionKey "FileDescription" "Rune Toolbox Installer"
VIAddVersionKey "CompanyName" "runedeluxe"
VIAddVersionKey "FileVersion" "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright" "${INFO_COPYRIGHT}"
!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\rune-toolbox.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Запустить Rune Toolbox"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Russian"
ShowInstDetails show

Function .onInit
 !insertmacro wails.checkArchitecture
 SetShellVarContext current
 StrCpy $INSTDIR "$LOCALAPPDATA\runedeluxe\programs\rune-toolbox"
FunctionEnd

Function CheckClosed
 IfFileExists "$INSTDIR\rune-toolbox.exe" 0 done
 retry:
 System::Call 'kernel32::CreateFileW(w "$INSTDIR\rune-toolbox.exe", i 0x40000000, i 7, p 0, i 3, i 0x80, p 0) p.r0'
 StrCmp $0 -1 locked
 System::Call 'kernel32::CloseHandle(p r0)'
 Goto done
 locked:
 IfSilent abort
 MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Завершите Rune Toolbox через Quit в меню трея, затем повторите установку." IDRETRY retry
 abort:
 SetErrorLevel 2
 Quit
 done:
FunctionEnd

Section "Rune Toolbox"
 Call CheckClosed
 !insertmacro wails.webview2runtime
 SetOutPath "$INSTDIR"
 !insertmacro wails.files
 CreateShortcut "$SMPROGRAMS\Rune Toolbox.lnk" "$INSTDIR\rune-toolbox.exe"
 !insertmacro wails.writeUninstaller
SectionEnd

Function un.onInit
 SetShellVarContext current
 SetRegView 64
 StrCpy $INSTDIR "$LOCALAPPDATA\runedeluxe\programs\rune-toolbox"
FunctionEnd
Section "Uninstall"
 ClearErrors
 Delete "$INSTDIR\rune-toolbox.exe"
 IfErrors 0 +3
 MessageBox MB_OK|MB_ICONEXCLAMATION "Завершите Rune Toolbox через меню трея и повторите удаление."
 Abort
 Delete "$INSTDIR\uninstall.exe"
 RMDir "$INSTDIR"
 Delete "$SMPROGRAMS\Rune Toolbox.lnk"
 DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "Rune Toolbox"
 DeleteRegKey HKCU "${UNINST_KEY}"
 ; Shared data, installed modules and backup archives are deliberately retained.
SectionEnd

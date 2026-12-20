Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 32
SetDatablockOptimize on
CRCCheck force
ShowInstDetails nevershow
ShowUninstDetails nevershow
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "x64.nsh"
!include "FileFunc.nsh"

!define APP "MyBilibili"
!define EXE "MyBilibili.exe"
!define UNEXE "卸载 MyBilibili.exe"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\local.mybilibili.desktop"
!define MARKER ".mybilibili-install.ini"
Name "${APP} ${VERSION}"
Caption "安装 MyBilibili ${VERSION}"
UninstallCaption "卸载 MyBilibili"
BrandingText "MyBilibili    ·    Windows x64"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\MyBilibili"
VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=2052 "ProductName" "MyBilibili"
VIAddVersionKey /LANG=2052 "FileDescription" "MyBilibili 安装程序 (Windows x64)"
VIAddVersionKey /LANG=2052 "FileVersion" "${VERSION}.0"
VIAddVersionKey /LANG=2052 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=2052 "LegalCopyright" "MyBilibili · MyDouyin and mpv contributors"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "安装 MyBilibili ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "适用于 64 位 Windows 的哔哩哔哩观看客户端。$\r$\n$\r$\n本安装包已包含 libmpv 播放内核，安装时无需联网。$\r$\n$\r$\n只为当前用户安装。请选择可写的独立文件夹，账号和观看记录会保存在该文件夹的 data 目录中。"
!insertmacro MUI_PAGE_WELCOME
!define MUI_DIRECTORYPAGE_TEXT_TOP "请选择一个空文件夹，或选择之前由此安装程序创建的目录。便携版请保留在原处。"
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE CheckDirectory
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!define MUI_FINISHPAGE_SHOWREADME
!define MUI_FINISHPAGE_SHOWREADME_TEXT "创建桌面快捷方式"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION DesktopLink
!insertmacro MUI_PAGE_FINISH
!define MUI_UNCONFIRMPAGE_TEXT_TOP "将移除 MyBilibili 程序、运行库及安装时创建的快捷方式。账号、设置和观看记录会保留在安装目录下的 data 文件夹中。"
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"

Var RegisteredPath

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP|MB_OK "此版本需要 64 位 Windows。" /SD IDOK
    SetErrorLevel 2
    Abort
  ${EndIf}
  SetShellVarContext current
  SetRegView 64
  ReadRegStr $RegisteredPath HKCU "${KEY}" "InstallLocation"
  ${If} $RegisteredPath != ""
    ${If} ${FileExists} "$RegisteredPath\${UNEXE}"
      StrCpy $INSTDIR "$RegisteredPath"
    ${EndIf}
  ${EndIf}
FunctionEnd

; Accept empty directories and folders owned by this installer only.
Function CheckDirectory
  ReadINIStr $0 "$INSTDIR\${MARKER}" "Install" "ID"
  ${If} $0 == "local.mybilibili.desktop"
    Return
  ${EndIf}
  FindFirst $1 $2 "$INSTDIR\*"
  loop:
    StrCmp $2 "" empty
    StrCmp $2 "." next
    StrCmp $2 ".." next
    FindClose $1
    MessageBox MB_ICONEXCLAMATION|MB_OK "此文件夹已包含其他文件。请为 MyBilibili 选择一个空文件夹。" /SD IDOK
    SetErrorLevel 3
    Abort
  next:
    FindNext $1 $2
    Goto loop
  empty:
    FindClose $1
FunctionEnd

!macro VerifyClosed
  IfFileExists "$INSTDIR\${EXE}" 0 ready
  retry:
    ClearErrors
    FileOpen $0 "$INSTDIR\${EXE}" a
    IfErrors locked
    FileClose $0
    Goto ready
  locked:
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "请先退出此目录中的 MyBilibili，确认目录可写后重试。" /SD IDCANCEL IDRETRY retry
    SetErrorLevel 4
    Abort
  ready:
!macroend

Section "MyBilibili"
  Call CheckDirectory
  !insertmacro VerifyClosed
  SetOutPath "$INSTDIR"
  SetOverwrite on
  ClearErrors
  WriteINIStr "$INSTDIR\${MARKER}" "Install" "ID" "local.mybilibili.desktop"
  IfErrors fail
  !include "${PAYLOAD}"
  WriteUninstaller "$INSTDIR\${UNEXE}"
  IfErrors fail
  WriteRegStr HKCU "${KEY}" "DisplayName" "MyBilibili"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\${EXE},0"
  WriteRegStr HKCU "${KEY}" "UninstallString" '$\"$INSTDIR\${UNEXE}$\"'
  WriteRegStr HKCU "${KEY}" "QuietUninstallString" '$\"$INSTDIR\${UNEXE}$\" /S'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
  WriteRegDWORD HKCU "${KEY}" "EstimatedSize" ${SIZEKB}
  IfErrors fail
  IfFileExists "$SMPROGRAMS\MyBilibili.lnk" done
  CreateShortcut "$SMPROGRAMS\MyBilibili.lnk" "$INSTDIR\${EXE}"
  IfErrors done
  WriteINIStr "$INSTDIR\${MARKER}" "Install" "StartLink" "1"
  Goto done
  fail:
    MessageBox MB_ICONSTOP|MB_OK "无法完成安装，请检查可用空间和文件夹写入权限。" /SD IDOK
    SetErrorLevel 5
    Abort
  done:
    SetErrorLevel 0
SectionEnd

Function DesktopLink
  SetOutPath "$INSTDIR"
  IfFileExists "$DESKTOP\MyBilibili.lnk" alternate
  ClearErrors
  CreateShortcut "$DESKTOP\MyBilibili.lnk" "$INSTDIR\${EXE}"
  IfErrors finished
  WriteINIStr "$INSTDIR\${MARKER}" "Install" "DesktopLink" "1"
  Goto finished
  alternate:
    ReadINIStr $0 "$INSTDIR\${MARKER}" "Install" "DesktopLink"
    StrCmp $0 "1" finished
    IfFileExists "$DESKTOP\MyBilibili（安装版）.lnk" finished
    ClearErrors
    CreateShortcut "$DESKTOP\MyBilibili（安装版）.lnk" "$INSTDIR\${EXE}"
    IfErrors finished
    WriteINIStr "$INSTDIR\${MARKER}" "Install" "DesktopLink" "2"
  finished:
FunctionEnd

Section "Uninstall"
  SetShellVarContext current
  SetRegView 64
  ReadINIStr $0 "$INSTDIR\${MARKER}" "Install" "ID"
  StrCmp $0 "local.mybilibili.desktop" verified
  SetErrorLevel 6
  Abort
  verified:
  !insertmacro VerifyClosed
  ReadINIStr $0 "$INSTDIR\${MARKER}" "Install" "StartLink"
  ${If} $0 == "1"
    Delete "$SMPROGRAMS\MyBilibili.lnk"
  ${EndIf}
  ReadINIStr $0 "$INSTDIR\${MARKER}" "Install" "DesktopLink"
  ${If} $0 == "1"
    Delete "$DESKTOP\MyBilibili.lnk"
  ${ElseIf} $0 == "2"
    Delete "$DESKTOP\MyBilibili（安装版）.lnk"
  ${EndIf}
  ReadRegStr $RegisteredPath HKCU "${KEY}" "InstallLocation"
  ${If} $RegisteredPath == $INSTDIR
    DeleteRegKey HKCU "${KEY}"
  ${EndIf}
  !include "${REMOVE_LIST}"
  Delete "$INSTDIR\${UNEXE}"
  IfFileExists "$INSTDIR\data\*.*" keepData
  Delete "$INSTDIR\${MARKER}"
  RMDir "$INSTDIR"
  Goto finish
  keepData:
  DeleteINIStr "$INSTDIR\${MARKER}" "Install" "DesktopLink"
  DeleteINIStr "$INSTDIR\${MARKER}" "Install" "StartLink"
  finish:
  SetErrorLevel 0
SectionEnd

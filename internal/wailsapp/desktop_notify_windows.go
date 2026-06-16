//go:build windows

package wailsapp

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

var (
	desktopNotifySeq         atomic.Int64
	notificationShortcutOnce sync.Once
	notificationShortcutErr  error
)

func desktopNotify(title, body string) error {
	if err := ensureNotificationShortcut(); err != nil {
		return err
	}
	id := "shirashi-reminder-" + strconv.FormatInt(desktopNotifySeq.Add(1), 10)
	return notifications.New().SendNotification(notifications.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
	})
}

func ensureNotificationShortcut() error {
	notificationShortcutOnce.Do(func() {
		notificationShortcutErr = createNotificationShortcut()
	})
	return notificationShortcutErr
}

func createNotificationShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("notification executable path: %w", err)
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return errors.New("APPDATA is empty")
	}
	shortcut := filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Shirashi.lnk")
	if err := os.MkdirAll(filepath.Dir(shortcut), 0o755); err != nil {
		return fmt.Errorf("notification shortcut directory: %w", err)
	}
	script := []byte("\xef\xbb\xbf" + notificationShortcutScript)
	tmp, err := os.CreateTemp("", "shirashi-toast-shortcut-*.ps1")
	if err != nil {
		return fmt.Errorf("notification shortcut script: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(script); err != nil {
		tmp.Close()
		return fmt.Errorf("write notification shortcut script: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close notification shortcut script: %w", err)
	}
	cmd := exec.Command("PowerShell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", tmpName, "-ShortcutPath", shortcut, "-TargetPath", exe, "-AppId", windowsAppUserModelID)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("register notification shortcut: %s: %w", string(out), err)
	}
	return nil
}

const notificationShortcutScript = `
param(
  [Parameter(Mandatory=$true)][string]$ShortcutPath,
  [Parameter(Mandatory=$true)][string]$TargetPath,
  [Parameter(Mandatory=$true)][string]$AppId
)
$ErrorActionPreference = "Stop"
$dir = Split-Path -Parent $ShortcutPath
if (!(Test-Path -LiteralPath $dir)) {
  New-Item -ItemType Directory -Path $dir -Force | Out-Null
}
$shell = New-Object -ComObject WScript.Shell
$shortcut = $shell.CreateShortcut($ShortcutPath)
$shortcut.TargetPath = $TargetPath
$shortcut.WorkingDirectory = Split-Path -Parent $TargetPath
$shortcut.IconLocation = "$TargetPath,0"
$shortcut.Save()
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
using System.Text;

[ComImport, Guid("00021401-0000-0000-C000-000000000046")]
public class CShellLink {}

[ComImport, InterfaceType(ComInterfaceType.InterfaceIsIUnknown), Guid("000214F9-0000-0000-C000-000000000046")]
public interface IShellLinkW {
  void GetPath([Out, MarshalAs(UnmanagedType.LPWStr)] StringBuilder pszFile, int cchMaxPath, IntPtr pfd, uint fFlags);
  void GetIDList(out IntPtr ppidl);
  void SetIDList(IntPtr pidl);
  void GetDescription([Out, MarshalAs(UnmanagedType.LPWStr)] StringBuilder pszName, int cchMaxName);
  void SetDescription([MarshalAs(UnmanagedType.LPWStr)] string pszName);
  void GetWorkingDirectory([Out, MarshalAs(UnmanagedType.LPWStr)] StringBuilder pszDir, int cchMaxPath);
  void SetWorkingDirectory([MarshalAs(UnmanagedType.LPWStr)] string pszDir);
  void GetArguments([Out, MarshalAs(UnmanagedType.LPWStr)] StringBuilder pszArgs, int cchMaxPath);
  void SetArguments([MarshalAs(UnmanagedType.LPWStr)] string pszArgs);
  void GetHotkey(out short pwHotkey);
  void SetHotkey(short wHotkey);
  void GetShowCmd(out int piShowCmd);
  void SetShowCmd(int iShowCmd);
  void GetIconLocation([Out, MarshalAs(UnmanagedType.LPWStr)] StringBuilder pszIconPath, int cchIconPath, out int piIcon);
  void SetIconLocation([MarshalAs(UnmanagedType.LPWStr)] string pszIconPath, int iIcon);
  void SetRelativePath([MarshalAs(UnmanagedType.LPWStr)] string pszPathRel, uint dwReserved);
  void Resolve(IntPtr hwnd, uint fFlags);
  void SetPath([MarshalAs(UnmanagedType.LPWStr)] string pszFile);
}

[ComImport, InterfaceType(ComInterfaceType.InterfaceIsIUnknown), Guid("0000010b-0000-0000-C000-000000000046")]
public interface IPersistFile {
  void GetClassID(out Guid pClassID);
  void IsDirty();
  void Load([MarshalAs(UnmanagedType.LPWStr)] string pszFileName, uint dwMode);
  void Save([MarshalAs(UnmanagedType.LPWStr)] string pszFileName, bool fRemember);
  void SaveCompleted([MarshalAs(UnmanagedType.LPWStr)] string pszFileName);
  void GetCurFile([MarshalAs(UnmanagedType.LPWStr)] out string ppszFileName);
}

[ComImport, InterfaceType(ComInterfaceType.InterfaceIsIUnknown), Guid("00000138-0000-0000-C000-000000000046")]
public interface IPropertyStore {
  void GetCount(out uint cProps);
  void GetAt(uint iProp, out PROPERTYKEY pkey);
  void GetValue(ref PROPERTYKEY key, out PROPVARIANT pv);
  void SetValue(ref PROPERTYKEY key, ref PROPVARIANT pv);
  void Commit();
}

[StructLayout(LayoutKind.Sequential, Pack=4)]
public struct PROPERTYKEY {
  public Guid fmtid;
  public uint pid;
  public PROPERTYKEY(Guid fmtid, uint pid) {
    this.fmtid = fmtid;
    this.pid = pid;
  }
}

[StructLayout(LayoutKind.Explicit)]
public struct PROPVARIANT {
  [FieldOffset(0)] public ushort vt;
  [FieldOffset(8)] public IntPtr p;
}

public static class ShortcutPropertyWriter {
  [DllImport("Ole32.dll")]
  private static extern int PropVariantClear(ref PROPVARIANT pvar);

  public static void SetAppUserModelId(string shortcutPath, string appId) {
    var link = (IShellLinkW)new CShellLink();
    var file = (IPersistFile)link;
    file.Load(shortcutPath, 0);
    var store = (IPropertyStore)link;
    var key = new PROPERTYKEY(new Guid("9F4C2855-9F79-4B39-A8D0-E1D42DE1D5F3"), 5);
    var pv = new PROPVARIANT();
    pv.vt = 31;
    pv.p = Marshal.StringToCoTaskMemUni(appId);
    try {
      store.SetValue(ref key, ref pv);
      store.Commit();
      file.Save(shortcutPath, true);
    } finally {
      PropVariantClear(ref pv);
    }
  }
}
"@
[ShortcutPropertyWriter]::SetAppUserModelId($ShortcutPath, $AppId)
`

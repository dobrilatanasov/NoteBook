package main

// The app used to be called NotePad. Its .exe was NotePad.exe, and Windows
// can redirect any program named notepad.exe to another editor (Notepad++
// offers to do that), so it was renamed. This file carries an old
// install over: the pages folder, the settings, and the program itself.

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	legacyName         = "NotePad"
	legacyKeyUninstall = `Software\Microsoft\Windows\CurrentVersion\Uninstall\NotePad`
	legacyKeyProgID    = `Software\Classes\NotePad.Page`
)

// legacyNotebookDir is Documents\NotePad, or a test folder.
func legacyNotebookDir() string {
	if os.Getenv("NOTEBOOK_HOME") != "" {
		return os.Getenv("NOTEBOOK_LEGACY_DIR") // only set by tests
	}
	return filepath.Join(filepath.Dir(notebookDir()), legacyName)
}

func legacySettingsPath() string {
	if os.Getenv("NOTEBOOK_HOME") != "" {
		return ""
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, legacyName, "settings.ini")
}

func legacyInstallDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", legacyName)
}

func legacyInstalled() bool {
	_, err := os.Stat(filepath.Join(legacyInstallDir(), legacyName+".exe"))
	return err == nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// moveLegacyNotebook renames Documents\NotePad to Documents\NoteBook when
// only the old one exists. A refusal by Windows (Controlled folder access)
// is returned so the caller can ask to allow the app; any other problem
// leaves the old folder where it is.
func moveLegacyNotebook() error {
	old, cur := legacyNotebookDir(), notebookDir()
	if old == "" || !exists(old) || exists(cur) {
		return nil
	}
	err := os.Rename(old, cur)
	if err != nil && errors.Is(err, fs.ErrPermission) {
		return err
	}
	return nil
}

// fixLegacyPath points a path inside the old folder at the new one.
func fixLegacyPath(p string) string {
	old := legacyNotebookDir()
	if old == "" || !strings.HasPrefix(strings.ToLower(p), strings.ToLower(old)+`\`) {
		return p
	}
	if exists(p) {
		return p // the old folder is still in use
	}
	return filepath.Join(notebookDir(), p[len(old)+1:])
}

// removeLegacyInstall takes away the old NotePad program, shortcuts and
// registry entries. The pages are not touched.
func removeLegacyInstall() {
	os.Remove(filepath.Join(knownFolder(folderPrograms), legacyName+".lnk"))
	os.Remove(filepath.Join(knownFolder(folderDesktop), legacyName+".lnk"))
	call(pRegDeleteTreeW, hkcu, uintptr(unsafe.Pointer(u16(legacyKeyUninstall))))
	call(pRegDeleteTreeW, hkcu, uintptr(unsafe.Pointer(u16(legacyKeyProgID))))
	call(pRegDeleteKeyValueW, hkcu, uintptr(unsafe.Pointer(u16(keyOpenWith))), uintptr(unsafe.Pointer(u16("NotePad.Page"))))
	if p := legacySettingsPath(); p != "" {
		os.RemoveAll(filepath.Dir(p))
	}
	dir := legacyInstallDir()
	if exists(dir) && os.RemoveAll(dir) != nil {
		// still running: remove it a little later
		cmd := exec.Command("cmd.exe", "/c", `ping -n 6 127.0.0.1 >nul & rmdir /s /q "`+dir+`"`)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		cmd.Start()
	}
}

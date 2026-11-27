package main

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Set at build time with -ldflags "-X main.releaseURL=https://.../VatyCord-Windows.zip".
// Keep empty in source until the owner publishes the app package.
var releaseURL = ""

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	messageBoxW = user32.NewProc("MessageBoxW")
)

func main() {
	if !strings.HasPrefix(releaseURL, "https://") {
		show("VatyCord Installer", "Instalátor ještě není nakonfigurovaný.\n\nNejdřív je potřeba zveřejnit VatyCord-Windows.zip a při sestavení instalátoru nastavit jeho přímou HTTPS adresu. Tohle okno už po uživateli nebude chtít URL.", 0x10)
		return
	}

	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	if base == "" {
		show("VatyCord Installer", "Nepodařilo se najít uživatelskou složku Windows.", 0x10)
		return
	}
	installDir := filepath.Join(base, "Programs", "VatyCord")
	if err := os.MkdirAll(installDir, 0755); err != nil {
		show("VatyCord Installer", "Nelze vytvořit instalační složku:\n"+err.Error(), 0x10)
		return
	}

	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("vatycord-%d.zip", time.Now().UnixNano()))
	defer os.Remove(tmp)
	if err := download(releaseURL, tmp); err != nil {
		show("VatyCord Installer", "Stažení VatyCordu se nepodařilo:\n"+err.Error(), 0x10)
		return
	}
	if err := unzip(tmp, installDir); err != nil {
		show("VatyCord Installer", "Instalace souborů se nepodařila:\n"+err.Error(), 0x10)
		return
	}
	exe, err := findExe(installDir)
	if err != nil {
		show("VatyCord Installer", "Stažený balíček neobsahuje VatyCord.exe. Zkontroluj vydaný VatyCord-Windows.zip.", 0x10)
		return
	}
	createShortcuts(exe)
	if err := exec.Command(exe).Start(); err != nil {
		show("VatyCord Installer", "VatyCord se nainstaloval, ale nepodařilo se ho spustit:\n"+err.Error(), 0x10)
		return
	}
	show("VatyCord Installer", "VatyCord byl úspěšně nainstalován a spuštěn.", 0x40)
}

func show(title, body string, flags uintptr) {
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(body)
	messageBoxW.Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), flags|0x1000)
}

func download(url, dest string) error {
	client := &http.Client{Timeout: 30 * time.Minute}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "VatyCord-Installer/0.2.0")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned %s", resp.Status)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	root, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	for _, zf := range r.File {
		clean := filepath.Clean(filepath.FromSlash(zf.Name))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe ZIP path: %s", zf.Name)
		}
		target := filepath.Join(root, clean)
		abs, err := filepath.Abs(target)
		if err != nil {
			return err
		}
		if abs != root && !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe ZIP path: %s", zf.Name)
		}
		if zf.FileInfo().IsDir() {
			if err := os.MkdirAll(abs, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
			return err
		}
		in, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(abs, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, zf.Mode())
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		inErr, outErr := in.Close(), out.Close()
		if copyErr != nil {
			return copyErr
		}
		if inErr != nil {
			return inErr
		}
		if outErr != nil {
			return outErr
		}
	}
	return nil
}

func findExe(root string) (string, error) {
	var found string
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.EqualFold(info.Name(), "VatyCord.exe") {
			found = p
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("VatyCord.exe not found")
	}
	return found, nil
}

func createShortcuts(exe string) {
	ps := `$s=(New-Object -ComObject WScript.Shell).CreateShortcut([Environment]::GetFolderPath('Desktop')+'\VatyCord.lnk');$s.TargetPath='` + strings.ReplaceAll(exe, "'", "''") + `';$s.WorkingDirectory='` + strings.ReplaceAll(filepath.Dir(exe), "'", "''") + `';$s.IconLocation='` + strings.ReplaceAll(exe, "'", "''") + `';$s.Save();$d=[Environment]::GetFolderPath('Programs')+'\VatyCord';New-Item -ItemType Directory -Force -Path $d|Out-Null;$m=(New-Object -ComObject WScript.Shell).CreateShortcut($d+'\VatyCord.lnk');$m.TargetPath='` + strings.ReplaceAll(exe, "'", "''") + `';$m.WorkingDirectory='` + strings.ReplaceAll(filepath.Dir(exe), "'", "''") + `';$m.IconLocation='` + strings.ReplaceAll(exe, "'", "''") + `';$m.Save()`
	_ = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-ExecutionPolicy", "Bypass", "-Command", ps).Run()
}

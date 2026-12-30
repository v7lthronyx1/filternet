package studio

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

func candidateAppBrowsers() []string {
	switch runtime.GOOS {
	case "windows":
		localApp := os.Getenv("LOCALAPPDATA")
		pf := os.Getenv("ProgramFiles")
		pf86 := os.Getenv("ProgramFiles(x86)")
		return []string{
			filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(localApp, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(pf, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			"msedge.exe",
			"chrome.exe",
			"brave.exe",
		}
	case "darwin":
		return []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			"/Applications/Vivaldi.app/Contents/MacOS/Vivaldi",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	default:
		return []string{
			"google-chrome",
			"google-chrome-stable",
			"chromium",
			"chromium-browser",
			"microsoft-edge",
			"microsoft-edge-stable",
			"brave-browser",
			"vivaldi",
		}
	}
}

func resolveBrowserBinary() string {
	for _, cand := range candidateAppBrowsers() {
		if strings.TrimSpace(cand) == "" {
			continue
		}
		if filepath.IsAbs(cand) {
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				return cand
			}
			continue
		}
		if p, err := exec.LookPath(cand); err == nil {
			return p
		}
	}
	return ""
}

func LaunchDesktopWindow(targetURL string) error {
	if browser := resolveBrowserBinary(); browser != "" {
		profileDir := filepath.Join(os.TempDir(), "filternet-studio-profile")
		_ = os.MkdirAll(profileDir, 0o700)
		args := []string{
			"--app=" + targetURL,
			"--window-size=1360,880",
			"--user-data-dir=" + profileDir,
			"--no-first-run",
			"--no-default-browser-check",
		}
		cmd := exec.Command(browser, args...)
		if err := cmd.Start(); err == nil {
			go func() { _ = cmd.Wait() }()
			return nil
		}
	}

	var fallback *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		fallback = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	case "darwin":
		fallback = exec.Command("open", targetURL)
	default:
		fallback = exec.Command("xdg-open", targetURL)
	}
	if err := fallback.Start(); err != nil {
		return fmt.Errorf("open desktop window: %w", err)
	}
	go func() { _ = fallback.Wait() }()
	return nil
}

func CreateDesktopShortcut(exePath string) (string, error) {
	if strings.TrimSpace(exePath) == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return "", err
		}
	}
	absExe, err := filepath.Abs(exePath)
	if err == nil {
		exePath = absExe
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("cannot locate user home directory")
	}

	switch runtime.GOOS {
	case "windows":
		dest := filepath.Join(home, "Desktop", "FilterNet Studio.bat")
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		content := "@echo off\r\nstart \"\" \"" + exePath + "\"\r\n"
		if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
			return "", err
		}
		return dest, nil
	case "darwin":
		dest := filepath.Join(home, "Desktop", "FilterNet Studio.command")
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		content := "#!/usr/bin/env bash\n\"" + exePath + "\" &\n"
		if err := os.WriteFile(dest, []byte(content), 0o755); err != nil {
			return "", err
		}
		return dest, nil
	default:
		iconPath := filepath.Join(home, ".local", "share", "icons", "hicolor", "scalable", "apps", "filternet-desktop.svg")
		_ = os.MkdirAll(filepath.Dir(iconPath), 0o755)
		_ = os.WriteFile(iconPath, []byte(filternet.BrandLogoRawSVG()), 0o644)
		dest := filepath.Join(home, ".local", "share", "applications", "filternet-desktop.desktop")
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		content := strings.Join([]string{
			"[Desktop Entry]",
			"Type=Application",
			"Name=FilterNet Studio",
			"Comment=FilterNet Desktop Diagnostics and Server Auto-Tuner",
			"Exec=\"" + exePath + "\"",
			"Icon=" + iconPath,
			"StartupWMClass=FilterNet Studio",
			"Terminal=false",
			"Categories=Network;Utility;",
			"",
		}, "\n")
		if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
			return "", err
		}
		return dest, nil
	}
}

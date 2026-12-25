package backend

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	BitwigDownloadURL   = "https://www.bitwig.com/dl/Bitwig%20Studio/6.1.10/installer_linux/"
	WaveformDownloadURL = "https://github.com/Neko-Void-Linux/Neko-Wizard/releases/download/debs/waveform14_14.1.23_amd64.deb"
	BitwigFlatpakID     = "com.bitwig.BitwigStudio"
	ArdourFlatpakID     = "org.ardour.Ardour"
	FlathubRepoURL      = "https://dl.flathub.org/repo/flathub.flatpakrepo"
)

// DAWOptions returns the ordered list of DAW choices shown in Settings.
func DAWOptions() []string {
	return []string{
		"REAPER",
		"Bitwig Studio",
		"Ardour",
		"Audacity",
		"LMMS",
		"Tracktion Waveform",
		"Qtractor",
		"Custom",
	}
}

// ResolvedDAW describes the executable and library paths needed to launch a DAW.
type ResolvedDAW struct {
	Name        string
	Binary      string
	Args        []string
	LibraryDirs []string
	Source      string // "portable", "system", "flatpak", "custom"
}

// ResolveDAW locates the binary for the currently selected DAW in Config.
func (e *Environment) ResolveDAW() (*ResolvedDAW, error) {
	selected := e.Config.SelectedDAW
	if selected == "" {
		selected = "REAPER"
	}

	switch selected {
	case "REAPER":
		reaperExec := filepath.Join(e.ReaperDir, "reaper")
		if _, err := os.Stat(reaperExec); err == nil {
			return &ResolvedDAW{
				Name:   "REAPER",
				Binary: reaperExec,
				Source: "portable",
			}, nil
		}
		return nil, fmt.Errorf("REAPER is not installed. Please install it from the Install DAWs tab")

	case "Bitwig Studio":
		portable := filepath.Join(e.BitwigDir, "opt", "bitwig-studio", "bitwig-studio")
		if isRegularFile(portable) {
			return &ResolvedDAW{
				Name:   "Bitwig Studio",
				Binary: portable,
				LibraryDirs: existingDirs(
					filepath.Join(e.BitwigDir, "opt", "bitwig-studio", "lib"),
					filepath.Join(e.BitwigDir, "usr", "lib"),
					filepath.Join(e.BitwigDir, "usr", "lib", "x86_64-linux-gnu"),
				),
				Source: "portable",
			}, nil
		}
		if r, ok := e.resolvePortableFlatpak("Bitwig Studio", BitwigFlatpakID); ok {
			return r, nil
		}
		if r, ok := resolveSystemOrFlatpak("Bitwig Studio", []string{"bitwig-studio"}, BitwigFlatpakID); ok {
			return r, nil
		}
		return nil, fmt.Errorf("Bitwig Studio not found. Install it from the Install DAWs tab or on your system")

	case "Tracktion Waveform":
		if bin := e.findPortableWaveform(); bin != "" {
			return &ResolvedDAW{
				Name:   "Tracktion Waveform",
				Binary: bin,
				LibraryDirs: existingDirs(
					filepath.Join(e.WaveformDir, "usr", "lib"),
					filepath.Join(e.WaveformDir, "usr", "lib", "x86_64-linux-gnu"),
				),
				Source: "portable",
			}, nil
		}
		if r, ok := resolveSystemOrFlatpak("Tracktion Waveform", []string{"Waveform14", "Waveform13", "Waveform12", "Waveform11", "Waveform", "waveform"}, ""); ok {
			return r, nil
		}
		return nil, fmt.Errorf("Tracktion Waveform not found. Install it from the Install DAWs tab or on your system")

	case "Ardour":
		if bin, libs := e.findPortableArdour(); bin != "" {
			return &ResolvedDAW{
				Name:        "Ardour",
				Binary:      bin,
				LibraryDirs: libs,
				Source:      "portable",
			}, nil
		}
		if r, ok := e.resolvePortableFlatpak("Ardour", ArdourFlatpakID); ok {
			return r, nil
		}
		if r, ok := resolveSystemOrFlatpak("Ardour", []string{"ardour8", "ardour7", "ardour6", "ardour"}, ArdourFlatpakID); ok {
			return r, nil
		}
		return nil, fmt.Errorf("Ardour not found. Install it via Flatpak Portable or from a local archive in Install DAWs")

	case "Audacity":
		if r, ok := resolveSystemOrFlatpak("Audacity", []string{"audacity"}, "org.audacityteam.Audacity"); ok {
			return r, nil
		}
		return nil, fmt.Errorf("Audacity not found in PATH or Flatpak")

	case "LMMS":
		if r, ok := resolveSystemOrFlatpak("LMMS", []string{"lmms"}, "io.lmms.LMMS"); ok {
			return r, nil
		}
		return nil, fmt.Errorf("LMMS not found in PATH or Flatpak")

	case "Qtractor":
		if r, ok := resolveSystemOrFlatpak("Qtractor", []string{"qtractor"}, "org.rncbc.qtractor"); ok {
			return r, nil
		}
		return nil, fmt.Errorf("Qtractor not found in PATH or Flatpak")

	case "Custom":
		custom := strings.TrimSpace(e.Config.CustomDAWPath)
		if custom == "" {
			return nil, fmt.Errorf("no custom DAW binary path configured in Settings")
		}
		if isRegularFile(custom) {
			return &ResolvedDAW{
				Name:   filepath.Base(custom),
				Binary: custom,
				Source: "custom",
			}, nil
		}
		if lp, err := exec.LookPath(custom); err == nil {
			return &ResolvedDAW{
				Name:   filepath.Base(custom),
				Binary: lp,
				Source: "custom",
			}, nil
		}
		return nil, fmt.Errorf("custom DAW binary not found: %s", custom)

	default:
		return nil, fmt.Errorf("unknown DAW selection: %s", selected)
	}
}

// LaunchDAW syncs yabridge, configures the portable environment, and starts the selected DAW.
func (e *Environment) LaunchDAW() error {
	resolved, err := e.ResolveDAW()
	if err != nil {
		e.Logf("LaunchDAW resolve failed: %v", err)
		return err
	}

	e.Logf("Syncing yabridge before launching %s (%s)...", resolved.Name, resolved.Source)
	if err := e.SetupYabridge(); err != nil {
		e.Logf("Warning: yabridge setup failed: %v", err)
	}

	newEnv := buildLaunchEnv(e, resolved)

	usePWJack := false
	if e.Config.AudioBackend == "Pipewire" {
		usePWJack = true
	} else if e.Config.AudioBackend == "Automatic" {
		if _, err := exec.LookPath("pw-jack"); err == nil {
			usePWJack = true
		}
	}

	var command []string
	if usePWJack && resolved.Source != "flatpak" && resolved.Source != "flatpak-portable" {
		command = append([]string{"pw-jack", resolved.Binary}, resolved.Args...)
	} else {
		command = append([]string{resolved.Binary}, resolved.Args...)
	}

	e.Logf("Executing: %s", strings.Join(command, " "))
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Env = newEnv
	if err := cmd.Start(); err != nil {
		e.Logf("Failed to start %s: %v", resolved.Name, err)
		return err
	}
	e.Logf("%s started (PID %d)", resolved.Name, cmd.Process.Pid)
	return nil
}

func buildLaunchEnv(e *Environment, resolved *ResolvedDAW) []string {
	var newEnv []string
	isWayland := os.Getenv("XDG_SESSION_TYPE") == "wayland"

	for _, v := range os.Environ() {
		if isWayland && strings.HasPrefix(v, "WAYLAND_DISPLAY=") {
			continue
		}
		if strings.HasPrefix(v, "PATH=") || strings.HasPrefix(v, "WINEPREFIX=") || strings.HasPrefix(v, "LD_LIBRARY_PATH=") {
			continue
		}
		newEnv = append(newEnv, v)
	}

	pathVal := fmt.Sprintf("%s:%s:%s", e.WineBin, e.ReaperDir, os.Getenv("PATH"))
	newEnv = append(newEnv, "PATH="+pathVal)
	newEnv = append(newEnv, "WINEPREFIX="+e.WinePrefix)
	if resolved.Source == "flatpak-portable" {
		newEnv = append(newEnv, "FLATPAK_USER_DIR="+e.FlatpakDir)
	}

	if len(resolved.LibraryDirs) > 0 {
		ldParts := append([]string{}, resolved.LibraryDirs...)
		if existingLD := os.Getenv("LD_LIBRARY_PATH"); existingLD != "" {
			ldParts = append(ldParts, existingLD)
		}
		newEnv = append(newEnv, "LD_LIBRARY_PATH="+strings.Join(ldParts, ":"))
	}

	if isWayland {
		newEnv = append(newEnv, "DISPLAY=:0", "GDK_BACKEND=x11", "QT_QPA_PLATFORM=xcb")
	}
	return newEnv
}

func resolveSystemOrFlatpak(name string, binaries []string, flatpakID string) (*ResolvedDAW, bool) {
	for _, bin := range binaries {
		if lp, err := exec.LookPath(bin); err == nil {
			return &ResolvedDAW{
				Name:   name,
				Binary: lp,
				Source: "system",
			}, true
		}
	}
	if flatpakID != "" {
		if flatpakBin, err := exec.LookPath("flatpak"); err == nil {
			if err := exec.Command(flatpakBin, "info", flatpakID).Run(); err == nil {
				return &ResolvedDAW{
					Name:   name,
					Binary: flatpakBin,
					Args:   []string{"run", flatpakID},
					Source: "flatpak",
				}, true
			}
		}
	}
	return nil, false
}

// --- Installation status & uninstallers ---

func (e *Environment) IsWineInstalled() bool {
	return isRegularFile(filepath.Join(e.WineBin, "wine"))
}

func (e *Environment) UninstallWine(removePrefix bool) error {
	wineRoot := filepath.Dir(e.WineBin)
	if err := os.RemoveAll(wineRoot); err != nil {
		return err
	}
	if removePrefix {
		if err := os.RemoveAll(e.WinePrefix); err != nil {
			return err
		}
		return os.MkdirAll(e.WinePrefix, 0755)
	}
	return nil
}

func (e *Environment) IsYabridgeInstalled() bool {
	return isRegularFile(filepath.Join(e.YabridgeDir, "yabridgectl"))
}

func (e *Environment) UninstallYabridge() error {
	if err := os.RemoveAll(e.YabridgeDir); err != nil {
		return err
	}
	if info, err := os.Lstat(e.YabridgeLink); err == nil && info.Mode()&os.ModeSymlink != 0 {
		_ = os.Remove(e.YabridgeLink)
	}
	return nil
}

func (e *Environment) IsReaperInstalled() bool {
	return isRegularFile(filepath.Join(e.ReaperDir, "reaper"))
}

func (e *Environment) UninstallReaper() error {
	return os.RemoveAll(filepath.Dir(e.ReaperDir))
}

// --- Isolated portable Flatpak helpers (FLATPAK_USER_DIR inside JDAWDir) ---

func (e *Environment) flatpakEnv() []string {
	var env []string
	for _, v := range os.Environ() {
		if strings.HasPrefix(v, "FLATPAK_USER_DIR=") {
			continue
		}
		env = append(env, v)
	}
	return append(env, "FLATPAK_USER_DIR="+e.FlatpakDir)
}

func (e *Environment) resolvePortableFlatpak(name, appID string) (*ResolvedDAW, bool) {
	flatpakBin, err := exec.LookPath("flatpak")
	if err != nil {
		return nil, false
	}
	cmd := exec.Command(flatpakBin, "info", "--user", appID)
	cmd.Env = e.flatpakEnv()
	if err := cmd.Run(); err != nil {
		return nil, false
	}
	return &ResolvedDAW{
		Name:   name,
		Binary: flatpakBin,
		Args:   []string{"run", "--user", appID},
		Source: "flatpak-portable",
	}, true
}

func (e *Environment) IsPortableFlatpakInstalled(appID string) bool {
	flatpakBin, err := exec.LookPath("flatpak")
	if err != nil {
		return false
	}
	cmd := exec.Command(flatpakBin, "info", "--user", appID)
	cmd.Env = e.flatpakEnv()
	return cmd.Run() == nil
}

func (e *Environment) InstallPortableFlatpak(appID string) error {
	flatpakBin, err := exec.LookPath("flatpak")
	if err != nil {
		err = fmt.Errorf("flatpak is not installed on this system")
		e.Logf("Flatpak install error (%s): %v", appID, err)
		return err
	}
	if err := os.MkdirAll(e.FlatpakDir, 0755); err != nil {
		return err
	}
	env := e.flatpakEnv()

	e.Logf("Using isolated FLATPAK_USER_DIR=%s", e.FlatpakDir)
	e.Logf("Ensuring Flathub remote exists in portable Flatpak store...")
	remoteCmd := exec.Command(flatpakBin, "remote-add", "--user", "--if-not-exists", "flathub", FlathubRepoURL)
	remoteCmd.Env = env
	if out, err := remoteCmd.CombinedOutput(); err != nil {
		e.Logf("flatpak remote-add failed: %v\n%s", err, string(out))
		return fmt.Errorf("flatpak remote-add failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	e.Logf("Installing %s into portable Flatpak store...", appID)
	instCmd := exec.Command(flatpakBin, "install", "--user", "-y", "--noninteractive", "flathub", appID)
	instCmd.Env = env
	out, err := instCmd.CombinedOutput()
	if len(out) > 0 {
		e.Logf("%s", string(out))
	}
	if err != nil {
		e.Logf("flatpak install %s failed: %v", appID, err)
		return fmt.Errorf("flatpak install %s failed: %w", appID, err)
	}
	e.Logf("Successfully installed %s (portable Flatpak)", appID)
	return nil
}

func (e *Environment) UninstallPortableFlatpak(appID string) error {
	flatpakBin, err := exec.LookPath("flatpak")
	if err != nil {
		return fmt.Errorf("flatpak is not installed on this system")
	}
	e.Logf("Uninstalling %s from portable Flatpak store...", appID)
	cmd := exec.Command(flatpakBin, "uninstall", "--user", "-y", "--noninteractive", appID)
	cmd.Env = e.flatpakEnv()
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		e.Logf("%s", string(out))
	}
	if err != nil {
		e.Logf("flatpak uninstall %s failed: %v", appID, err)
		return fmt.Errorf("flatpak uninstall %s failed: %w", appID, err)
	}
	return nil
}

func (e *Environment) IsBitwigInstalled() bool {
	return isRegularFile(filepath.Join(e.BitwigDir, "opt", "bitwig-studio", "bitwig-studio")) ||
		e.IsPortableFlatpakInstalled(BitwigFlatpakID)
}

func (e *Environment) UninstallBitwig() error {
	if e.IsPortableFlatpakInstalled(BitwigFlatpakID) {
		if err := e.UninstallPortableFlatpak(BitwigFlatpakID); err != nil {
			return err
		}
	}
	return os.RemoveAll(e.BitwigDir)
}

func (e *Environment) IsWaveformInstalled() bool {
	return e.findPortableWaveform() != ""
}

func (e *Environment) UninstallWaveform() error {
	return os.RemoveAll(e.WaveformDir)
}

func (e *Environment) IsArdourPortableInstalled() bool {
	bin, _ := e.findPortableArdour()
	return bin != "" || e.IsPortableFlatpakInstalled(ArdourFlatpakID)
}

func (e *Environment) UninstallArdour() error {
	if e.IsPortableFlatpakInstalled(ArdourFlatpakID) {
		if err := e.UninstallPortableFlatpak(ArdourFlatpakID); err != nil {
			return err
		}
	}
	return os.RemoveAll(e.ArdourDir)
}

// --- Portable DAW installers (.deb / .tar extraction without apt/dpkg) ---

func (e *Environment) InstallBitwigFromURL(url string) error {
	if url == "" {
		url = BitwigDownloadURL
	}
	return e.downloadAndExtractDeb(url, "bitwig.deb", e.BitwigDir)
}

func (e *Environment) InstallBitwigFromDeb(debPath string) error {
	return extractDeb(debPath, e.BitwigDir)
}

func (e *Environment) DownloadWaveform() error {
	return e.downloadAndExtractDeb(WaveformDownloadURL, "waveform.deb", e.WaveformDir)
}

func (e *Environment) InstallArdourFromArchive(archivePath string) error {
	if strings.HasSuffix(strings.ToLower(archivePath), ".deb") {
		return extractDeb(archivePath, e.ArdourDir)
	}
	if err := os.RemoveAll(e.ArdourDir); err != nil {
		return err
	}
	if err := os.MkdirAll(e.ArdourDir, 0755); err != nil {
		return err
	}
	cmd := exec.Command("tar", "-xf", archivePath, "-C", e.ArdourDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("tar extraction failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (e *Environment) downloadAndExtractDeb(url, tmpName, destDir string) error {
	if err := os.MkdirAll(e.JDAWDir, 0755); err != nil {
		return err
	}
	debPath := filepath.Join(e.JDAWDir, tmpName)
	defer os.Remove(debPath)

	e.Logf("Downloading %s...", url)
	if err := downloadFile(url, debPath); err != nil {
		e.Logf("Download failed (%s): %v", url, err)
		return err
	}
	e.Logf("Extracting %s into %s...", tmpName, destDir)
	if err := extractDeb(debPath, destDir); err != nil {
		e.Logf("Extraction failed (%s): %v", tmpName, err)
		return err
	}
	e.Logf("Installed %s into %s", tmpName, destDir)
	return nil
}

// extractDeb unpacks a .deb package portably using ar + tar without apt or dpkg.
func extractDeb(debPath, destDir string) error {
	absDeb, err := filepath.Abs(debPath)
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "jdaw-deb-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	arCmd := exec.Command("ar", "x", absDeb)
	arCmd.Dir = tmpDir
	if out, err := arCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to unpack .deb (ensure the file is a valid .deb package): %w (%s)", err, strings.TrimSpace(string(out)))
	}

	var dataTar string
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "data.tar") {
			dataTar = filepath.Join(tmpDir, entry.Name())
			break
		}
	}
	if dataTar == "" {
		return fmt.Errorf("no data.tar archive found inside .deb")
	}

	if err := os.RemoveAll(destDir); err != nil {
		return err
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	tarCmd := exec.Command("tar", "-xf", dataTar, "-C", destDir)
	if out, err := tarCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to extract %s: %w (%s)", filepath.Base(dataTar), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (e *Environment) findPortableWaveform() string {
	preferred := filepath.Join(e.WaveformDir, "usr", "bin", "Waveform14")
	if isRegularFile(preferred) {
		return preferred
	}
	binDir := filepath.Join(e.WaveformDir, "usr", "bin")
	entries, err := os.ReadDir(binDir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(strings.ToLower(entry.Name()), "waveform") {
			return filepath.Join(binDir, entry.Name())
		}
	}
	return ""
}

func (e *Environment) findPortableArdour() (string, []string) {
	if _, err := os.Stat(e.ArdourDir); err != nil {
		return "", nil
	}
	var binPath string
	_ = filepath.WalkDir(e.ArdourDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || binPath != "" {
			return nil
		}
		name := d.Name()
		parent := filepath.Base(filepath.Dir(path))
		if parent == "bin" && strings.HasPrefix(strings.ToLower(name), "ardour") {
			binPath = path
		}
		return nil
	})
	if binPath == "" {
		return "", nil
	}
	root := filepath.Dir(filepath.Dir(binPath))
	libs := existingDirs(
		filepath.Join(root, "lib"),
		filepath.Join(root, "lib", "x86_64-linux-gnu"),
		filepath.Join(e.ArdourDir, "lib"),
	)
	return binPath, libs
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func existingDirs(dirs ...string) []string {
	var out []string
	for _, d := range dirs {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			out = append(out, d)
		}
	}
	return out
}

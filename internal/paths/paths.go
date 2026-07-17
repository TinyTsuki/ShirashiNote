// Package paths 管理固定启动配置，以及可迁移的数据与日志目录。
package paths

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const bootstrapFileName = "Shirashi.bootstrap.json"

type Bootstrap struct {
	DataDir        string `json:"data_dir,omitempty"`
	LogDir         string `json:"log_dir,omitempty"`
	PendingDataDir string `json:"pending_data_dir,omitempty"`
}

type State struct {
	DataDir        string `json:"data_dir"`
	LogDir         string `json:"log_dir"`
	PendingDataDir string `json:"pending_data_dir,omitempty"`
	RestartPending bool   `json:"restart_pending"`
	MigrationError string `json:"migration_error,omitempty"`
}

var (
	stateMu sync.RWMutex
	state   State
	ready   bool
)

func defaultPaths() (configPath, dataDir string, err error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", err
	}
	vendor := filepath.Join(base, "VanillaXin")
	return filepath.Join(vendor, bootstrapFileName), filepath.Join(vendor, "Shirashi"), nil
}

// Prepare 在打开数据库前应用上一次会话排队的数据目录迁移。
func Prepare() (State, error) {
	configPath, defaultDataDir, err := defaultPaths()
	if err != nil {
		return State{}, err
	}
	next, err := prepareAt(configPath, defaultDataDir)
	if err != nil {
		return State{}, err
	}
	stateMu.Lock()
	state, ready = next, true
	stateMu.Unlock()
	return next, nil
}

func prepareAt(configPath, defaultDataDir string) (State, error) {
	config, err := loadBootstrap(configPath)
	if err != nil {
		return State{}, err
	}
	current := cleanPath(config.DataDir)
	if current == "" {
		current = cleanPath(defaultDataDir)
	}
	if err := os.MkdirAll(current, 0o755); err != nil {
		return State{}, err
	}
	migrationError := ""
	if pending := cleanPath(config.PendingDataDir); pending != "" && !samePath(current, pending) {
		if err := migrateDataDir(current, pending); err != nil {
			migrationError = err.Error()
		} else {
			current = pending
			config.DataDir = current
			config.PendingDataDir = ""
			if err := saveBootstrap(configPath, config); err != nil {
				return State{}, err
			}
		}
	} else if config.PendingDataDir != "" {
		config.DataDir, config.PendingDataDir = current, ""
		if err := saveBootstrap(configPath, config); err != nil {
			return State{}, err
		}
	}
	logDir := cleanPath(config.LogDir)
	if logDir == "" {
		logDir = filepath.Join(current, "logs")
	}
	return State{
		DataDir: current, LogDir: logDir, PendingDataDir: cleanPath(config.PendingDataDir),
		RestartPending: config.PendingDataDir != "", MigrationError: migrationError,
	}, nil
}

func ensureReady() (State, error) {
	stateMu.RLock()
	if ready {
		out := state
		stateMu.RUnlock()
		return out, nil
	}
	stateMu.RUnlock()
	return Prepare()
}

func CurrentState() (State, error) { return ensureReady() }

func DataDir() (string, error) {
	current, err := ensureReady()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(current.DataDir, 0o755); err != nil {
		return "", err
	}
	return current.DataDir, nil
}

func LogDir() (string, error) {
	current, err := ensureReady()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(current.LogDir, 0o755); err != nil {
		return "", err
	}
	return current.LogDir, nil
}

// ScheduleDataDir 只记录目标；当前进程仍继续使用已打开的数据目录。
func ScheduleDataDir(target string) (State, error) {
	target = cleanPath(target)
	if target == "" {
		return State{}, errors.New("data directory is required")
	}
	if err := validateMigrationTarget(target); err != nil {
		return State{}, err
	}
	configPath, _, err := defaultPaths()
	if err != nil {
		return State{}, err
	}
	current, err := ensureReady()
	if err != nil {
		return State{}, err
	}
	if pathWithin(target, current.DataDir) {
		return State{}, errors.New("target data directory cannot be inside the current data directory")
	}
	config, err := loadBootstrap(configPath)
	if err != nil {
		return State{}, err
	}
	config.DataDir = current.DataDir
	if samePath(target, current.DataDir) {
		config.PendingDataDir = ""
	} else {
		config.PendingDataDir = target
	}
	if err := saveBootstrap(configPath, config); err != nil {
		return State{}, err
	}
	current.PendingDataDir = config.PendingDataDir
	current.RestartPending = config.PendingDataDir != ""
	current.MigrationError = ""
	stateMu.Lock()
	state = current
	stateMu.Unlock()
	return current, nil
}

func SetLogDir(target string) (State, error) {
	target = cleanPath(target)
	if target == "" {
		return State{}, errors.New("log directory is required")
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return State{}, err
	}
	configPath, _, err := defaultPaths()
	if err != nil {
		return State{}, err
	}
	current, err := ensureReady()
	if err != nil {
		return State{}, err
	}
	config, err := loadBootstrap(configPath)
	if err != nil {
		return State{}, err
	}
	config.DataDir, config.LogDir = current.DataDir, target
	config.PendingDataDir = current.PendingDataDir
	if err := saveBootstrap(configPath, config); err != nil {
		return State{}, err
	}
	current.LogDir = target
	stateMu.Lock()
	state = current
	stateMu.Unlock()
	return current, nil
}

func loadBootstrap(path string) (Bootstrap, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Bootstrap{}, nil
	}
	if err != nil {
		return Bootstrap{}, err
	}
	var config Bootstrap
	if err := json.Unmarshal(data, &config); err != nil {
		return Bootstrap{}, fmt.Errorf("decode bootstrap config: %w", err)
	}
	return config, nil
}

func saveBootstrap(path string, config Bootstrap) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func validateMigrationTarget(target string) error {
	info, err := os.Stat(target)
	if errors.Is(err, os.ErrNotExist) {
		parent := filepath.Dir(target)
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return err
		}
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("data path must be a directory")
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return errors.New("target data directory must be empty")
	}
	return nil
}

func migrateDataDir(source, target string) error {
	if samePath(source, target) {
		return nil
	}
	if pathWithin(target, source) {
		return errors.New("target data directory cannot be inside the current data directory")
	}
	if err := validateMigrationTarget(target); err != nil {
		return err
	}
	staging := fmt.Sprintf("%s.shirashi-migrating-%d", target, os.Getpid())
	if !samePath(filepath.Dir(staging), filepath.Dir(target)) {
		return errors.New("invalid migration staging path")
	}
	if _, err := os.Stat(staging); !errors.Is(err, os.ErrNotExist) {
		return errors.New("migration staging directory already exists")
	}
	if err := copyTree(source, staging); err != nil {
		_ = os.RemoveAll(staging)
		return fmt.Errorf("copy data directory: %w", err)
	}
	if info, err := os.Stat(target); err == nil && info.IsDir() {
		if err := os.Remove(target); err != nil {
			_ = os.RemoveAll(staging)
			return err
		}
	}
	if err := os.Rename(staging, target); err != nil {
		_ = os.RemoveAll(staging)
		return fmt.Errorf("activate migrated data directory: %w", err)
	}
	return nil
}

func copyTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return copyFile(path, destination, info.Mode().Perm())
	})
}

func copyFile(source, target string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		_ = output.Close()
		return err
	}
	return output.Close()
}

func cleanPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	abs, err := filepath.Abs(value)
	if err != nil {
		return filepath.Clean(value)
	}
	return filepath.Clean(abs)
}

func samePath(a, b string) bool { return strings.EqualFold(cleanPath(a), cleanPath(b)) }

func pathWithin(candidate, parent string) bool {
	relative, err := filepath.Rel(cleanPath(parent), cleanPath(candidate))
	return err == nil && relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func DBPath() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "shirashi.db"), nil
}

func PluginDir() (string, error)       { return dataSubdir("plugins") }
func LocaleDir() (string, error)       { return dataSubdir("locale") }
func ThemesDir() (string, error)       { return dataSubdir("themes") }
func ThemesSeasonDir() (string, error) { return themeSubdir("season") }
func ThemesPacksDir() (string, error)  { return themeSubdir("packs") }

func UserThemesPath() (string, error) {
	d, err := ThemesDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "user_presets.json"), nil
}

func dataSubdir(name string) (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(d, name)
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

func themeSubdir(name string) (string, error) {
	d, err := ThemesDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(d, name)
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", err
	}
	return p, nil
}

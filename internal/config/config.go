package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/bayking/yggdrasil/pkg/testrunner"
	"gopkg.in/yaml.v3"
)

type Manager struct {
	config   *testrunner.Config
	filepath string
	watcher  *fsnotify.Watcher
	onChange func(*testrunner.Config)
}

func NewManager(configPath string) (*Manager, error) {
	m := &Manager{
		filepath: configPath,
	}

	if err := m.loadConfig(); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	m.applyEnvironmentOverrides()

	return m, nil
}

func (m *Manager) loadConfig() error {
	data, err := os.ReadFile(m.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			m.config = m.defaultConfig()
			return nil
		}
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var config testrunner.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	if config.Server.Port == 0 {
		config.Server.Port = 9090
	}
	if config.Server.MetricsPath == "" {
		config.Server.MetricsPath = "/metrics"
	}
	if config.Global.DefaultTimeout == 0 {
		config.Global.DefaultTimeout = 5 * time.Minute
	}
	if config.Global.MaxConcurrent == 0 {
		config.Global.MaxConcurrent = 10
	}
	if config.Global.CollectionsDir == "" {
		config.Global.CollectionsDir = "./collections"
	}

	m.config = &config
	return nil
}

func (m *Manager) defaultConfig() *testrunner.Config {
	return &testrunner.Config{
		Server: testrunner.ServerConfig{
			Port:        9090,
			Host:        "0.0.0.0",
			LogLevel:    "info",
			MetricsPath: "/metrics",
		},
		Collections: []testrunner.Collection{},
		Global: testrunner.GlobalConfig{
			CollectionsDir: "./collections",
			DefaultTimeout: 5 * time.Minute,
			MaxConcurrent:  10,
			Environment:    make(map[string]string),
		},
	}
}

func (m *Manager) applyEnvironmentOverrides() {
	if port := os.Getenv("YGGDRASIL_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			m.config.Server.Port = p
		}
	}

	if host := os.Getenv("YGGDRASIL_HOST"); host != "" {
		m.config.Server.Host = host
	}

	if logLevel := os.Getenv("YGGDRASIL_LOG_LEVEL"); logLevel != "" {
		m.config.Server.LogLevel = logLevel
	}

	if collectionsDir := os.Getenv("YGGDRASIL_COLLECTIONS_DIR"); collectionsDir != "" {
		m.config.Global.CollectionsDir = collectionsDir
	}

	if metricsPath := os.Getenv("YGGDRASIL_METRICS_PATH"); metricsPath != "" {
		m.config.Server.MetricsPath = metricsPath
	}

	for _, env := range os.Environ() {
		if strings.HasPrefix(env, "YGGDRASIL_GLOBAL_") {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimPrefix(parts[0], "YGGDRASIL_GLOBAL_")
				key = strings.ToLower(key)
				if m.config.Global.Environment == nil {
					m.config.Global.Environment = make(map[string]string)
				}
				m.config.Global.Environment[key] = parts[1]
			}
		}
	}
}

func (m *Manager) GetConfig() *testrunner.Config {
	return m.config
}

func (m *Manager) SaveConfig() error {
	data, err := yaml.Marshal(m.config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	dir := filepath.Dir(m.filepath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.WriteFile(m.filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func (m *Manager) StartWatching(onChange func(*testrunner.Config)) error {
	if m.watcher != nil {
		return fmt.Errorf("already watching config file")
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create file watcher: %w", err)
	}

	m.watcher = watcher
	m.onChange = onChange

	go m.watchLoop()

	configDir := filepath.Dir(m.filepath)
	if err := m.watcher.Add(configDir); err != nil {
		return fmt.Errorf("failed to watch config directory: %w", err)
	}

	return nil
}

func (m *Manager) watchLoop() {
	for {
		select {
		case event, ok := <-m.watcher.Events:
			if !ok {
				return
			}

			if event.Name == m.filepath && (event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create) {
				if err := m.loadConfig(); err == nil {
					m.applyEnvironmentOverrides()
					if m.onChange != nil {
						m.onChange(m.config)
					}
				}
			}

		case err, ok := <-m.watcher.Errors:
			if !ok {
				return
			}
			fmt.Printf("Config watcher error: %v\n", err)
		}
	}
}

func (m *Manager) Stop() error {
	if m.watcher != nil {
		return m.watcher.Close()
	}
	return nil
}
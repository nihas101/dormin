package plugins

import (
	"log"
	"os"
	"path/filepath"

	"nihas101.de/dormin/internal/configs"
	"nihas101.de/dormin/internal/ws"
)

type PluginRepository struct {
	config     configs.PluginsConfig
	repository map[string]Plugin // slug -> plugin
	webSocket  *ws.WebSocketServer
}

func New(config configs.PluginsConfig, webSocket *ws.WebSocketServer) *PluginRepository {
	return &PluginRepository{
		config:     config,
		repository: make(map[string]Plugin),
		webSocket:  webSocket,
	}
}

func (repo *PluginRepository) LoadPlugins() error {
	entries, readDirErr := os.ReadDir(repo.config.Path)
	if readDirErr != nil {
		return readDirErr
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pluginDirPath := filepath.Join(repo.config.Path, entry.Name())
		plugin, pluginErr := ParsePlugin(pluginDirPath, repo.webSocket)
		if pluginErr != nil {
			log.Printf("Failed to parse a plugin (%s): %v", entry.Name(), pluginErr)
		}
		repo.repository[plugin.pluginConfig.Slug] = *plugin
	}

	return nil
}

// TODO: Maybe we should just have a simple list to begin with instead of a map?
func (repo *PluginRepository) Plugins() []Plugin {
	plugins := make([]Plugin, 0, len(repo.repository))
	for k := range repo.repository {
		plugins = append(plugins, repo.repository[k])
	}
	return plugins
}

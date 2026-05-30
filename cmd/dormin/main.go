package main

import (
	"log"

	"nihas101.de/dormin/internal/configs"
	server "nihas101.de/dormin/internal/http"
	plugin_repository "nihas101.de/dormin/internal/plugins"
	"nihas101.de/dormin/internal/ws"
)

func main() {
	config, configsReadErr := configs.Read()
	if configsReadErr != nil {
		log.Fatal(configsReadErr)
		return
	}

	// Instantiate the events WebSocket connection hub
	hub := ws.NewWebSocketServer()

	// Initialize the plugin repository with the hub reference
	repository := plugin_repository.New(config.PluginsConfig, hub)
	loadPluginErr := repository.LoadPlugins()
	if loadPluginErr != nil {
		log.Fatal(loadPluginErr)
		return
	}

	// Spin up the server with configs, plugins repository, and the active hub
	s := server.New(config.ServerConfig, repository, hub)
	s.Start() // Does not return
}

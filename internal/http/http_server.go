package server

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"nihas101.de/dormin/internal/configs"
	"nihas101.de/dormin/internal/plugins"
	"nihas101.de/dormin/internal/ws"
)

type DorminServer struct {
	config            configs.ServerConfig
	plugin_repository plugins.PluginRepository
	webSocket         *ws.WebSocketServer
}

func New(config configs.ServerConfig, repository *plugins.PluginRepository, webSocket *ws.WebSocketServer) *DorminServer {
	return &DorminServer{
		config:            config,
		plugin_repository: *repository,
		webSocket:         webSocket,
	}
}

func (server *DorminServer) Start() {
	// Start the WebSocket in a background goroutine
	go server.webSocket.Run()

	// Register WebSocket upgrade endpoint
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWs(server.webSocket, w, r)
	})

	// Register routes for all loaded plugins
	for _, p := range server.plugin_repository.Plugins() {
		slug := p.Slug()
		log.Printf("Registering plugin '%s' on http://localhost:%d%s", p.Name(), server.config.Port, slug)

		http.HandleFunc(slug, p.HandleRequest)
		if !strings.HasSuffix(slug, "/") {
			http.HandleFunc(slug+"/", p.HandleRequest)
		}
	}

	log.Printf("Listening on http://localhost:%d", server.config.Port)
	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(server.config.Port), nil))
}

package plugins

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	_ "embed"

	"nihas101.de/dormin/internal/dormin_lua"
	messages "nihas101.de/dormin/internal/messages"
	"nihas101.de/dormin/internal/ws"
)

//go:embed bootstrap.html
var bootstrapScript string

type Plugin struct {
	pluginConfig  PluginConfig
	luaRuntime    dormin_lua.LuaRuntime
	pluginDirPath string
}

func (p *Plugin) Name() string {
	return p.pluginConfig.Name
}

func (p *Plugin) Slug() string {
	return p.pluginConfig.Slug
}

func (p *Plugin) Dir() string {
	return p.pluginDirPath
}

func ParsePlugin(pluginDirPath string, webSocket *ws.WebSocketServer) (*Plugin, error) {
	pluginConfigFile, openErr := os.Open(filepath.Join(pluginDirPath, "plugin.json"))
	if openErr != nil {
		return nil, openErr
	}
	defer pluginConfigFile.Close()

	pluginConfig, readAllErr := io.ReadAll(pluginConfigFile)
	if readAllErr != nil {
		return nil, readAllErr
	}

	pc, parseErr := PluginConfigFromJson(string(pluginConfig))
	if parseErr != nil {
		return nil, parseErr
	}

	luaRuntime := dormin_lua.NewLuaRuntime(filepath.Join(pluginDirPath, pc.Script), webSocket)
	return &Plugin{
		pluginConfig:  *pc,
		luaRuntime:    *luaRuntime,
		pluginDirPath: pluginDirPath,
	}, nil
}

func (p *Plugin) HandleRequest(w http.ResponseWriter, r *http.Request) {
	// TODO: Use tagged switch
	if r.Method == http.MethodPost {
		defer r.Body.Close()
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusInternalServerError)
			return
		}
		p.handleEmulatorEvent(w, body)
		return
	} else if r.Method == http.MethodGet {
		path := r.URL.Path
		slug := p.Slug()

		if path == slug {
			http.Redirect(w, r, slug+"/", http.StatusMovedPermanently)
			return
		}

		if path == slug+"/" {
			p.serveMainHTML(w)
			return
		}

		// Strip slug prefix and serve static files
		prefix := slug
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}

		fileServer := http.StripPrefix(prefix, http.FileServer(http.Dir(p.pluginDirPath+"/assets")))
		fileServer.ServeHTTP(w, r)
		return
	}

	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

// TODO: Implement hot reload (+ dev tools)

func (p *Plugin) serveMainHTML(w http.ResponseWriter) {
	htmlPath := filepath.Join(p.pluginDirPath, "main.html")
	content, err := os.ReadFile(htmlPath)
	if err != nil {
		http.Error(w, "failed to read main.html: "+err.Error(), http.StatusInternalServerError)
		return
	}

	htmlStr := string(content)

	// Inject our web socket into the html
	if strings.Contains(htmlStr, "</head>") {
		htmlStr = strings.Replace(htmlStr, "</head>", bootstrapScript+"</head>", 1)
	} else if strings.Contains(htmlStr, "</body>") {
		htmlStr = strings.Replace(htmlStr, "</body>", bootstrapScript+"</body>", 1)
	} else {
		htmlStr = htmlStr + bootstrapScript
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(htmlStr))
}

func (p *Plugin) handleEmulatorEvent(w http.ResponseWriter, body []byte) {
	var emulatorMessage messages.EmulatorMessage
	unmarshalError := json.Unmarshal(body, &emulatorMessage)
	if unmarshalError != nil {
		fmt.Println("Failed to parse body: " + unmarshalError.Error())
		http.Error(w, "failed to parse body", http.StatusBadRequest)
		return
	}

	handleErr := p.luaRuntime.HandleEmulatorEvent(emulatorMessage)
	if handleErr != nil {
		log.Printf("HandleEvent Error: %v", handleErr)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("BadRequest"))
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

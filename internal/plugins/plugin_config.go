package plugins

import "encoding/json"

type Language string

const (
	Lua Language = "lua"
)

type Version int

type PluginType struct {
	Language Language `json:"language,omitempty"` // default: lua, Currently only lua is supported
	Version  Version  `json:"version,omitempty"`  // default: 1
}

type PluginConfig struct {
	PluginType PluginType `json:"pluginType"`
	Name       string     `json:"name"`
	Slug       string     `json:"Slug"` // required, the slug the plugin will be served at
	Script     string     `json:"script"`
}

func PluginConfigFromJson(pluginConfig string) (*PluginConfig, error) {
	var pc PluginConfig
	err := json.Unmarshal([]byte(pluginConfig), &pc)
	if err != nil {
		return nil, err
	}

	if pc.PluginType.Version == 0 {
		pc.PluginType.Version = 1
	}

	return &pc, nil
}

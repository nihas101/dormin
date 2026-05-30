package messages

type PluginMessage struct {
	Action   string `json:"action"`
	Target   string `json:"target,omitempty"`
	Content  string `json:"content,omitempty"`
	Function string `json:"function,omitempty"`
	Args     []any  `json:"args,omitempty"`
}

func NewJsCallMessage(funcName string, args []any) *PluginMessage {
	return &PluginMessage{
		Action:   "callJS",
		Function: funcName,
		Args:     args,
	}
}

func NewHTMLWriteMessage(target string, content string) *PluginMessage {
	return &PluginMessage{
		Action:  "writeHTML",
		Target:  target,
		Content: content,
	}
}

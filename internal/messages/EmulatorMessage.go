package messages

import (
	"encoding/json"
	"fmt"
)

type EmulatorMessage struct {
	Payload map[string]any `json:"payload"`
}

func (e *EmulatorMessage) String() string {
	bytes, err := json.Marshal(e.Payload)
	if err != nil {
		return "{payload: " + fmt.Sprint(e.Payload) + "}"
	}
	return "{payload: " + string(bytes) + "}"
}

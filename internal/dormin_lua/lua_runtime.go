package dormin_lua

import (
	"encoding/json"
	"errors"
	"log"
	"strconv"

	lua "github.com/yuin/gopher-lua"
	messages "nihas101.de/dormin/internal/messages"
	"nihas101.de/dormin/internal/ws"
)

type LuaRuntime struct {
	LuaState      *lua.LState
	luaScriptPath string
	initialized   bool
	webSocket     *ws.WebSocketServer
}

func NewLuaRuntime(luaScriptPath string, webSocket *ws.WebSocketServer) *LuaRuntime {
	return &LuaRuntime{
		LuaState:      lua.NewState(),
		luaScriptPath: luaScriptPath,
		initialized:   false,
		webSocket:     webSocket,
	}
}

func (l *LuaRuntime) initRuntime() error {
	if l.initialized {
		return nil
	}

	// Load script file
	doFileErr := l.LuaState.DoFile(l.luaScriptPath)
	if doFileErr != nil {
		log.Printf("Error initializing Lua runtime: %v", doFileErr)
		return doFileErr
	}

	// Register bindings to the browser
	l.LuaState.SetGlobal("writeHTML", l.LuaState.NewFunction(l.luaWriteHTML))
	l.LuaState.SetGlobal("callJSFunction", l.LuaState.NewFunction(l.luaCallJSFunction))

	l.initialized = true
	return nil
}

func (l *LuaRuntime) luaWriteHTML(L *lua.LState) int {
	target := L.CheckString(1)
	content := L.CheckString(2)

	msg := messages.NewHTMLWriteMessage(target, content)
	data, err := json.Marshal(msg)
	if err == nil && l.webSocket != nil {
		l.webSocket.Broadcast(data)
	}
	return 0
}

func (l *LuaRuntime) luaCallJSFunction(L *lua.LState) int {
	funcName := L.CheckString(1)

	var args []any
	n := L.GetTop()
	for i := 2; i <= n; i++ {
		val := L.Get(i)
		switch val.Type() {
		case lua.LTString:
			args = append(args, val.String())
		case lua.LTNumber:
			args = append(args, float64(val.(lua.LNumber)))
		case lua.LTBool:
			args = append(args, bool(val.(lua.LBool)))
		default:
			args = append(args, val.String())
		}
	}

	msg := messages.NewJsCallMessage(funcName, args)
	data, err := json.Marshal(msg)
	if err == nil && l.webSocket != nil {
		l.webSocket.Broadcast(data)
	}
	return 0
}

func (l *LuaRuntime) toLValue(val any) lua.LValue {
	switch v := val.(type) {
	case string:
		return lua.LString(v)
	case float64:
		return lua.LNumber(v)
	case int:
		return lua.LNumber(v)
	case bool:
		return lua.LBool(v)
	case map[string]any:
		table := l.LuaState.NewTable()
		for k, val := range v {
			// If the key can be parsed as number
			// we do so, to re-construct arrays
			n, err := strconv.Atoi(k)
			if err != nil {
				table.RawSetString(k, l.toLValue(val))
			} else {
				table.RawSetInt(n, l.toLValue(val))
			}
		}
		return table
	case []any:
		table := l.LuaState.NewTable()
		for i, val := range v {
			table.RawSetInt(i+1, l.toLValue(val))
		}
		return table
	default:
		return lua.LNil
	}
}

func (l *LuaRuntime) HandleEmulatorEvent(emulatorMessage messages.EmulatorMessage) error {
	initErr := l.initRuntime()
	if initErr != nil {
		return initErr
	}
	if l.LuaState.IsClosed() {
		return errors.New("Lua runtime is already closed")
	}

	handleEventFn := l.LuaState.GetGlobal("handle_event")
	if handleEventFn.Type() != lua.LTFunction {
		return errors.New("handle_event is not a function in " + l.luaScriptPath)
	}

	// Convert general payload map to LTable
	luaTable := l.LuaState.NewTable()
	for k, v := range emulatorMessage.Payload {
		luaTable.RawSetString(k, l.toLValue(v))
	}

	p := lua.P{
		Fn:      handleEventFn,
		NRet:    0,
		Protect: true,
	}
	callErr := l.LuaState.CallByParam(p, luaTable)
	if callErr != nil {
		return callErr
	}

	return nil
}

func (l *LuaRuntime) RenderPage() (*string, error) {
	initErr := l.initRuntime()
	if initErr != nil {
		return nil, initErr
	}
	if l.LuaState.IsClosed() {
		return nil, errors.New("Lua runtime is already closed")
	}

	renderPageFn := l.LuaState.GetGlobal("render_page")
	if renderPageFn.Type() != lua.LTFunction {
		return nil, errors.New("render_page is not a function in " + l.luaScriptPath)
	}

	p := lua.P{
		Fn:      renderPageFn,
		NRet:    1,
		Protect: true, // return an error instead of panicing
	}
	callErr := l.LuaState.CallByParam(p)
	if callErr != nil {
		return nil, callErr
	}
	retValue := l.LuaState.Get(-1)
	l.LuaState.Pop(1)

	body := retValue.String() // TODO: Cache this, so we don't have to fall back to lua every time?
	return &body, nil
}

// TODO: When do we call this? During hot reload?
func (l *LuaRuntime) Destroy() {
	if !l.initialized || l.LuaState.IsClosed() {
		return
	}

	l.LuaState.Close()
}

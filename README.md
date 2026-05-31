# Dormin

Dormin is a bridge that lets emulators push data to a web page running in a browser.
This allows for flexible, fancy per‑game overlays (e.g. live statistics, translation comparisons) without being tied to the performance and capabilities of an emulator's scripting and plugin functionality.

## How to start the project

1. **Download the binary** for your platform from [releases](https://github.com/nihas101/dormin/releases) (or build the binary yourself)
2. **Setup Plugins**: Plugins live under the path configured in `plugins.path` within `plugin.json`.  A plugin consists of:
   - A lua script called `plugin.lua` with a function `handle_event(msg)`
   - A `main.html`, which contains the basic layout of the plugin page
   - optional static assets (CSS, images, etc.) placed in a directory named `assets` inside the plugin directory
   - Some way to send event messages from the emulator to Dormin
   - See also: `docs/example_plugin`
3. **Run Dormin** via `./dormin`. The plugins will be served under `http://localhost:{server.port}/{slug}` where
   - `{server.port}` is the port defined in `config.json`
   - `{slug}` is the slug configured in `plugin.json` of that plugin
4. **Start the emulator** such taht it emits event messages to dormin. The specifics of how to do this will depend on the emulator the plugin supports

Example directory structure

```
/
├─ dormin
├─ config.json
└─ plugins/
   ├─ plugin1
   │  ├─ plugin.json
   │  ├─ plugin.lua
   │  ├─ client.lua
   │  ├─ main.html
   │  ├─ assets
   │  │  └─ ...
   │  └─ ...
   ├─ plugin2
   │  └─ ...
   └─ ...
```

## Plugin Development

### Plugin Structure

```
/
├─ plugin.json
├─ plugin.lua
├─ main.html
├─ assets
│  └─ ...
```

#### plugin.json

```JSON
{
  "pluginType": { // Defines the type of the plugin
    "language": "lua", // Specifies the language the plugin uses. Currently only lua is supported
    "version": 1 // The version type of the plugin. Currently only version 1 exists
  },
  "name": "Example Plugin", // The name of your plugin
  // The slug under which your plugin will be served by dormin
  // - GET localhost:<port>/<slug> will cause dormin to serve the web page
  // - POST localhost:<port>/<slug> will cause dormin to forward the body of the message to the plugin for processing
  "slug": "/example",
  // Specifies the script which dormin will load into the runtime and forward event messages from <slug> to
  "script": "plugin.lua"
}
```

#### plugin.lua

This contains the code for your plugin and a `handle_event(msg)` function. `msg` is table that matches the JSON the client in the emulator send.

```lua
function handle_event(msg)
    -- Implement your handling here
end
```

#### main.html

This contains the basic structure of the webpage served under `<slug>` and a tag for the lua plugin to write it's HTML to, when new emulator messages are parsed. 

```html
<!DOCTYPE html>
<head>
	<meta http-equiv="content-type" content="text/html; charset=UTF-8" />
</head>
<body>

<div id="messagearea">Write your content via plugin.lua here...</div>

</body>
</html>
```

#### assets/

This directory contains any additional assets dormin should serve for the HTML. This can be javascript, css, images, and other files.

See also [docs/example_plugin](https://github.com/nihas101/dormin/tree/main/docs/example_plugin) for a template.

### General message flow
1. The emulator (via e.g. a Lua script) sends messages to the plugin via **POST** requests to `http://localhost:{server.port}/{slug}`
2. Dormin forwards the message to the plugin that listens on that slug
3. The plugin calls
  - `writeHTML(target, content)` to send a message to the browser page to update the DOM
  - `callJSFunction(funcName, arg1, arg2, ...)` to send a message to the browser page to update the DOM
4. The browser page (served by the plugin) receives the message and updates the DOM or runs the specified JS function

```mermaid
sequenceDiagram
    autonumber
    participant E as Emulator
    participant D as Dormin
    participant L as LuaRuntime
    participant B as Browser

    E->>D: POST http://localhost:{port}/{slug}
    D->>L: handle_event(tbl)
    L->>D: writeHTML(target, content)
    L->>D: callJSFunction(name, arg1, arg2, ...)
    D->>B: WebSocket broadcast (message)
    B->>B: update DOM / run JS

```

### Emulator Messages

Dormin has no particular requirements to the messages sent by the emulator, other than it must be in JSON. Dormin will parse the JSON, map it to a Lua table and pass it along to the Plugin registered under the slug the message was sent to via the `handle_event(msg)` function.

### Plugin Messages

The Lua Runtime in Dormin has several helper functions registered in the global namespace for plugins to send messages to the frontend
- `writeHTML(target, content)`: Updates the DOM to replace the existing content under `target` with `content` 
- `callJSFunction(funcName, arg1, arg2, ...)`: Calls `funcName(arg1, arg2, ...)` in JavaScript within the browser


See the [Proof of Concept Plugins Repository](https://github.com/nihas101/dormin-poc-plugins) for some examples.

## Development

### Prerequisite

- [Go 1.23](https://go.dev/)

### How to run tests

Use the standard Go command:
```bash
go test ./...
```

### How to start the project

```bash
go run ./cmd/dormin
```
The server starts on `http://localhost:{server.port}` (configurable via `config.json`).

### Building the Executable

Use the standard Go command:
```bash
go build ./cmd/dormin/
```

## Credits
This project is heavily inspired and builds on the original idea and work of Mato's [Wanderbar](https://legendsoflocalization.com/research/wanderbar/).
Please consider visiting [Legends of Localization](https://legendsoflocalization.com/)

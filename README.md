# Local File Transfer

A small Go web app for uploading one or more files from a browser to a configured folder on the host machine. It is intended for trusted local/LAN use.

## AI Usage
Implemented minimal features such as the HTML (I didnt want to create another HTML file by scratch) and this README.

Personal use was to discuss and understand go features for what i want to achieve and used suggestions I wanted.

In case its needed it was OpenCode with Big Pickle model.

## Features

- Simple web UI served by the Go backend
- Select a destination folder from configured options
- Upload one or more files in a single request
- Works from other devices on the same LAN (when the server is reachable)

## Project layout

- `server/cmd/main.go` - app entry point
- `server/internal/api/` - HTTP routes and upload/folder handlers
- `server/internal/config/` - config loading and config path resolution
- `server/internal/static/` - embedded `index.html` UI
- `server/config.json` - example/local config file

## Requirements

- Go (the module currently targets the version declared in `go.mod`)
- Windows PowerShell examples below use the paths in this repo; adjust paths as needed

## Configuration

The app reads a JSON config file with this shape:

```json
{
    "port": 9123,
    "destinations": [
        {
            "id": "movies-videos",
            "name": "Movies & Videos",
            "path": "D:\\_Videos and Movies"
        },
        {
            "id": "tv",
            "name": "TV Shows",
            "path": "D:\\_TV Shows"
        }
    ]
}
```

### Fields

- `port` - TCP port the server listens on (example: `9123`)
- `destinations` - list of allowed upload targets shown in the UI
  - `id` - unique identifier (kept in config for future use)
  - `name` - label shown in the UI and sent as the selected folder
  - `path` - absolute folder path on the host machine where files are saved

Make sure each destination path exists and is writable by the user running the app.

## Config file location (resolution order)

When the app starts, it resolves the config path in this order:

1. **`-config` flag** (highest priority)
2. **`LFT_CONFIG` environment variable**
3. **`config.json` next to the executable**
4. **`config.json` in the current working directory** (useful for development)

If no config file is found, the app exits with an error:

```text
Config.json not found; pass -config or set LFT_CONFIG in the ENV
```

### Which method should I use?

- **Development:** keep `server/config.json` and run from the `server` folder (the working-directory fallback will find it).
- **Portable exe:** place `local-file-transfer.exe` and `config.json` in the same folder. This is the easiest way to move the app to another location.
- **Custom location:** use `-config` or `LFT_CONFIG` when the config is stored somewhere else.

## How to run (development)

From PowerShell:

```powershell
cd D:\GIT\local-file-transfer\server
go run ./cmd
```

Then open:

```text
http://localhost:9123
```

(Use the port from your `config.json`.)

## How to build and run an exe

Build from the `server` folder:

```powershell
cd D:\GIT\local-file-transfer\server
go build -o local-file-transfer.exe ./cmd
```

Run it:

```powershell
.\local-file-transfer.exe
```

### Run with an explicit config path

```powershell
.\local-file-transfer.exe -config "D:\configs\local-file-transfer.json"
```

### Run using an environment variable

```powershell
$env:LFT_CONFIG = "D:\configs\local-file-transfer.json"
.\local-file-transfer.exe
```

### Portable folder example

```text
C:\Tools\LocalFileTransfer\
    local-file-transfer.exe
    config.json
```

With this layout, you can run the exe directly and it will load the `config.json` next to it.

## Access from another device on the same LAN

The server listens on all interfaces (`:<port>`), so other devices on the same network can connect if the firewall allows it.

1. Start the app on the host machine.
2. Find the host machine's LAN IP (for example with `ipconfig`).
3. Make sure Windows Firewall allows inbound TCP traffic on the configured port (e.g. `9123`) for your private network.
4. On another device on the same LAN, open:

```text
http://<host-lan-ip>:9123
```

Example:

```text
http://192.168.1.217:9123
```

If it does not load:
- confirm the app is running
- confirm the listen port is correct (`netstat -ano | findstr 9123`)
- confirm the LAN IP is correct
- confirm the firewall rule allows the port on the active network profile
- make sure both devices are on the same network (no guest/AP isolation)

## HTTP endpoints

- `GET /` - serves the web UI
- `GET /api/health` - health check (`OK`)
- `GET /api/folders` - returns configured destination names
- `POST /api/upload` - multipart upload endpoint (`folder` + `user_file`)

## Notes

- The UI (`server/internal/static/index.html`) is embedded into the binary. If you change the HTML, rebuild/restart the app.
- This app has no authentication and is intended for trusted local networks only. Do not expose it to the public internet.
- Uploaded files are saved using the uploaded filename (sanitized to the base name). Existing files with the same name may be overwritten depending on current behavior/configuration.
- Destination paths should be absolute paths.

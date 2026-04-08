# openrtb_testing

Small Go HTTP service that serves an **OpenRTB media simulator**: video and audio players for exercising pre-, mid-, and post-roll `tp_adrequest` flows in a browser.

## Requirements

- [Go](https://go.dev/dl/) 1.23 or newer
- Embedded sample assets under `static/test_media/`:
  - `sample_content.mp4`
  - `sample.mp3`

(These paths are required at build time because they are embedded in the binary.)

## Run

```bash
go run .
```

By default the server listens on port **8090**. Override with:

```bash
export PORT=3000
go run .
```

## Endpoints

| Path | Description |
|------|-------------|
| `GET /v1/ortb_media_player` | Simulator UI (HTML) |
| `GET /v1/ortb_media_player/sample.mp4` | Sample video served from the binary |
| `GET /v1/ortb_media_player/sample.mp3` | Sample audio served from the binary |

Open the player in a browser:

`http://127.0.0.1:8090/v1/ortb_media_player`

Responses include `Access-Control-Allow-Origin: *` for local cross-origin testing.

## Layout

- `main.go` — HTTP server, embeds `static/ortb_media_player.html` and test media
- `static/ortb_media_player.html` — simulator page (video / audio / native tabs, config, ad request hooks)

Module path: `github.com/doceree/openrtb_testing`.

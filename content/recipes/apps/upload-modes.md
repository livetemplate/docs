---
title: "Upload Modes"
description: "One lvt-upload input, four destinations — Volume, Direct, Proxied, and Preview — chosen entirely by server config."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/upload-modes.md"
---

# Upload Modes

Send one file input to four places, picked by server config: the server's disk, cloud storage, a stream through the server, or nowhere. The full source is [`examples/upload-modes/`](https://github.com/livetemplate/docs/tree/main/examples/upload-modes).

## The four modes

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    pick["User picks a file"] e1@--> input["input lvt-upload"]
    input e2@--> volume["Volume: server disk"]
    input e3@--> direct["Direct: cloud storage"]
    input e4@--> proxied["Proxied: your handler"]
    input e5@--> preview["Preview: stays on device"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class pick you
    class volume,direct,proxied,preview seen
```

| Mode | Bytes path | Server sees bytes? | Local disk? |
|------|------------|--------------------|-------------|
| **Volume** *(default)* | browser → server → retained directory | yes | yes |
| **Direct** | browser → storage via presigned URL | no | no |
| **Proxied** | browser → server → storage (streamed) | yes | **no** |
| **Preview** | stays on the device | metadata only | no |

`UploadConfig.Mode` picks the row. Leave it out and you get Volume.

<details class="more">
<summary>When a config sets External without a Mode</summary>

Volume is the zero value of `Mode`. So a config with an `External` presigner and `Mode` left at Volume becomes Direct, which keeps configs written before modes existed working.

</details>

## Declaring each mode

```go include="/examples/upload-modes/main.go" lines="113-137"
```

```html
<input type="file" lvt-upload="volume"  accept="image/*" />
<input type="file" lvt-upload="direct"  accept="image/*" />
<input type="file" lvt-upload="proxied" accept="image/*" />
<input type="file" lvt-upload="preview" accept="image/*" />
```

Four `WithUpload` calls, four identical inputs. `AutoUpload: true` starts each upload when the user picks a file. Every mode reports its result through `ctx.GetCompletedUploads(name)`.

## Volume

Bytes land on the server's disk. With `Dir` set, the file stays there and the app owns the path in `entry.TempPath`. [Avatar Upload](/recipes/apps/avatar-upload) uses this mode.

## Direct

An `External` presigner hands the browser a presigned URL, and the browser PUTs the bytes straight to S3, GCS or similar. The server never sees them. The stored reference comes back in `entry.ExternalRef`. The example's presigner points at its own `/sink` route, so it runs without a cloud account.

## Proxied

```go include="/examples/upload-modes/main.go" lines="46-66"
```

```html include="/examples/upload-modes/upload-modes.tmpl" lines="36-39"
```

The controller implements `UploadStreamer`, and `OnUpload` streams the bytes on to storage with nothing staged on local disk. `part.SetResult` records the reference, which comes back as `entry.ExternalRef`. The `record_id` field reaches `OnUpload` mid-stream because it carries `lvt-upload-with` and comes before the file input.

<details class="more">
<summary>Why a field needs lvt-upload-with</summary>

Since `@livetemplate/client` v0.19.1, a form field travels with an upload only when it carries `lvt-upload-with`. The client used to send every field in the form, CSRF tokens and hidden secrets included. A Proxied upload fires when the user picks a file, so there's no submit for them to notice. The old denylist failed open. The opt-in fails closed: an unmarked field shows up as a missing value in the handler.

Order matters too. Multipart parts stream in body order, so `ctx.GetString` can read a field mid-stream only if its input comes first.

</details>

<details class="more">
<summary>Which modes carry marked fields</summary>

| Mode | Transport | Marked fields arrive? |
|---|---|---|
| **Proxied** | Always multipart | **Yes**, always |
| **Volume** | Chunked over WebSocket; multipart when the socket is down | Only on the multipart fallback |
| **Direct** | Presigned PUT, then a metadata-only completion | **No**, on any path |

The chunked transport sends bytes and entry ids, and Direct completes with metadata only. In both cases the server builds the completion action's context from an empty map. From client v0.20.0, the console warns when it finds marked fields it can't deliver. For Direct, keep the record id in controller state.

</details>

## Preview

```html
<input type="file" lvt-upload="preview" accept="image/*" />
{{.lvt.UploadPreview "preview"}}
```

The file stays in the browser, and only its name, type and size reach the server. The client fills the placeholder from `URL.createObjectURL`. The server's entry has `entry.Preview == true` and no `TempPath` or `ExternalRef`.

<details class="more">
<summary>Uploads without a WebSocket</summary>

Every mode completes over plain HTTP when the socket is down, with no change to the controller. Volume falls back to one multipart POST that the server writes to `Dir` ([#449](https://github.com/livetemplate/livetemplate/issues/449)). Direct presigns over HTTP, the browser PUTs, and the client sends the entry metadata in an HTTP completion request, so `upload_<field>_complete` still runs ([#448](https://github.com/livetemplate/livetemplate/issues/448)). Proxied and Preview make single requests and never needed the socket.

</details>

## Next steps

- [Upload reference](/reference/uploads#upload-modes) — the full mode matrix, config, and helpers.
- [File Upload pattern](/recipes/ui-patterns/forms/file-upload) — a plain multipart form, and a chunked one with live progress.

## Appendix

### Running the example

```bash
cd examples/upload-modes
GOWORK=off ./run.sh
```

Open <http://localhost:8087> and upload into each of the four cards. The [end-to-end test](https://github.com/livetemplate/docs/blob/main/examples/upload-modes/upload-modes_test.go) drives all four modes in a real browser and checks that the Proxied upload leaves no file on local disk.

---
title: "Uploads"
---

# Uploads

```go
tmpl := livetemplate.New("profile",
    livetemplate.WithUpload("avatar", livetemplate.UploadConfig{
        Mode:        livetemplate.UploadModeVolume,
        Dir:         "data/avatars",
        Accept:      []string{"image/*"},
        MaxFileSize: 5 << 20,
        MaxEntries:  1,
        AutoUpload:  true,
    }),
)
```

```html
<input type="file" lvt-upload="avatar" accept="image/*" />
```

The markup is the same in every mode. Only the config changes.

With `AutoUpload: false`, the upload starts when the user submits the form of the input. An input outside the form belongs to it with `form="form-id"`.

If two forms have an input with the same `lvt-upload` value and no `name`, give each form an `id` or a `name`. Then each input keeps its file when the page updates.

## Upload modes

`UploadConfig.Mode` picks where the bytes go.

| Mode | Path of the bytes | Server sees the bytes | Uses local disk | Config |
|------|-------------------|-----------------------|-----------------|--------|
| Volume (default) | browser → server → a directory | yes | yes | `Mode: UploadModeVolume`, `Dir` |
| Direct | browser → cloud storage, through a presigned URL | no | no | `Mode: UploadModeDirect`, `External` |
| Proxied | browser → server → remote storage, streamed | yes | no | `Mode: UploadModeProxied`, plus an `OnUpload` method |
| Preview | stays on the device | name, type and size only | no | `Mode: UploadModePreview` |

Every mode reports its result through `ctx.GetCompletedUploads(name)`.

### Volume: staged to the server's disk

`UploadModeVolume` writes the bytes to the server's filesystem. Read the path from `entry.TempPath`.

| `Dir` | Where the file goes | Who removes it |
|-------|---------------------|----------------|
| set | `<Dir>/<field name>/<entry ID>` | The app. The server removes only a file that did not arrive complete, or whose form it refuses |
| empty | `./.uploads/.tmp/<random name>/<field name>/<entry ID>` | The server. Move the file in the action that gets it |

Without `Dir`, `TempPath` is good for a limited time:

| The file came with | The server removes it |
|--------------------|-----------------------|
| The WebSocket | When this connection closes |
| A form post over HTTP | At the end of the request |

So an action over HTTP must not store `TempPath` for a later action or a goroutine.

With `Dir`, the file stays also if no action runs. To limit who can write one, use the [action guard](#limit-who-can-upload).

### Direct: browser uploads straight to cloud storage

`UploadModeDirect` needs an `External` presigner. The server asks the presigner for a URL, and the browser PUTs the bytes to S3, GCS or similar. Read the presigned URL from `entry.ExternalRef`.

A config that sets `External` and no `Mode` also uses Direct. [S3 / external uploads](#s3--external-uploads) has the presigner.

An action gets only an address that the presigner gave to this session, on this page, for this field and file name. A page is the path of the URL without its query. For any other address, the field shows an error. The browser sends the file itself, so read its real size and type from the storage.

The server keeps a hash of each address in the [session store](/reference/session#session-store-interface), because the upload can end without a WebSocket. An upload over a WebSocket does not wait for the store. Without a WebSocket, these limits apply:

| Limit | Detail |
|-------|--------|
| Time | The upload must end within 24 hours, or within the lifetime of a group in your store if that is shorter |
| Number | A session has room for 1,000 addresses. The oldest go first. One choice can have 1,000 files, or `MaxEntries` if that is less |
| Memory | One address takes about 370 bytes. A browser without a cookie gets a new session, so set `MaxEntries` if each visitor can start an upload |
| Several instances | They need one store that they share, such as `RedisSessionStore` |
| A store of your own | It must take keys that begin with `lvt-direct-uploads:`, and return the `[]byte` that it took. If it does not, the server refuses a Direct upload without a WebSocket at its start |

### Proxied: stream through the server with zero local disk

`UploadModeProxied` hands the bytes to the controller while they are still arriving. Nothing stages to disk, so an app that uses only Proxied needs no writable directory. The controller implements `UploadStreamer`:

```go
func (c *Controller) OnUpload(part *livetemplate.UploadPart, ctx *livetemplate.Context) error {
    ref, err := myBackend.Put(ctx, ctx.GetString("id"), part.Filename, part)
    if err != nil {
        return err
    }
    part.SetResult(ref)
    return nil
}
```

| Inside `OnUpload` | Detail |
|-------------------|--------|
| `ctx.UserID()`, `ctx.GroupID()` | Available |
| `ctx.GetString(name)` | Only the fields marked `lvt-upload-with` |
| State | Not available. `OnUpload` runs before the action |
| `ctx.Publish()` | Does not carry over to the action that follows |
| A file over `MaxFileSize` | The read returns `ErrUploadTooLarge`, not `io.EOF`. Return the error so that the store keeps no partial object |

A Proxied field sends every multipart POST on that handler through the streaming path, including a request that carries only Volume fields. The Volume files still land on disk as usual, so mixing modes on one handler works.

#### Sending form fields with an upload

A Proxied upload starts when the user picks a file. Because no submit happens, nothing else in the form travels with it unless the field carries `lvt-upload-with`:

```html
<form>
  <input type="hidden" name="id" value="{{.Record.ID}}" lvt-upload-with />
  <input type="hidden" name="csrf" value="{{.CSRFToken}}" />
  <input type="file" lvt-upload="scan" />
</form>
```

Mark only what the handler needs. A field you forgot to mark shows up as an empty value in `OnUpload`.

| Rule | Detail |
|------|--------|
| Order matters | Parts stream in body order. `OnUpload` can read a marked field only if its input comes before the file input. A field after the file reaches only the action that follows |
| Marking is by name, per form | A marked field travels with every upload from its form. Marking one radio button or checkbox marks its whole group. An unchecked box still sends nothing |
| The file wins a name collision | If a marked field shares the upload field's name, the file replaces it |
| Several files | Each file is its own request, and the marked fields go with every one |
| A field named `data` | The client uses that name for its JSON payload. Do not give a plain text field that name in a multipart form |

#### Marked fields are multipart-only

Marked fields travel on a multipart upload and on nothing else. The mode decides whether the upload is multipart:

| Mode | How the bytes travel | Marked fields arrive |
|------|----------------------|----------------------|
| Proxied | always multipart | Yes, in `OnUpload` and in the action |
| Volume | chunks over the WebSocket, or multipart when the socket is down | Only on the multipart path |
| Direct | a presigned PUT to storage, then a completion message with entry metadata | No |

A Volume upload delivers marked fields only when the socket is down, so a handler would see them now and then. Do not depend on that. For Volume and Direct, read the context from the state the controller already holds.

The client logs a console warning when a form marks fields and the upload leaves by a path that drops them.

### Preview: file stays on the device

`UploadModePreview` keeps the file in the browser. Only its name, type and size reach the server.

```html
<input type="file" lvt-upload="draft" accept="image/*" />
{{.lvt.UploadPreview "draft"}}
```

The helper renders an empty `<img>`. The server's entry has `entry.Preview == true` and no `TempPath` or `ExternalRef`.

## Server API

### `WithUpload`

```go
func WithUpload(name string, config UploadConfig) Option
```

Pass one `WithUpload` per field.

### `UploadConfig`

```go
type UploadConfig struct {
    Accept      []string
    MaxEntries  int
    MaxFileSize int64
    AutoUpload  bool
    ChunkSize   int
    Mode        UploadMode
    External    Presigner
    Dir         string
}
```

| Field | Meaning | Zero value |
|-------|---------|------------|
| `Accept` | Allowed MIME types (`"image/*"`, `"image/png"`) and extensions (`".pdf"`) | Any file |
| `MaxEntries` | Most files the field holds at once | No limit |
| `MaxFileSize` | Most bytes per file. The only size limit in Proxied | No limit |
| `AutoUpload` | Start the upload when the user picks a file | Wait for the form to submit |
| `ChunkSize` | Bytes per chunk when a Volume upload goes over the WebSocket | 256 KB |
| `Mode` | `UploadModeVolume`, `UploadModeDirect`, `UploadModeProxied` or `UploadModePreview` | Volume |
| `External` | The presigner. Direct needs one | None |
| `Dir` | Where Volume keeps the file | A [temporary folder](#volume-staged-to-the-servers-disk) |

### `WithUploadResolver`

```go
func WithUploadResolver(resolver UploadResolver) Option

type UploadResolver func(name string, declared UploadConfig) UploadConfig
```

The resolver changes the limits of a declared upload while the app runs, for example from a setting an admin edits. A new limit applies from the next upload request or page load.
```go include="/examples/upload-limits/handler.go" region="resolver"
```

- Declare the upload with `WithUpload` as well. Startup decisions, such as temp storage, depend on which uploads exist.
- The resolver can change `Accept`, `MaxEntries`, `MaxFileSize`, `ChunkSize` and `AutoUpload`. livetemplate keeps the declared `Mode`, `External` and `Dir`.
- If the resolver panics, or returns a negative `MaxFileSize`, `MaxEntries` or `ChunkSize`, livetemplate logs it and uses the declared config. A bad resolver never removes a limit.

[Launch the upload limits demo →](/apps/upload-limits/). It needs livetemplate v0.29.0 or later.

### `UploadEntry`

One file. An action gets entries from `ctx.GetCompletedUploads(name)`, and a template gets them from `.lvt.Uploads`.

```go
type UploadEntry struct {
    ID          string
    ClientName  string
    ClientType  string
    ClientSize  int64
    Progress    int
    Valid       bool
    Done        bool
    Error       string
    TempPath    string
    BytesRecv   int64
    ExternalRef string
    Preview     bool
    CreatedAt   time.Time
    CompletedAt time.Time
}
```

| Field | Meaning |
|-------|---------|
| `ID` | An ID the server generates |
| `ClientName`, `ClientType`, `ClientSize` | The filename, MIME type and size the browser reported |
| `Progress` | 0 to 100 |
| `Valid`, `Error` | Whether the file passed the config's checks, and the reason if it did not |
| `Done` | The upload finished |
| `TempPath` | The file on the server's disk. Volume only |
| `BytesRecv` | Bytes received so far |
| `ExternalRef` | Direct: the presigned URL. Proxied: the value passed to `SetResult` |
| `Preview` | True in Preview mode, where no bytes arrive |

### `UploadPart`

What `OnUpload` receives in Proxied mode.

```go
type UploadPart struct {
    io.Reader
    Field      string
    Filename   string
    ClientType string
    ClientSize int64
}

func (p *UploadPart) SetResult(ref string)
```

`Field` is the upload field's name, which tells files apart when one `OnUpload` serves several fields. `ClientSize` is -1 when the browser did not report a size.

### Context methods

| Method | Returns | Meaning |
|--------|---------|---------|
| `ctx.HasUploads(name)` | `bool` | The field has an entry, finished or not |
| `ctx.GetCompletedUploads(name)` | `[]*UploadEntry` | The entries that finished, passed validation and have no error |

Text fields from the same form arrive in the same action through `ctx.GetString()`.

## Template helpers

| Helper | Returns |
|--------|---------|
| `.lvt.Uploads "name"` | The field's entries, for `{{range}}` and `len`. An empty list when there are none |
| `.lvt.HasUploadError "name"` | True when an entry has an error |
| `.lvt.UploadError "name"` | The error message |
| `.lvt.UploadPreview "name"` | The `<img>` placeholder for Preview mode |

```html
{{range .lvt.Uploads "avatar"}}
  <div>
    <span>{{.ClientName}} ({{.ClientSize}} bytes)</span>
    <progress value="{{.Progress}}" max="100"></progress>
    {{if .Error}}<span class="error">{{.Error}}</span>{{end}}
    {{if .Done}}<span>Complete</span>{{end}}
  </div>
{{end}}
```

## S3 / external uploads

The `s3presigner` package in `github.com/livetemplate/lvt/pkg/s3presigner` is a ready presigner for S3 and anything that speaks its API.

```go
presigner, err := s3presigner.NewS3Presigner(s3presigner.S3Config{
    Bucket:    "my-uploads",
    Region:    "us-east-1",
    KeyPrefix: "uploads",
    Expiry:    15 * time.Minute,
})
if err != nil {
    log.Fatal(err)
}

tmpl := livetemplate.New("photos",
    livetemplate.WithUpload("photos", livetemplate.UploadConfig{
        Mode:        livetemplate.UploadModeDirect,
        External:    presigner,
        Accept:      []string{"image/*"},
        MaxFileSize: 10 << 20,
    }),
)
```

| `S3Config` field | Meaning |
|------------------|---------|
| `Bucket`, `Region` | Where the files go |
| `KeyPrefix` | Optional. The object key is `<KeyPrefix>/<entry ID>/<filename>` |
| `Expiry` | How long the URL works. 15 minutes by default |
| `AccessKeyID`, `SecretAccessKey` | Static credentials. Leave both empty to use the environment or an IAM role |
| `Endpoint` | A custom endpoint, for MinIO or LocalStack |

The filename in the key is the last path element of the client's filename, with `\` treated as a separator. A name such as `../../etc/passwd` becomes `passwd`.

The bucket's CORS rules must allow a PUT from the page's origin.

<details class="more">
<summary>Writing a presigner for another provider</summary>

```go
type Presigner interface {
    Presign(entry *UploadEntry) (UploadMeta, error)
}

type UploadMeta struct {
    Uploader string
    URL      string
    Fields   map[string]string
    Headers  map[string]string
}
```

| Field | Meaning |
|-------|---------|
| `Uploader` | The provider's name, such as `"s3"`, `"gcs"` or `"azure"` |
| `URL` | The presigned URL |
| `Fields` | Form fields, for a provider that takes a multipart POST. Nil for a PUT |
| `Headers` | Headers the browser must send with the bytes |

```go
func (p *AzurePresigner) Presign(entry *livetemplate.UploadEntry) (livetemplate.UploadMeta, error) {
    return livetemplate.UploadMeta{
        Uploader: "azure",
        URL:      p.generateSAS(entry.ClientName),
        Headers:  map[string]string{"x-ms-blob-type": "BlockBlob"},
    }, nil
}
```

</details>

## Client events

The client dispatches three events on the app's wrapper element.

| Event | `event.detail` |
|-------|----------------|
| `lvt:upload:progress` | `{ entry }` |
| `lvt:upload:complete` | `{ uploadName, entries }` |
| `lvt:upload:error` | `{ entry, error }` |

```javascript
const wrapper = document.querySelector('[data-lvt-id]');

wrapper.addEventListener('lvt:upload:progress', (e) => {
    const { entry } = e.detail;
    console.log(`${entry.file.name}: ${entry.progress}%`);
});
```

[Client attributes](/reference/client-attributes) lists `lvt-upload` and `lvt-upload-with`.

## Validation

The server checks each file against the field's `UploadConfig` before any action runs.

| Check | Rule |
|-------|------|
| Type | The file passes when its extension or its MIME type matches one `Accept` entry |
| Size | The size the browser reported is at most `MaxFileSize`. Proxied also counts the bytes as they stream |
| Count | The field holds at most `MaxEntries` files. If the user picks too many at once in an input with `lvt-upload`, none of them uploads, and one error names the limit |

A file that fails gets `Valid: false` and a reason in `Error`. It shows in `.lvt.Uploads` so that the page can display the error, and it never appears in `GetCompletedUploads`. If the input has `lvt-upload`, the client also takes the file out of it, so the user can pick the same file again.

### Limit who can upload

```go
handler := tmpl.Handle(&Controller{}, livetemplate.AsState(&State{}),
    livetemplate.WithActionGuard(func(ctx *livetemplate.Context) error {
        switch ctx.Action() {
        case "upload_start", "upload":
            if ctx.UserID() == "" {
                return errors.New("sign in to upload a file")
            }
        }
        return nil
    }),
)
```

The [action guard](/reference/api#options-for-handle) runs before the server takes a file. It sees the action `upload_start` when the client starts an upload, with or without a WebSocket. It sees `upload` for a multipart POST, before the server reads the files.

The page does not show the text of this error. So render the file input only for a user who can upload.

### Content validation

The browser reports the MIME type, and a client can report a false one. For an upload where that matters, read the first bytes of the file in the action:

```go
func (c *Controller) SaveAvatar(state State, ctx *livetemplate.Context) (State, error) {
    for _, entry := range ctx.GetCompletedUploads("avatar") {
        detected, err := detectContentType(entry.TempPath)
        if err != nil {
            return state, fmt.Errorf("reading upload: %w", err)
        }
        if !strings.HasPrefix(detected, "image/") {
            return state, fmt.Errorf("invalid file type: %s", detected)
        }
    }
    return state, nil
}

func detectContentType(path string) (string, error) {
    f, err := os.Open(path)
    if err != nil {
        return "", err
    }
    defer f.Close()
    buf := make([]byte, 512)
    if _, err := f.Read(buf); err != nil && err != io.EOF {
        return "", err
    }
    return http.DetectContentType(buf), nil
}
```

## Troubleshooting

| Symptom | Check |
|---------|-------|
| The upload never starts | The `lvt-upload` value matches the name passed to `WithUpload`. The browser console has no errors |
| Progress jumps from 0 to 100 | The file is smaller than one chunk (256 KB unless `ChunkSize` says otherwise), so no step in between exists |
| Progress never moves | Progress comes from chunks over the WebSocket. Check that the socket is open |
| The server rejects the file | `MaxFileSize` is in bytes: `5 << 20` is 5 MB. `Accept` needs the extension with its dot, such as `".pdf"` |
| A staged file disappeared | With no `Dir`, the server removes the file [when its connection or its request ends](#volume-staged-to-the-servers-disk). Set `Dir`, or move the file in the action |
| Files named `multipart-*` stay in the temp directory of the system | Go writes them for a form with more than 32 MB of files, and the server removes them at the end of the request. If your middleware reads the form first, it must call `r.MultipartForm.RemoveAll()` itself |
| The field shows "the upload is not known or too old" | A Direct upload ended without a WebSocket. All instances share one session store, the browser keeps its cookies, the page still has the same path, and the upload ended within the [time limit](#direct-browser-uploads-straight-to-cloud-storage) |
| A Direct upload fails in the browser | The presigned URL has not expired, and the bucket's CORS rules allow the PUT |

## Next steps

- [Avatar Upload](/recipes/apps/avatar-upload) is one Volume field with validation and a saved file.
- [Upload Modes](/recipes/apps/upload-modes) runs all four modes side by side.
- [File Upload](/recipes/ui-patterns/forms/file-upload) is the pattern for a plain multipart form.

---
title: "Avatar Upload"
description: "A profile form that uploads an avatar with validation and an instant preview — a plain file input riding the ordinary form submit, using the default Volume upload mode."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/avatar-upload.md"
---

# Avatar Upload

Build a profile form with an avatar field: the file rides the ordinary form submit, the server checks it, and the saved image shows straight away. The full source is [`examples/avatar-upload/`](https://github.com/livetemplate/docs/tree/main/examples/avatar-upload).

## The upload field

```go include="/examples/avatar-upload/main.go" lines="119-128"
```

`WithUpload("avatar", …)` declares the field and its limits. With no `Mode`, it uses Volume, the default of the [four upload modes](/reference/uploads#upload-modes). With no `Dir`, the bytes stage to a temp directory, and the app moves them on completion.

<details class="more">
<summary>Keeping the file where it lands</summary>

Set `Dir: "uploads"` with `Mode: livetemplate.UploadModeVolume`, and LiveTemplate keeps the staged file in a directory you own, with no move step. See [Volume mode](/reference/uploads#volume--staged-to-the-servers-disk). For a stream straight to remote storage, or a browser upload to S3 or GCS, see [Upload Modes](/recipes/apps/upload-modes).

</details>

## The form

```html include="/examples/avatar-upload/avatar-upload.tmpl" lines="34-72"
```

The file input has no upload attribute. Its `name="avatar"` pairs it with the `WithUpload("avatar", …)` registration, and the file travels in the form's `multipart/form-data` submit. `{{range .lvt.Uploads "avatar"}}` lists the entries, and `.lvt.UploadError` shows a rejected file. `lvt-form:preserve` stops the client resetting the form after a save.

<details class="more">
<summary>Why the progress bar doesn't animate</summary>

On this path the whole file arrives in one multipart POST, so the entry is already complete when it renders. The `<progress>` element reports a finished upload. For byte-by-byte progress, add `lvt-upload="avatar"` to the input, which sends the file in chunks over the WebSocket. See [`upload-autoupload`](https://github.com/livetemplate/docs/tree/main/examples/upload-autoupload) and [Upload Modes](/recipes/apps/upload-modes).

</details>

## Saving the profile

```go include="/examples/avatar-upload/main.go" lines="29-45"
```

```go include="/examples/avatar-upload/main.go" lines="72-88"
```

The form's `name="updateProfile"` routes the submit to `UpdateProfile`, which reads the text fields and the file in one action. `ctx.GetCompletedUploads("avatar")` returns each staged file with its path in `entry.TempPath`. The handler renames it into `uploads/` and puts the URL in state.

## Validation

| Rule | Rejects |
|---|---|
| `Accept` | a file of another type, such as `.txt` or `.pdf` |
| `MaxFileSize` | a file over 5 MB |
| `MaxEntries: 1` | more than one file |

`UploadConfig` applies these before the handler runs. A rejected file shows its error through `.lvt.UploadError` and never appears in `GetCompletedUploads`.

<details class="more">
<summary>Checking the file's content</summary>

A client can send a false MIME type. For a security-critical upload, also check the file's content in the handler; see [Content validation](/reference/uploads#content-validation).

</details>

## Next steps

- [File Upload pattern](/recipes/ui-patterns/forms/file-upload) — a plain multipart form, and a chunked one with live progress.
- [Upload reference](/reference/uploads) — full config, helpers, and the mode matrix.

## Appendix

### Running the example

```bash
cd examples/avatar-upload
GOWORK=off go run main.go
```

Open <http://localhost:8080>, choose an image, and click **Save Profile**. The avatar appears above the form. The [end-to-end test](https://github.com/livetemplate/docs/blob/main/examples/avatar-upload/avatar-upload_test.go) drives the same flow in a real browser.

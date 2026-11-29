---
title: "Avatar Upload"
description: "A profile form that uploads an avatar with validation and an instant preview — a plain file input riding the ordinary form submit, with the limits set in UploadConfig."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/avatar-upload.md"
---

# Avatar Upload

Build a profile form with an avatar field: the file rides the ordinary form submit, the server checks it, and the saved image shows straight away. The full source is [`examples/avatar-upload/`](https://github.com/livetemplate/docs/tree/main/examples/avatar-upload).

## The upload field

```go include="/examples/avatar-upload/main.go" lines="119-128"
```

`WithUpload("avatar", …)` declares the field and its limits. With no `Mode` it uses [Volume](/reference/uploads#volume--staged-to-the-servers-disk), the default: the bytes stage to a temp directory, and the handler moves them.

## The form

```html include="/examples/avatar-upload/avatar-upload.tmpl" lines="34-72"
```

The file input has no upload attribute. Its `name="avatar"` pairs it with the `WithUpload("avatar", …)` registration, and the file travels in the form's `multipart/form-data` submit. `{{range .lvt.Uploads "avatar"}}` lists the entries, and `.lvt.UploadError` shows a rejected file. `lvt-form:preserve` stops the client resetting the form after a save, so the name and email stay in their inputs.

The whole file arrives in one POST, so the `<progress>` element only ever reports a finished upload. [File Upload](/recipes/ui-patterns/forms/file-upload) has the chunked version with live progress.

## Saving the profile

```go include="/examples/avatar-upload/main.go" lines="29-45"
```

```go include="/examples/avatar-upload/main.go" lines="47-94"
```

`UpdateProfile` reads the text fields and the file in one action. `ctx.GetCompletedUploads("avatar")` returns each staged file with its path in `entry.TempPath`. The handler renames it into `uploads/` and puts the URL in state, and the template shows it as the avatar.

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

- [Upload Modes](/recipes/apps/upload-modes) — the same input sent to cloud storage, through the server, or nowhere.
- [Upload reference](/reference/uploads) — the full config and the template helpers.

## Appendix

### Run it

```bash
cd examples/avatar-upload
GOWORK=off go run main.go
```

Open <http://localhost:8080>, choose an image, and click **Save Profile**. The avatar appears above the form.

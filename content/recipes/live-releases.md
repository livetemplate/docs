---
title: "Live Framework Releases"
description: "A live REST-backed docs page that fetches recent LiveTemplate releases from GitHub through tinkerdown sources."
---

# Live Framework Releases

The latest LiveTemplate releases, fetched from the GitHub Releases API when the page loads. The same `lvt-source` block that reads the patterns API can bind any REST endpoint.

```lvt
<div lvt-source="releases" class="releases-feed">
    {{if .Error}}
    <p><mark>Could not fetch releases: {{.Error}}</mark></p>
    <p>The GitHub API rate-limits unauthenticated requests to 60/hour. If you're seeing this and the docs site has been busy, try again in a few minutes — or visit <a href="https://github.com/livetemplate/livetemplate/releases">the releases page directly</a>.</p>
    {{else if not .Data}}
    <p>No releases found.</p>
    {{else}}
    <p data-test="releases-summary">Showing the latest <strong>{{len .Data}}</strong> releases of <code>livetemplate/livetemplate</code>.</p>
    <table>
        <thead>
            <tr><th>Tag</th><th>Published</th><th>Highlights</th></tr>
        </thead>
        <tbody>
            {{range .Data}}
            <tr data-test="release-row" data-tag="{{.TagName}}">
                <td><a href="{{.HtmlUrl}}"><strong>{{.TagName}}</strong></a></td>
                <td>{{.PublishedAt}}</td>
                <td>
                    {{if .Name}}<em>{{.Name}}</em>{{end}}
                </td>
            </tr>
            {{end}}
        </tbody>
    </table>
    {{end}}
</div>
```

## The source definition

```yaml
sources:
  releases:
    type: rest
    from: https://api.github.com/repos/livetemplate/livetemplate/releases
    cache:
      ttl: 1h          # GitHub allows 60 unauth requests/hour; 1h cache keeps us well under
```

The block reads `releases` from the site's `tinkerdown.yaml`. The one-hour cache calls GitHub once an hour per machine, under its limit of 60 unauthenticated requests.

<details class="more">
<summary>Private endpoints and tokens</summary>

`releases` is public, so it needs no `headers:` block. For a private repo or an internal API behind a token, the `headers:` block expands `${ENV_VAR}`, and the secret stays out of the YAML.

</details>

## Adding another source

```yaml
sources:
  status:
    type: rest
    from: https://your-status.example.com/api/incidents
    cache:
      ttl: 5m
    headers:
      Authorization: "Bearer ${STATUS_TOKEN}"
    result_path: data.incidents
```

Any page can then render it with `<table lvt-source="status" lvt-columns="title,impact,started_at">`. No Go code.

<details class="more">
<summary>Other REST source options</summary>

`result_path`, `query_params`, `retry` and `auto_bind: false` are in the [tinkerdown source reference](https://github.com/livetemplate/tinkerdown).

</details>

## Next steps

- [How This Docs Site Works](/recipes/how-this-site-works) — the site's build loop and its other live source.
- [UI pattern recipes](/recipes/ui-patterns/) — the catalog the patterns source feeds.

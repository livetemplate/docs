---
title: "Introduction"
description: "What LiveTemplate is and when to use it: interactive web apps written in Go's html/template, with the state kept on the server."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/introduction.md
---

# Introduction

You write an `html/template` and a small Go controller. When someone clicks a
button or submits a form, the server runs a controller method, renders the
template again, and sends the browser only the parts of the page that changed.

Most of the time you write plain HTML. A `<button name="increment">` calls the
controller's `Increment` method, with no extra attributes. You add an `lvt-*`
attribute only for behavior HTML can't express, such as a debounce, a keyboard
shortcut or a class toggle.

A client framework such as React can do the same job, and for a canvas editor
it's the better choice. For a settings page, though, it means keeping two copies
of the same data in sync: one in the browser and one on the server. LiveTemplate
keeps one copy, on the server.

## When to use it

It suits apps in Go that need live behavior: forms with inline validation, sync
across tabs, dashboards that update themselves, and views shared between users.
None of them needs a separate frontend.

The same program works as a plain form POST, so it
[keeps working](/recipes/progressive-enhancement/) with JavaScript turned off,
and uses a WebSocket when JavaScript is on.

It suits canvas editors, offline-first apps and animation-heavy UIs less well.
Their logic belongs in the browser, and keeping it on the server works against
you.

## How it compares

The server renders HTML and sends updates over a WebSocket, like Phoenix
LiveView, and your templates use ordinary form markup, like htmx. The
[comparison on the home page](/#compare) says where htmx, templ, Alpine.js,
LiveView and React are each the better choice.

## Next steps

- **[Install](/getting-started/install)** — add LiveTemplate to a Go module.
- **[Your First App](/getting-started/your-first-app)** — build a counter in about ten minutes.
- **[Mental Model](/getting-started/mental-model)** — how a click becomes a patch to the page.

After the Learn pages, [Concepts](/guides/standard-html-reactivity) explains
each part in more depth, and [Recipes](/recipes/) and [Apps](/recipes/apps/)
have code to copy.

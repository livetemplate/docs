---
title: "LiveTemplate: build reactive web apps in Go with plain HTML"
description: "You write the page in plain HTML and the logic in Go methods. The server sends the browser only the parts that changed. For behavior that HTML cannot express, for example a debounce, you use custom HTML attributes (lvt-*)."
layout: landing
---

<!-- NOTE FOR EDITORS: never put a blank line inside a <pre> block on this page.
     Goldmark ends an HTML block at the first blank line, so everything after it
     is re-parsed as markdown: indentation is stripped and <p> tags appear
     inside the <code>. Keep snippets compact instead. -->

<header class="site"><div class="hdr-in">
  <a class="logo" href="#top">
    <svg width="19" height="19" viewBox="0 0 20 20" fill="none" aria-hidden="true"><rect x="1.5" y="1.5" width="17" height="17" rx="4" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M11.2 4.2 L6.6 10.6 H9.6 L8.8 15.8 L13.4 9.4 H10.4 Z" fill="var(--accent)"/></svg>
    LiveTemplate
  </a>
  <nav class="hdr-nav">
    <a href="/getting-started/introduction">Docs</a>
    <a href="/recipes/">Recipes</a>
    <a href="/reference/api">Reference</a>
    <a href="https://github.com/livetemplate/livetemplate">GitHub</a>
    <a class="btn btn-primary" href="/getting-started/introduction">Get started</a>
  </nav>
</div></header>

<div id="top" class="shell">

<main class="doc">

<section class="hero">
  <div class="hero-text">
    <div class="eyebrow">Alpha · a Go library for server-rendered apps</div>
    <h1>Build reactive web apps in Go with plain HTML.</h1>
    <p class="sub">You write the page in plain HTML and the logic in Go methods. For behavior that HTML cannot express, for example a debounce, you use custom HTML attributes (<code>lvt-*</code>).</p>
    <p class="sub">Like Phoenix LiveView, the server sends only what changed.</p>
    <div class="cta-row">
      <a class="btn btn-primary" href="/getting-started/introduction">Get started →</a>
      <code class="get">go get github.com/livetemplate/livetemplate</code>
    </div>
  </div>
  <div class="demo">
    <div class="demo-bar"><span class="dot"></span> reading list · running on this page</div>
    <div class="demo-body">

```embed-lvt path="/apps/reading-list/" upstream="http://localhost:9091" height="270px"
```

</div>
  </div>
</section>

<section id="html" class="step">
  <h2>Plain HTML is the interface</h2>
  <p class="lead">The reading list at the top of this page is one template and two Go methods.</p>

  <div class="map">
    <code>&lt;button name="add"&gt;</code><span class="arrow">calls</span><code>Add</code>
    <code>&lt;input name="title"&gt;</code><span class="arrow">arrives as</span><code>ctx.GetString("title")</code>
    <code>required</code><span class="arrow">runs again in</span><code>ctx.ValidateForm()</code>
  </div>

  <div class="code-pair">
    <div class="snip">
      <div class="snip-label">list.tmpl · the form and the list</div>
<pre class="language-html"><code class="language-html">&lt;form method="POST"&gt;
  &lt;input name="title" required&gt;
  &lt;button name="add"&gt;Add&lt;/button&gt;
&lt;/form&gt;
&lt;ul&gt;
  {{range .Shown}}&lt;li&gt;{{.}}&lt;/li&gt;{{end}}
&lt;/ul&gt;</code></pre>
    </div>
    <div class="snip">
      <div class="snip-label">list.go · the method that the button calls</div>
<pre class="language-go"><code class="language-go">func (c *Controller) Add(s State, ctx *livetemplate.Context) (State, error) {
    if err := ctx.ValidateForm(); err != nil {
        return s, err
    }
    s.Books = append(s.Books, ctx.GetString("title"))
    return s, nil
}</code></pre>
    </div>
  </div>

  <p class="note"><a href="/recipes/apps/reading-list">The reading list, step by step</a></p>

</section>

<section id="attributes" class="step">
  <h2>An attribute for what HTML cannot express</h2>
  <p class="lead">HTML cannot express "wait until the typing stops". The search box has an attribute for it.</p>

  <div class="map">
    <code>lvt-on:input="search"</code><span class="arrow">calls</span><code>Search</code>
    <code>lvt-mod:debounce="300"</code><span class="arrow">waits</span><code>300 ms after the last key</code>
  </div>

  <div class="code-pair">
    <div class="snip">
      <div class="snip-label">list.tmpl · the search box</div>
<pre class="language-html"><code class="language-html">&lt;input type="search" name="q"
       lvt-on:input="search"
       lvt-mod:debounce="300"&gt;</code></pre>
    </div>
    <div class="snip">
      <div class="snip-label">list.go · the method that the search box calls</div>
<pre class="language-go"><code class="language-go">func (c *Controller) Search(s State, ctx *livetemplate.Context) (State, error) {
    s.Query = ctx.GetString("q")
    return s, nil
}</code></pre>
    </div>
  </div>

  <p class="note"><a href="/reference/client-attributes">All the attributes</a></p>
</section>

<section id="patch" class="step">
  <h2>The server sends only what changed</h2>

  <div class="loop" role="img" aria-label="The path of one update: you press Add, the browser sends the action, Add runs on the server, the server renders the template and compares it with the last render, one row comes back, and the browser adds the row.">
    <span class="in-browser">You press Add</span><span class="arrow">→</span>
    <span class="in-browser">The browser sends the action</span><span class="arrow">→</span>
    <span class="on-server"><code>Add</code> runs</span><span class="arrow">→</span>
    <span class="on-server">The server renders and compares</span><span class="arrow">→</span>
    <span class="on-server">One row comes back</span><span class="arrow">→</span>
    <span class="in-browser">The browser adds the row</span>
  </div>
  <div class="loop-key"><span class="in-browser">browser</span><span class="on-server">server</span></div>

  <div class="scene" role="img" aria-label="The browser sends the add action to the server. The server sends back one new row, and the browser adds that row to the list.">
    <div class="scene-box in-browser">
      <div class="scene-label">browser</div>
      <div class="mock">
        <div class="mock-form"><span class="mock-input"></span><span class="mock-btn">Add</span></div>
        <div class="mock-row"></div>
        <div class="mock-row"></div>
        <div class="mock-row"></div>
        <div class="mock-row"></div>
        <div class="mock-row new">Crafting Interpreters</div>
      </div>
    </div>
    <div class="lane">
      <div class="track"><span class="pkt up">{"action":"add","data":{"title":"Crafting Interpreters"},"submitter":"add"}</span></div>
      <div class="track"><span class="pkt down">{"tree":{"3":[["a",[{"0":"Crafting Interpreters","_k":"f31f3627d95a"}]]]}}</span></div>
    </div>
    <div class="scene-box on-server">
      <div class="scene-label">server</div>
      <div class="srv-step run"><code>Add</code> runs</div>
      <div class="srv-step diff">render, then compare</div>
    </div>
  </div>

  <p class="note">These are the two WebSocket messages for one new title. The <code>meta</code> field is not shown. <a href="/getting-started/mental-model">How an update works</a></p>
</section>

<section id="read" class="step">
  <h2>Easy to read and debug</h2>
  <p class="lead">A coding agent can write the app. A person still reads the code.</p>
  <div class="tiles">
    <a class="tile" href="/getting-started/introduction"><b>One template</b><span>The page is plain HTML.</span></a>
    <a class="tile" href="/reference/controller-pattern"><b>One place for state</b><span>The state is a Go struct on the server.</span></a>
    <a class="tile" href="/getting-started/mental-model"><b>One path for each update</b><span>An action, a Go method, a render and a patch.</span></a>
    <a class="tile" href="/cli/testing"><b>Messages you can read</b><span>A test reads the console logs and the WebSocket messages.</span></a>
  </div>
  <p class="note"><a href="/cli/#install-an-ai-agent"><code>lvt install-agent</code></a> copies instructions for a coding agent into your project.</p>
</section>

<section id="more" class="step">
  <h2>Built-in features</h2>
  <div class="links">
    <a href="/reference/uploads"><span class="link-t">File uploads</span><span class="link-g">progress while the file uploads</span></a>
    <a href="/recipes/login/"><span class="link-t">Login</span><span class="link-g">a login form and sessions</span></a>
    <a href="/reference/session"><span class="link-t">Sessions and state</span><span class="link-g">state for each browser or user</span></a>
    <a href="/reference/navigate"><span class="link-t">Navigation</span><span class="link-g">change pages without a reload</span></a>
    <a href="/cli/"><span class="link-t">Scaffolding</span><span class="link-g">generate an app from the command line</span></a>
    <a href="/recipes/pubsub"><span class="link-t">Real-time updates</span><span class="link-g">update all tabs and all users</span></a>
    <a href="/recipes/server-push"><span class="link-t">Loading states</span><span class="link-g">show progress during slow work</span></a>
    <a href="/client/"><span class="link-t">Browser client</span><span class="link-g">the script that updates the page</span></a>
    <a href="/guides/observability"><span class="link-t">Observability</span><span class="link-g">metrics and tracing</span></a>
    <a href="/recipes/ui-patterns/"><span class="link-t">UI patterns</span><span class="link-g">one small example for each pattern</span></a>
    <a href="/recipes/how-this-site-works"><span class="link-t">This site</span><span class="link-g">how this LiveTemplate app works</span></a>
    <a href="/guides/scaling"><span class="link-t">Scaling</span><span class="link-g">run on more than one instance</span></a>
  </div>
</section>

<section class="cta">
  <div>
    <h2>Get started</h2>
<pre class="install">$ go get github.com/livetemplate/livetemplate</pre>
    <div class="cta-row">
      <a class="btn btn-primary" href="/getting-started/introduction">Get started →</a>
    </div>
    <p class="note">LiveTemplate is in alpha. The core works and has tests. The API can change before v1.0.</p>
  </div>
  <img class="gopher" src="/assets/gopher-front.svg" alt="The Go gopher" width="132">
</section>

</main>
</div>

<footer class="site"><div class="foot-in">
  <div class="foot-brand">
    <svg width="17" height="17" viewBox="0 0 20 20" fill="none" aria-hidden="true"><rect x="1.5" y="1.5" width="17" height="17" rx="4" fill="none" stroke="#6B6862" stroke-width="1.6"/><path d="M11.2 4.2 L6.6 10.6 H9.6 L8.8 15.8 L13.4 9.4 H10.4 Z" fill="#6B6862"/></svg>
    LiveTemplate
  </div>
  <div class="foot-links">
    <a href="/getting-started/introduction">Docs</a>
    <a href="/recipes/">Recipes</a>
    <a href="/reference/api">Reference</a>
    <a href="https://github.com/livetemplate/livetemplate">GitHub</a>
    <a href="/changelog">Changelog</a>
    <a href="https://github.com/livetemplate/livetemplate/blob/main/LICENSE">License</a>
  </div>
  <div class="attrib">
    <span>© the LiveTemplate authors</span>
    <span>Gopher by <a href="http://reneefrench.blogspot.com/">Renée French</a>, vector by <a href="https://github.com/golang-samples/gopher-vector">Takuya Ueda</a> · <a href="https://creativecommons.org/licenses/by/3.0/">CC BY 3.0</a></span>
  </div>
</div></footer>

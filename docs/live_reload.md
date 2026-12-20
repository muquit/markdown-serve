# Live Reload

When `-watch` is enabled (the default), the server uses @FSNOTIFY@ to watch the served directory tree for changes. When a `.md` file is written, the browser reloads automatically. It uses @REVISION_POLLING@: the page asks `/events` for a revision number once a second and reloads when the number changes. No WebSocket or external tooling is needed.

To disable live reload:
```
markdown-serve -watch=false
```

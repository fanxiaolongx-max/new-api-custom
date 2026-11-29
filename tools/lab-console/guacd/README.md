# Patched guacd (terminal emulator fixes)

Guacamole renders SSH/Telnet terminals with its own server-side emulator in guacd. In 1.6.0 it
misplaces the cursor after full-screen programs such as codex exit, so later output is drawn over
older lines (typically on the first screen row, after a stray `tate=clear`).
`guacd-1.6.0-terminal-fixes.patch` fixes four emulator bugs:

1. **Prefixed CSI sequences ran as plain functions.** `CSI < 1 u` / `CSI > 7 u` / `CSI ? u`
   (kitty keyboard protocol) restored the saved cursor, and `CSI > 4;0 m` (modifyOtherKeys) changed
   text attributes. Sequences with a `<`, `=` or `>` prefix are now ignored (except `CSI > c`, which
   keeps its previous reply), and `CSI s` / `CSI u` only act without a prefix.
2. **Sequences with an intermediate byte** (`CSI ? 1007 $ p`, `CSI 0 SP q`, ...) are ignored instead
   of being dispatched by their final byte.
3. **Unknown OSC payloads were printed.** `OSC 7501;state=clear` (codex), `OSC 7` (working
   directory) and `OSC 10/11` colour queries are now swallowed up to their terminator.
4. **`?1049` shared the `ESC 7` saved-cursor slot.** It now keeps its own saved cursor (as xterm
   does), and returning to the normal buffer resets the scroll region the program may have left.

## Build

The upstream Dockerfile builds each dependency from its newest tag; pin them to the versions the
official 1.6.0 image ships, otherwise libwebsockets v5 fails to configure:

```bash
git clone --depth 1 --branch 1.6.0 https://github.com/apache/guacamole-server.git
cd guacamole-server && git apply /path/to/guacd-1.6.0-terminal-fixes.patch
docker build -t guacd-custom:1.6.0-termfix \
  --build-arg 'WITH_LIBWEBSOCKETS=v4\.3\.5' --build-arg 'WITH_FREERDP=2\.11\.7' \
  --build-arg 'WITH_LIBVNCCLIENT=LibVNCServer-0\.9\.15' --build-arg 'WITH_LIBTELNET=0\.23' .
```

`docker-compose.override.yml` points the `guacd` service at `guacd-custom:1.6.0-termfix`; deleting
that entry and running `docker compose up -d --no-deps guacd` returns to `guacamole/guacd:1.6.0`.
Restarting guacd drops every open Guacamole session.

## Verify

Run `alt-screen-cursor-test.sh` in a Guacamole SSH terminal. It replays the sequences codex sends
on start and exit; the "Disconnected ..." line must appear right under `line C` with no `tate=...`
text anywhere.

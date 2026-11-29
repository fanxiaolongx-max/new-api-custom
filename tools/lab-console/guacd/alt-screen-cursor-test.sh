#!/usr/bin/env bash
# Replays what codex sends when it starts and exits, to check the guacd terminal fixes.
# Run it in a Guacamole SSH terminal.
#
# Fixed guacd: the "Disconnected ..." line sits right under "line C", no "tate=..." text shows up,
# and the next prompt follows it.
# Unpatched guacd: the message is drawn on the first screen row, after a stray "tate=clear".
printf 'line A\nline B\nline C\n'

# Startup: kitty keyboard push/query, modifyOtherKeys, enter the alternate screen.
printf '\033[>4;0m\033[>7u\033[?u\033[?1007$p\033[?1049h\033[1;1H\033[J'
printf 'inside the alternate screen\0337\033[5;10r'
printf '\033]7501;state=idle:app=codex\033\\'
sleep 0.3

# Exit: kitty keyboard pop, leave the alternate screen, app-private OSC, then the goodbye text.
printf '\033[1;1H\033[J\033[<1u\033[?1049l\033[<1u\033[<u\033[>4;0m'
printf '\033]7501;state=clear\033\\'
printf 'Disconnected from this task. (this line should sit right under "line C")\r\n'

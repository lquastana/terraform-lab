# Vigilance orange

A day of ops, in the first person. You sit down at the desk of a colleague who left on Friday; the code is his, the phone rings for you, and the river is rising. Everything happens on the screen: mails, editor, terminal, consoles. The `terraform` you type is **the real one**; the company, the people and the platforms are invented.

The game is a way to prepare the Terraform Associate exam by practice: no quiz. It is in English, like the exam. The source code and its comments are in French.

## Requirements

- Windows with WSL, and `terraform` installed inside WSL (`wsl terraform version` must answer).
- Edge or Chrome.
- To build the game once: Node.js, Go, and Git Bash (or any `sh`).

## Build

The repository holds the source only. Build the game program once:

```sh
npm install
sh outils/construire.sh        # bundles the screen, then builds bin/vigilance (a Linux binary, run inside WSL)
```

## Play

Double-click **Jouer.cmd**. It starts the game server in WSL, then opens the game window in Edge or Chrome. If `bin/vigilance` is missing, it says so and gives the build command.

- Nine hours of the day, 15 to 60 minutes each. Play them in order or separately.
- Everything is saved as you type. Close whenever you want, the game resumes at the same step.
- The panel on the right always says what to obtain and what is missing. It looks at the result, not at the way you wrote it.
- Stuck? "Point me in the right direction" gives more and more precise hints, down to a full solution. No penalty.
- AZERTY or QWERTY: at first launch, the game asks you to press the key marked A. If Windows gives the window another layout, the game corrects it. Change it in Settings, Keyboard.
- An hour that went wrong can be restarted from the menu, without touching the others.

What is practised, objective by objective: [COUVERTURE.md](COUVERTURE.md) (in French).

## What the game touches

- It calls neither Azure, nor HCP Terraform, nor any firewall. The providers and the services are simulated inside the program.
- The game terminal is isolated: it sees neither the Windows folders, nor your real home folder, nor your Terraform tokens.
- The voices are the browser's. In Edge, the natural voices are online: the text of the lines (fictional) goes through Microsoft's speech service. Without network, a Windows voice takes over; they can also be turned off.
- The saved game lives in WSL, in `~/.local/share/vigilance-orange`. "Start everything over" moves the old one to `.parties`.

## Under the hood

| Folder | Content |
|---|---|
| `serveur/` | Go: local server, simulated providers, HCP, Vault, remote state, story (`chapitres_a.go`, `chapitres_b.go`) |
| `src/` | The screen: 3D office (three.js), editor (CodeMirror), terminal (xterm.js) |
| `outils/` | Build and tests |

```sh
node outils/epreuves.mjs tout           # every hour: a solution with mistakes on the way, and a variant
node outils/jouer.mjs                   # the whole day, on the keyboard, in a real browser
node outils/clavier.mjs                 # AZERTY and QWERTY keys, Windows set the same way or the other way round
node outils/vues.mjs                    # AltGr, paste, focus, screenshots
node outils/visite.mjs                  # every page of every hour
node outils/son.mjs                     # a voice for each character (opens Edge off screen)
node outils/reprise.mjs                 # hard stops and resumes
node outils/couverture.mjs              # the official list against the code
```

Libraries: Terraform Plugin Framework (MPL-2.0), three.js, CodeMirror and xterm.js (MIT).

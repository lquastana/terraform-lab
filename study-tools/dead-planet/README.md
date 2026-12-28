# La planète morte (The Dead Planet)

A top-down adventure and puzzle game in a web page (plain canvas, no library). The story follows the eight domains of the Terraform Associate exam: one mini-game per big concept, never a question. Shooting is secondary (Space, automatic aim) and is never needed to move forward.

The game is in French.

## Play

Double-click `index.html`, or serve the folder:

```sh
python3 -m http.server 8791
# then open http://localhost:8791
```

| Key | Action |
|---|---|
| Z Q S D or arrows | Walk |
| E | Act, pick up, put down |
| H | Ask Provi for a hint |
| C | Map |
| Shift | Roll |
| Space | Push a Drift away |

On a phone, the controls appear on the screen. The game saves itself in the browser.

## The mini-games

| In the game | In Terraform | Domain |
|---|---|---|
| The lanterns the wind keeps blowing out | Describing the result, idempotence | 1 |
| Provi's cores | Providers, version constraints, lock file | 2 |
| The cables of the air station | Plan, apply, dependency graph, cycle | 3 |
| The four tanks | `count` or `for_each`, `moved` | 4 |
| The three seals of the forest | `create_before_destroy`, `prevent_destroy`, `ignore_changes` | 4 |
| The well and the greenhouse | Modules, variables, outputs | 5 |
| The three boxes of the Filter | Drift, `-refresh-only` | 6 |
| Sol's lock | State lock, `force-unlock`, destroy order | 6 |
| The labels of the Moussus | `import` | 7 |
| The three laws | Policy enforcement levels in HCP Terraform | 8 |

## Files

- `monde.js`: the map (100 × 80 tiles), what blocks the way at each stage, the ground.
- `dessin.js`: characters, machines and animated scenery.
- `enigmes.js`: the logic of the puzzles (what Terraform would really do), hints, notebook.
- `son.js`: synthesized music and sound effects.
- `jeu.js`: story, dialogues, actions, the arrow to the goal, saving.

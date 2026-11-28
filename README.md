# Sounds pack for Rune

The 936 interface sounds of [UI SFX](https://uisfx.com): twelve packs, each
with the same 78 cues, registered as [sounds](https://docs.rune.build/learn/sounds)
you can play from Rune. Installing the pack makes Rune's built-in `error`,
`warning`, `info` and `success` sounds, the terminal bell, the tabs and the
quick menu play the minimal pack.

## Sounds

Each sound is named `uisfx-<pack>-<cue>`, such as `uisfx-minimal-success` or
`uisfx-arcade-level-up`. Preview them all at [uisfx.com](https://uisfx.com),
or hear one in Rune with `guisound`, which completes the names:

```text
guisound uisfx-glass-notification
```

### Packs

| Pack | Character | Good fit |
| --- | --- | --- |
| `minimal` | Dry, precise, almost invisible. | Productivity, SaaS, system UI |
| `soft` | Rounded felt, warm and reassuring. | Mobile, wellness, friendly SaaS |
| `glass` | Bright, crystalline, and premium. | Media, finance, luxury products |
| `arcade` | Chunky pixels and cheerful voltage. | Games, streaks, gamified learning |
| `mechanical` | Switches, relays, and firm detents. | Devtools, hardware, industrial UI |
| `organic` | Wood, water, breath, and small stones. | Education, kids, calm games |
| `dreamy` | Airy blooms, soft light, and slow sparkle. | Creative tools, wellness, ambient apps |
| `scifi` | Clean holographic pings with a restrained digital shimmer. | AI tools, spatial UI, futuristic games |
| `rubber` | Tactile elastic taps with a quick, friendly rebound. | Kids, playful mobile, casual games |
| `cinematic` | Deep impacts, polished tails, and quiet scale. | Premium media, games, dramatic moments |
| `studio` | Tactile editing precision with warm cinematic restraint. | Film, audio, and AI creative tools |
| `zen` | Pure tones, dry wood, and brief washi detail. | Mindfulness, reading, writing, calm productivity |

### Cues

| Category | Cues |
| --- | --- |
| Input | `hover`, `press`, `release`, `double-click`, `focus`, `long-press` |
| Selection | `select`, `deselect`, `toggle-on`, `toggle-off`, `check`, `uncheck` |
| Navigation | `open`, `close`, `back`, `forward`, `expand`, `collapse` |
| Editing | `delete`, `cancel`, `undo`, `redo`, `copy`, `paste` |
| Movement | `drag-start`, `drop`, `snap`, `swipe`, `reorder`, `invalid-drop` |
| Communication | `send`, `receive`, `notification`, `mention`, `typing`, `reaction` |
| Feedback | `success`, `error`, `warning`, `info`, `blocked`, `retry` |
| Progress | `start`, `stop`, `progress-step`, `complete`, `queued`, `checkpoint` |
| Loops | `loading`, `processing`, `recording`, `connecting`, `scanning`, `streaming` |
| Media | `play`, `pause`, `seek`, `volume-change`, `skip-next`, `skip-previous` |
| System | `connect`, `disconnect`, `lock`, `unlock`, `wake`, `sleep` |
| Reward | `reward`, `level-up`, `achievement`, `streak`, `badge`, `bonus` |
| Commerce | `add-to-cart`, `remove-from-cart`, `checkout`, `purchase`, `coupon`, `refund` |

UI SFX's [taxonomy](https://github.com/romainsimon/uisfx/blob/main/docs/taxonomy.md)
describes what each cue is for. The loop cues are seamless loops in UI SFX;
Rune plays them once.

## Install

In the Rune console, run:

```text
pkg install github.com/unstablebuild/rune-sounds-pack
```

The install registers every sound and maps these settings to the minimal
pack:

| Setting | Sound |
| --- | --- |
| `sounds.error` | `uisfx-minimal-error` |
| `sounds.warning` | `uisfx-minimal-warning` |
| `sounds.info` | `uisfx-minimal-info` |
| `sounds.success` | `uisfx-minimal-success` |
| `terminal.bell` | `uisfx-minimal-blocked` |
| `browser.tab_sounds.hover` | `uisfx-minimal-hover` |
| `browser.tab_sounds.click` | `uisfx-minimal-select` |
| `workspace.tab_sounds.hover` | `uisfx-minimal-hover` |
| `workspace.tab_sounds.click` | `uisfx-minimal-select` |
| `gui.quick_menu_sounds.hover` | `uisfx-minimal-hover` |
| `gui.quick_menu_sounds.click` | `uisfx-minimal-press` |

The built-in sounds play right away; the terminal bell, the tabs and the quick
menu change after `themereload`. The quick menu plays sounds only when its
buttons set a `sprite`. If your config already sets one of these, Rune keeps
your value, so set it yourself as shown below.

## Switch sounds

Point a built-in sound, the terminal bell, the tabs, the quick menu or a
[program status](https://docs.rune.build/learn/terminal/program-status#sounds)
at any sound of the pack, then run `themereload`. For example, to play the
soft pack, and the `complete` cue when a program is done:

```yaml
sounds:
  error: uisfx-soft-error
  warning: uisfx-soft-warning
  info: uisfx-soft-info
  success: uisfx-soft-success
terminal:
  bell: uisfx-soft-blocked
browser:
  tab_sounds:
    hover: uisfx-soft-hover
    click: uisfx-soft-select
workspace:
  tab_sounds:
    hover: uisfx-soft-hover
    click: uisfx-soft-select
gui:
  quick_menu_sounds:
    hover: uisfx-soft-hover
    click: uisfx-soft-press
program_status:
  sounds:
    done: uisfx-soft-complete
```

```python
config["sounds"]["error"] = "uisfx-soft-error"
config["sounds"]["warning"] = "uisfx-soft-warning"
config["sounds"]["info"] = "uisfx-soft-info"
config["sounds"]["success"] = "uisfx-soft-success"
config["terminal"]["bell"] = "uisfx-soft-blocked"
config["browser"]["tab_sounds"] = {"hover": "uisfx-soft-hover", "click": "uisfx-soft-select"}
config["workspace"]["tab_sounds"] = {"hover": "uisfx-soft-hover", "click": "uisfx-soft-select"}
config["gui"]["quick_menu_sounds"] = {"hover": "uisfx-soft-hover", "click": "uisfx-soft-press"}
config["program_status"]["sounds"]["done"] = "uisfx-soft-complete"
```

To go back to Rune's built-in tones, remove the `error`, `warning`, `info` and
`success` entries from `sounds` and set `terminal.bell` to `warning`. To
silence the tabs or the quick menu, set their `hover` and `click` to `""`.

## Play a sound from an alias

Add a `guisound` step to an [alias](https://docs.rune.build/learn/aliases) to
hear it when the steps before it succeed:

```yaml
command:
  aliases:
    w:
      - write
      - guisound uisfx-minimal-check
```

```python
config["command"]["aliases"]["w"] = ["write", "guisound uisfx-minimal-check"]
```

See [Play a sound from an alias](https://docs.rune.build/learn/sounds#play-a-sound-from-an-alias)
in Rune's Sounds guide for more.

## Test

The test module checks that `config.yaml` registers every file under
`sounds/` by its name and maps the built-in sounds, the terminal bell, the tabs
and the quick menu to the minimal pack. It also decodes every file with the
WAV decoder Rune uses, and checks that each fits in the 10 seconds Rune plays:

```sh
cd tests
go test -count=1 ./...
```

## Credits and license

The sounds are [UI SFX](https://github.com/romainsimon/uisfx) by Yuki Capital,
from version 0.4.0, converted from MP3 to WAV with the silence before each
sound trimmed so it plays the moment it is triggered. UI SFX dedicates them to
the public domain under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/);
see [LICENSE-AUDIO](LICENSE-AUDIO). Attribution is not required, but thank
you to UI SFX for making them. You can
[sponsor UI SFX](https://github.com/sponsors/romainsimon) on GitHub.

The configuration and tests of this pack are [MIT licensed](LICENSE).
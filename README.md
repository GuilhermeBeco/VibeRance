# VibeRance

> ⚠️ **This project was 100% vibe-coded.** It was built to address a very particular, personal use case — no general users, no support, no promises. It was also used as a *scapegoat* for testing **Strata** and some small language models. It was made by **Inkling-2-mini SQ-20**, and the icon itself was generated using **deepai**. Treat it as a test artifact and a personal tool, not a product.

## What it does

VibeRance watches which applications are running and toggles two display-related operations for specific apps:

- **Color saturation** — enables/disables app-level vibrance (via `nvibrant`)
- **Variable refresh rate (VRR)** — enables/disables variable refresh rate (via `kscreen-doctor`)

When a configured app starts (its first instance), the corresponding enable script runs. When the last instance of that app exits, the disable script runs.

## How it works

1. **Config** (`~/.vibe-config.json`) — stores global scripts (enable/disable for each operation) and a list of configured apps with per-app operation flags.
2. **Monitor** — polls `/proc` every second, counts instances of each configured process by name (the `comm` shown in process lists, e.g. `cs2` — works with Steam/Proton games), and fires the enable/disable scripts on transitions.
3. **Scripts** — your original toggle scripts are kept untouched. On startup, the app generates idempotent wrapper scripts in `~/.local/share/vibrance/` that only act when the display isn't already in the desired state (Vibrance via `${XDG_RUNTIME_DIR:-/tmp}/nvibrant-state`, VRR via `kscreen-doctor -o`).
4. **UI** — a Fyne desktop app with three tabs:
   - **Scripts** — edit the 4 enable/disable script paths
   - **Apps** — add/edit/remove configured apps (with a "Scan running apps" button listing live processes, btop-style, to pick one)
   - **Settings** — optional: keep running in the system tray when the window is closed; start at login (with an optional "start in system tray" sub-option that launches with `--tray`)

## Requirements

- Linux (tested on KDE Plasma / Wayland)
- `nvibrant` and `kscreen-doctor` (your own scripts)
- Go 1.27+ and the Fyne dependencies (`sudo pacman -S gtk3 libglvnd` or equivalent)

## Build and run

```sh
go build -o vibrance .
./vibrance
```

`./vibrance --tray` starts the app in the system tray without showing the window.

## Configuration

The config file `~/.vibe-config.json` is created on first save. Example:

```json
{
  "close_to_tray": false,
  "run_at_startup": false,
  "startup_in_tray": false,
  "scripts": {
    "color_saturation_enable": "/home/user/.local/share/vibrance/enable_color_saturation.sh",
    "color_saturation_disable": "/home/user/.local/share/vibrance/disable_color_saturation.sh",
    "variable_refresh_rate_enable": "/home/user/.local/share/vibrance/enable_variable_refresh_rate.sh",
    "variable_refresh_rate_disable": "/home/user/.local/share/vibrance/disable_variable_refresh_rate.sh"
  },
  "apps": [
    {
      "binary": "firefox",
      "color_saturation": true,
      "variable_refresh_rate": false
    }
  ]
}
```

Notes:

- App matching is by process name (the `comm` shown in btop-style process lists, e.g. `cs2`) — this is what makes Proton/game launcher processes detectable. A full path or `.exe` suffix is also accepted in the field and the name is extracted from it.
- "Start at login" writes `~/.config/autostart/vibrance.desktop` (with the app icon included).
- The generated wrappers are idempotent: enable scripts check the current state first, so repeated triggers never flip the display the wrong way.
- The original toggle scripts (`toggle_vibrance.sh`, `toggle_vrr.sh`) are never modified or overwritten by this project.

## Honest disclaimer

This is a personal, work-in-progress, single-user tool. The scripts are not maintained elsewhere — they live as wrappers generated on demand. If your display scripts differ, replace the 4 script paths in the Scripts tab with your own. It has never been a general-purpose product, and the code quality reflects that.

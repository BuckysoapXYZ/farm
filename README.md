# Farm

Farm is a shared garden game and CSA succession-garden simulation built from a Grace contract. Its board,
weather, plant growth, and player actions are defined in `contract/`; the custom view is HTML/SVG with CSS,
not a client-side simulation.

## Screenshots

Desktop captures are 1440×900; phone captures are 390×844 at 2× resolution. The map, season replay, planting
metrics, and work controls are all shown from the running app:

| Desktop | Phone |
|---|---|
| ![Farm world and players](docs/screenshots/home.png) | ![Garden board on a phone](docs/screenshots/board-mobile.png) |
| **World**: enter the shared garden and join as a gardener | **Garden**: see all beds above the compact season scrubber |
| ![Garden map and plot work form](docs/screenshots/board-desktop.png) | ![Phone season preview with growing and ripe plants](docs/screenshots/preview-mobile.png) |
| **Board**: plot map, plant stages, shared work, sowing and watering | **Season preview**: scrub to another date and compare growth without moving the shared clock |
| ![Season timeline and weather chart](docs/screenshots/timeline-desktop.png) | ![Sowing and watering controls on a phone](docs/screenshots/work-mobile.png) |
| **Timeline**: replay the season alongside temperature, rain and growing heat | **Work a plot**: sow from a tray or water a selected bed |
| ![Plant stages and growth metrics for shared plantings](docs/screenshots/growth-desktop.png) | |
| **Plant growth**: stage, moisture, water stress, freshness, and yield for the season's succession beds | |

## Try it

Install Docker, request a Grace build token at https://buckysoap.xyz/feedback, then build and launch Farm:

```sh
curl -fsSL https://raw.githubusercontent.com/BuckysoapXYZ/grace/v1/try.sh | bash -s farm
```

Open http://localhost:8083. The clock is shared: pause or start it from the board to control its three-second
game-day cadence. To stop the app, run `~/grace/grace launch --down farm`.

## Project map

- `contract/spec.go` — garden records and relationships.
- `contract/workflow.go` — shared clock, deterministic weather and crop growth, season values, routes, and guarded game actions.
- `data/plan.tsv` — the crew's season-long succession plan for its beds.
- `ui/shared/page/gohtml.home_page.xyz` — the shared world and gardener entry page.
- `ui/shared/page/gohtml.board_page.xyz` — the garden map, weather, season replay, mobile scrubber, and sow/water controls.
- `ui/shared/page/gohtml.planting_page.xyz` — individual crop growth, soil moisture, water stress, mulch, and harvest details.
- `data/` — deterministic seed world, players, crops, plots, plantings, plans, and waterings.
- `docs/multiplayer.md` — shared-world and offline behavior.

Farm's named players are shared-game seats, not authenticated accounts. The garden's stored day is the shared
clock, and its seeded weather is repeatable across viewers and rebuilds.
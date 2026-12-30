# Farm

Farm is a shared garden game and CSA succession-garden simulation built from a Grace contract. Its board,
weather, plant growth, and player actions are defined in `contract/`; the custom view is HTML/SVG with CSS,
not a client-side simulation.

## Try it

Install Docker, request a Grace build token at https://buckysoap.xyz/feedback, then build and launch Farm:

```sh
curl -fsSL https://raw.githubusercontent.com/BuckysoapXYZ/grace/v1/try.sh | bash -s farm
```

Open http://localhost:8083. The clock is shared: pause or start it from the board to control its three-second
game-day cadence. To stop the app, run `~/grace/grace launch --down farm`.

## Project map

- `contract/spec.go` — garden records and relationships.
- `contract/workflow.go` — deterministic weather/growth values, routes, and declared game actions.
- `ui/shared/page/` — SVG board and planting pages.
- `data/` — deterministic seed world, players, crops, plots, plantings, and waterings.
- `docs/multiplayer.md` — shared-world and offline behavior.

Farm's named players are shared-game seats, not authenticated accounts. The garden's stored day is the shared
clock, and its seeded weather is repeatable across viewers and rebuilds.
# Shared world and offline behavior

## One garden clock

The saved `World.Day` is the canonical game day. The server advances it on a three-second cadence while the
world is running; browser wall clocks do not advance plants. Weather is derived from the saved world seed and
game day, and plant growth, moisture, and stage are calculated from that shared state and recorded actions.
Two viewers who see the same saved day therefore see the same garden.

## Viewer updates and offline use

Sowing, watering, mulching, and harvesting are normal saved game actions. Connected viewers receive the
committed updates through Grace's existing synchronization path. A browser without a connection can keep using
its local view and may queue supported actions; when it reconnects, the canonical server state wins. If the
local history is too old to reconcile, the browser must reload the current server snapshot rather than continue
from an old garden day.

Sow and water forms include the visible world day, but the contract validates it against the saved world day:
actions more than seven days old or dated in the future are refused. A plot can have only one unharvested batch,
and a harvest records its game day so growth, moisture, stress, and yield remain frozen at harvest time.
Forms also carry the season; an action for an ended season is refused, and only a harvest during its own season
scores for the gardener who sowed the batch.

## Season preview and crew beds

The board's season slider is a local preview: it changes the displayed plant stages, crop progress, weather strip
and chart, but never writes `World.Day` or changes the live scoreboard. The chart shows daily rain, the seeded
seasonal temperature normal and a rolling mean temperature. The 1-, 3-, 7-, 14- and 30-day windows smooth the
temperature curve and report trailing rain totals and growing heat (using a stated 5°C reference base); the
seven-day window corresponds to the rain-memory horizon in the soil moisture equation. Past values are the
deterministic simulation record and future values are a seeded outlook, not external weather observations.

`Plan` rows repeat each season relative to its start day. The current schedule has 31 crew batches across plots
13–24; each is auto-harvested two days after its predicted ripe day when maturity is reached before the season
ends. Those yields score for Garden Crew. The crew beds reject player sowing but can be watered, while plots
1–12 remain available for player batches.

Players in this first version are named seats used to attribute actions, not accounts. Farm does not add
per-player permissions or claim that simultaneous conflicting actions can always be merged without a choice.
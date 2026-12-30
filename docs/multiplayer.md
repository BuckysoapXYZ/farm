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

Players in this first version are named seats used to attribute actions, not accounts. Farm does not add
per-player permissions or claim that simultaneous conflicting actions can always be merged without a choice.
package contract

// Workflow @xyz: value="WorldSeed = first(sort_by(table(World), .WorldID, false)).Seed"
// Workflow @xyz: value="WorldDay = first(sort_by(table(World), .WorldID, false)).Day"
// Workflow @xyz: value="WorldSeason = first(sort_by(table(World), .WorldID, false)).Season"
// Workflow @xyz: value="WorldSeasonEnd = first(sort_by(table(World), .WorldID, false)).SeasonEnd"
// Workflow @xyz: value="FarmGrowth = map(sort_by(table(Planting), .PlantingID, false), (let p = #; let current = p.Season == WorldSeason; let lost = not p.Harvested and not current; let seasonEnd = p.World.SeasonEnd - (WorldSeason - p.Season) * 365; let sown = p.SownDay; let heatSeries = cumsum(map(range(sown, seasonEnd + 1, 1), max(0.0, 13.0 + 10.0 * sin(6.283185307179586 * (float(#) - 80.0) / 365.0) + (noise(WorldSeed, #, 17) - 0.5) * 4.0 - p.Crop.BaseTemperature))); let endDay = p.Harvested ? p.HarvestDay : lost ? sown : min(WorldDay, seasonEnd); ({PlantingID: p.PlantingID, WorldID: p.WorldID, PlotID: p.PlotID, CropID: p.CropID, PlayerID: p.PlayerID, Season: p.Season, SownDay: sown, HarvestDay: p.HarvestDay, EndDay: seasonEnd, ThroughDay: endDay, Heat: endDay >= sown ? first(drop(heatSeries, max(0, endDay - sown))) : 0.0, LeafDay: sown + len(filter(heatSeries, # < p.Crop.GDDToMaturity * 0.25)), FlowerDay: sown + len(filter(heatSeries, # < p.Crop.GDDToMaturity * 0.65)), RipeDay: sown + len(filter(heatSeries, # < p.Crop.GDDToMaturity)), OverripeDay: sown + len(filter(heatSeries, # < p.Crop.GDDToMaturity * 1.15)), SpoilDay: sown + len(filter(heatSeries, # < p.Crop.GDDToMaturity * 1.5)), BaseTemperature: p.Crop.BaseTemperature, GDDToMaturity: p.Crop.GDDToMaturity, WaterNeed: p.Crop.WaterNeed, WaterRetention: p.Plot.WaterRetention, CropName: p.Crop.Name, CropColor: p.Crop.Color, CropGlyph: p.Crop.Glyph, PlayerName: p.Player.Name, Cells: p.TrayCells, Medium: p.TrayMedium, Mulched: p.Mulched, Harvested: p.Harvested, Lost: lost, Planned: false})))"
// Workflow @xyz: value="FarmPlants = map(FarmGrowth, (let g = #; let ratio = g.Heat / max(1.0, g.GDDToMaturity); let progress = clamp(ratio, 0.0, 1.0); let freshness = clamp(1.0 - (ratio - 1.0) * 2.0, 0.0, 1.0); let start = max(g.SownDay, g.ThroughDay - 6); let rain = sum(map(range(start, g.ThroughDay + 1, 1), noise(WorldSeed, #, 41) * 16.0)); let water = sum(filter(table(Watering), .WorldID == g.WorldID and .Season == g.Season and .PlotID == g.PlotID and .Day >= start and .Day <= g.ThroughDay), .Litres); let moisture = clamp(32.0 + (rain + water) * g.WaterRetention - float(max(0, g.ThroughDay - g.SownDay)) * 2.0 + (g.Mulched ? 12.0 : 0.0), 0.0, 100.0); let stress = clamp(g.WaterNeed - moisture, 0.0, 100.0); ({PlantingID: g.PlantingID, WorldID: g.WorldID, PlotID: g.PlotID, CropID: g.CropID, PlayerID: g.PlayerID, Season: g.Season, SownDay: g.SownDay, HarvestDay: g.HarvestDay, EndDay: g.EndDay, LeafDay: g.LeafDay, FlowerDay: g.FlowerDay, RipeDay: g.RipeDay, OverripeDay: g.OverripeDay, SpoilDay: g.SpoilDay, BaseTemperature: g.BaseTemperature, GDDToMaturity: g.GDDToMaturity, CropName: g.CropName, CropColor: g.CropColor, CropGlyph: g.CropGlyph, PlayerName: g.PlayerName, Cells: g.Cells, Medium: g.Medium, Mulched: g.Mulched, Harvested: g.Harvested, Lost: g.Lost, Crew: false, Progress: progress, ProgressPercent: progress * 100.0, FreshnessPercent: freshness * 100.0, Moisture: moisture, Stress: stress, Yield: g.Lost ? 0.0 : float(g.Cells) * progress * freshness * (1.0 - stress / 100.0), Stage: g.Harvested ? 'harvested' : g.Lost ? 'lost' : ratio >= 1.5 ? 'spoiled' : ratio >= 1.15 ? 'overripe' : ratio >= 1.0 ? 'ripe' : ratio >= 0.65 ? 'flower' : ratio >= 0.25 ? 'leaf' : 'seedling'})))"
// Workflow @xyz: value="CrewGrowth = map(sort_by(table(Plan), .PlanID, false), (let p = #; let sown = WorldSeasonEnd - 269 + p.SowOffset; let heatSeries = cumsum(map(range(sown, WorldSeasonEnd + 1, 1), max(0.0, 13.0 + 10.0 * sin(6.283185307179586 * (float(#) - 80.0) / 365.0) + (noise(WorldSeed, #, 17) - 0.5) * 4.0 - p.Crop.BaseTemperature))); let milestones = map([0.25, 0.65, 1.0, 1.15, 1.5], (let threshold = #; sown + len(filter(heatSeries, # < p.Crop.GDDToMaturity * threshold)))); let ripeDay = milestones[2]; let harvested = ripeDay <= WorldSeasonEnd and WorldDay >= min(WorldSeasonEnd, ripeDay + 2); let lost = WorldDay >= WorldSeasonEnd and ripeDay > WorldSeasonEnd; let endDay = harvested ? min(WorldSeasonEnd, ripeDay + 2) : lost ? sown : min(WorldDay, WorldSeasonEnd); ({PlantingID: 0 - p.PlanID, WorldID: first(sort_by(table(World), .WorldID, false)).WorldID, PlotID: p.PlotID, CropID: p.CropID, PlayerID: p.PlayerID, Season: WorldSeason, SownDay: sown, HarvestDay: ripeDay <= WorldSeasonEnd ? min(WorldSeasonEnd, ripeDay + 2) : 0, EndDay: WorldSeasonEnd, ThroughDay: endDay, Heat: endDay >= sown ? first(drop(heatSeries, max(0, endDay - sown))) : 0.0, LeafDay: milestones[0], FlowerDay: milestones[1], RipeDay: ripeDay, OverripeDay: milestones[3], SpoilDay: milestones[4], BaseTemperature: p.Crop.BaseTemperature, GDDToMaturity: p.Crop.GDDToMaturity, WaterNeed: p.Crop.WaterNeed, WaterRetention: p.Plot.WaterRetention, CropName: p.Crop.Name, CropColor: p.Crop.Color, CropGlyph: p.Crop.Glyph, PlayerName: p.Player.Name, Cells: p.TrayCells, Medium: 'crew seed tray', Mulched: true, Harvested: harvested, Lost: lost, Planned: WorldDay < sown})))"
// Workflow @xyz: value="CrewPlants = map(CrewGrowth, (let g = #; let ratio = g.Heat / max(1.0, g.GDDToMaturity); let progress = clamp(ratio, 0.0, 1.0); let freshness = clamp(1.0 - (ratio - 1.0) * 2.0, 0.0, 1.0); let start = max(g.SownDay, g.ThroughDay - 6); let rain = sum(map(range(start, g.ThroughDay + 1, 1), noise(WorldSeed, #, 41) * 16.0)); let water = sum(filter(table(Watering), .Season == WorldSeason and .PlotID == g.PlotID and .Day >= start and .Day <= g.ThroughDay), .Litres); let moisture = clamp(32.0 + (rain + water) * g.WaterRetention - float(max(0, g.ThroughDay - g.SownDay)) * 2.0 + (g.Mulched ? 12.0 : 0.0), 0.0, 100.0); let stress = clamp(g.WaterNeed - moisture, 0.0, 100.0); ({PlantingID: g.PlantingID, WorldID: g.WorldID, PlotID: g.PlotID, CropID: g.CropID, PlayerID: g.PlayerID, Season: g.Season, SownDay: g.SownDay, HarvestDay: g.HarvestDay, EndDay: g.EndDay, LeafDay: g.LeafDay, FlowerDay: g.FlowerDay, RipeDay: g.RipeDay, OverripeDay: g.OverripeDay, SpoilDay: g.SpoilDay, BaseTemperature: g.BaseTemperature, GDDToMaturity: g.GDDToMaturity, CropName: g.CropName, CropColor: g.CropColor, CropGlyph: g.CropGlyph, PlayerName: g.PlayerName, Cells: g.Cells, Medium: g.Medium, Mulched: g.Mulched, Harvested: g.Harvested, Lost: g.Lost, Crew: true, Progress: progress, ProgressPercent: progress * 100.0, FreshnessPercent: freshness * 100.0, Moisture: moisture, Stress: stress, Yield: g.Lost ? 0.0 : float(g.Cells) * progress * freshness * (1.0 - stress / 100.0), Stage: g.Lost ? 'lost' : g.Planned ? 'planned' : g.Harvested ? 'harvested' : ratio >= 1.5 ? 'spoiled' : ratio >= 1.15 ? 'overripe' : ratio >= 1.0 ? 'ripe' : ratio >= 0.65 ? 'flower' : ratio >= 0.25 ? 'leaf' : 'seedling'})))"
type Workflow interface {
	Home() HomePage
}

// HomePage @ui: route="/farm", title="Farm | a shared garden game"
// HomePage @xyz: value="HomeWorld = first(sort_by(table(World), .WorldID, false))"
// HomePage @xyz: value="HomePlayers = sort_by(table(Player), .PlayerID, false)"
type HomePage interface {
	// Garden @ui: label="Enter the garden", icon="flower2", placement="nav"
	Garden(WorldID) BoardPage
	// Join @ui: label="Join this garden", icon="person-plus", action="join", entity="player"
	// Join @xyz: guard="trim(Input.Name) != ''", refuse="400:choose a player name"
	// Join @xyz: create="Player(Name = trim(Input.Name))"
	Join() HomePage
}

// BoardPage @ui: route="/farm/{world_id}", title="Farm | garden board"
// BoardPage @xyz: guard="len(filter(table(World), .WorldID == WorldID)) == 1", refuse="404:garden world not found"
// BoardPage @xyz: value="CurrentWorld = first(filter(table(World), .WorldID == WorldID))"
// BoardPage @xyz: value="GardenPlots = sort_by(table(Plot), .PlotID, false)"
// BoardPage @xyz: value="GardenCrops = sort_by(table(Crop), .CropID, false)"
// BoardPage @xyz: value="GardenPlayers = sort_by(table(Player), .PlayerID, false)"
// BoardPage @xyz: value="GardenPlants = concat(filter(FarmPlants, .Season == WorldSeason), CrewPlants)"
// BoardPage @xyz: value="SeasonDaysLeft = let w = first(filter(table(World), .WorldID == WorldID)); max(0, w.SeasonEnd - w.Day)"
// BoardPage @xyz: value="SeasonOver = let w = first(filter(table(World), .WorldID == WorldID)); w.Day >= w.SeasonEnd"
// BoardPage @xyz: value="SeasonHarvest = sum(filter(GardenPlants, .Harvested), .Yield)"
// BoardPage @xyz: value="SeasonScores = sort_by(map(table(Player), (let pl = #; ({Name: pl.Name, Batches: len(filter(GardenPlants, .Harvested and .PlayerID == pl.PlayerID)), Score: sum(filter(GardenPlants, .Harvested and .PlayerID == pl.PlayerID), .Yield)}))), .Score, true)"
// BoardPage @xyz: value="GardenWeather = map(range(max(1, WorldDay - 6), WorldDay + 1, 1), (let d = #; ({Day: d, Temperature: 13.0 + 10.0 * sin(6.283185307179586 * (float(d) - 80.0) / 365.0) + (noise(WorldSeed, d, 17) - 0.5) * 4.0, Rain: noise(WorldSeed, d, 41) * 16.0})))"
// BoardPage @xyz: value="SeasonStart = CurrentWorld.SeasonEnd - 269"
// BoardPage @xyz: value="SeasonTimeline = map(range(SeasonStart, CurrentWorld.SeasonEnd + 1, 1), (let d = #; ({Day: d, Temperature: 13.0 + 10.0 * sin(6.283185307179586 * (float(d) - 80.0) / 365.0) + (noise(WorldSeed, d, 17) - 0.5) * 4.0, Rain: noise(WorldSeed, d, 41) * 16.0, Normal: 13.0 + 10.0 * sin(6.283185307179586 * (float(d) - 80.0) / 365.0)})))"
// BoardPage @xyz: value="CurrentDate = let w = first(filter(table(World), .WorldID == WorldID)); add_days(w.StartDate, w.Day - 1)"
// BoardPage @xyz: value="GardenDaylight = let w = first(filter(table(World), .WorldID == WorldID)); day_length(w.Latitude, add_days(w.StartDate, w.Day - 1))"
// BoardPage @xyz: value="CurrentTemperature = let w = first(filter(table(World), .WorldID == WorldID)); 13.0 + 10.0 * sin(6.283185307179586 * (float(w.Day) - 80.0) / 365.0) + (noise(WorldSeed, w.Day, 17) - 0.5) * 4.0"
// BoardPage @xyz: value="CurrentRain = let w = first(filter(table(World), .WorldID == WorldID)); noise(WorldSeed, w.Day, 41) * 16.0"
type BoardPage interface {
	World() World
	Home() HomePage
	// NextDay @ui: label="Next day", icon="sunrise", action="tick", placement="row"
	// NextDay @xyz: every="3s"
	// NextDay @xyz: guard="Running", refuse="200:the garden clock is paused"
	// NextDay @xyz: guard="Day < SeasonEnd", refuse="200:the season is over"
	// NextDay @xyz: set="Day = Day + 1"
	NextDay(WorldID) BoardPage
	// Start @ui: label="Start clock", icon="play-circle", action="start", placement="row"
	// Start @xyz: set="Running = true"
	Start(WorldID) BoardPage
	// Pause @ui: label="Pause clock", icon="pause-circle", action="pause", placement="row"
	// Pause @xyz: set="Running = false"
	Pause(WorldID) BoardPage
	// NewSeason @ui: label="Start a new season", icon="arrow-repeat", action="season", placement="row"
	// NewSeason @xyz: guard="Day >= SeasonEnd", refuse="409:the season is still growing"
	// NewSeason @xyz: set="Season = Season + 1; Day = SeasonEnd + 95; SeasonEnd = SeasonEnd + 365; Running = false"
	NewSeason(WorldID) BoardPage
	// Sow @ui: label="Sow a seed-tray batch", icon="seedling", action="sow", entity="planting", placement="row"
	// Sow @xyz: guard="Input.TrayCells >= 1 and Input.TrayCells <= 72", refuse="400:tray batch must contain 1 to 72 cells"
	// Sow @xyz: guard="Input.SownDay >= World.Day - 7 and Input.SownDay <= World.Day", refuse="409:refresh the board before sowing"
	// Sow @xyz: guard="World.Day < World.SeasonEnd", refuse="409:the season is over; start a new season"
	// Sow @xyz: guard="Input.Season == World.Season", refuse="409:refresh the board before sowing"
	// Sow @xyz: guard="exists(Plot) and exists(Crop) and exists(Player)", refuse="400:choose an existing plot, crop, and player"
	// Sow @xyz: guard="len(Plot.Plans) == 0", refuse="409:this bed follows the crew's succession plan"
	// Sow @xyz: guard="len(filter(Plot.Plantings, not .Harvested and .Season == World.Season)) == 0", refuse="409:harvest the existing batch before sowing this plot"
	// Sow @xyz: create="Planting(WorldID = Input.WorldID, Season = Input.Season, PlotID = Input.PlotID, CropID = Input.CropID, PlayerID = Input.PlayerID, SownDay = Input.SownDay, HarvestDay = 0, TrayCells = Input.TrayCells, TrayMedium = Input.TrayMedium, Mulched = false, Harvested = false)"
	Sow(WorldID) BoardPage
	// Water @ui: label="Water this plot", icon="droplet", action="water", entity="watering", placement="row"
	// Water @xyz: guard="Input.Litres > 0.0 and Input.Litres <= 100.0", refuse="400:water must be between 0 and 100 litres"
	// Water @xyz: guard="exists(Plot) and exists(Player)", refuse="400:choose an existing plot and player"
	// Water @xyz: guard="Input.Day >= World.Day - 7 and Input.Day <= World.Day", refuse="409:refresh the board before watering"
	// Water @xyz: guard="Input.Season == World.Season", refuse="409:refresh the board before watering"
	// Water @xyz: create="Watering(WorldID = Input.WorldID, Season = Input.Season, PlotID = Input.PlotID, PlayerID = Input.PlayerID, Day = Input.Day, Litres = Input.Litres)"
	Water(WorldID) BoardPage
	Inspect(PlantingID) PlantingPage
}

// PlantingPage @ui: route="/farm/planting/{planting_id}", title="Farm | planting"
// PlantingPage @xyz: guard="len(filter(table(Planting), .PlantingID == PlantingID)) == 1", refuse="404:planting not found"
// PlantingPage @xyz: value="SelectedPlanting = first(filter(table(Planting), .PlantingID == PlantingID))"
// PlantingPage @xyz: value="SelectedPlant = first(filter(FarmPlants, .PlantingID == PlantingID))"
type PlantingPage interface {
	Planting() Planting
	Home() HomePage
	// Mulch @ui: label="Add mulch", icon="layers", action="mulch", placement="row"
	// Mulch @xyz: guard="not Mulched and not Harvested and Season == World.Season", refuse="200:planting is already mulched, harvested, or out of season"
	// Mulch @xyz: set="Mulched = true"
	Mulch(PlantingID) PlantingPage
	// Harvest @ui: label="Harvest this batch", icon="basket2", action="harvest", placement="row"
	// Harvest @xyz: guard="not Harvested", refuse="409:planting has already been harvested"
	// Harvest @xyz: guard="Season == World.Season", refuse="409:this batch was lost when its season ended"
	// Harvest @xyz: set="Harvested = true; HarvestDay = World.Day"
	Harvest(PlantingID) PlantingPage
}

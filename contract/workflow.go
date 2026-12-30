package contract

// Workflow @xyz: value="WorldSeed = first(sort_by(table(World), .WorldID, false)).Seed"
// Workflow @xyz: value="WorldDay = first(sort_by(table(World), .WorldID, false)).Day"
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
// BoardPage @xyz: value="GardenPlants = map(sort_by(table(Planting), .PlantingID, false), (let p = #; let heat = WorldDay >= p.SownDay ? sum(map(range(p.SownDay, WorldDay + 1, 1), max(0.0, 13.0 + 10.0 * sin(6.283185307179586 * (float(#) - 80.0) / 365.0) + (noise(WorldSeed, #, 17) - 0.5) * 4.0 - p.Crop.BaseTemperature))) : 0.0; let progress = clamp(heat / max(1.0, p.Crop.GDDToMaturity), 0.0, 1.0); let start = max(1, WorldDay - 6); let rain = sum(map(range(start, WorldDay + 1, 1), noise(WorldSeed, #, 41) * 16.0)); let water = sum(filter(table(Watering), .PlotID == p.PlotID and .Day >= start and .Day <= WorldDay), .Litres); let moisture = clamp(32.0 + (rain + water) * p.Plot.WaterRetention - float(WorldDay - p.SownDay) * 2.0 + (p.Mulched ? 12.0 : 0.0), 0.0, 100.0); let stress = clamp(p.Crop.WaterNeed - moisture, 0.0, 100.0); ({PlantingID: p.PlantingID, PlotID: p.PlotID, CropName: p.Crop.Name, CropColor: p.Crop.Color, CropGlyph: p.Crop.Glyph, PlayerName: p.Player.Name, Cells: p.TrayCells, Medium: p.TrayMedium, Mulched: p.Mulched, Harvested: p.Harvested, Progress: progress, ProgressPercent: progress * 100.0, Moisture: moisture, Stress: stress, Yield: float(p.TrayCells) * progress * (1.0 - stress / 100.0), Stage: p.Harvested ? 'harvested' : progress >= 1.0 ? 'ripe' : progress >= 0.65 ? 'flower' : progress >= 0.25 ? 'leaf' : 'seedling'})))"
// BoardPage @xyz: value="GardenWeather = map(range(max(1, WorldDay - 6), WorldDay + 1, 1), (let d = #; ({Day: d, Temperature: 13.0 + 10.0 * sin(6.283185307179586 * (float(d) - 80.0) / 365.0) + (noise(WorldSeed, d, 17) - 0.5) * 4.0, Rain: noise(WorldSeed, d, 41) * 16.0})))"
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
	// NextDay @xyz: set="Day = Day + 1"
	NextDay(WorldID) BoardPage
	// Start @ui: label="Start clock", icon="play-circle", action="start", placement="row"
	// Start @xyz: set="Running = true"
	Start(WorldID) BoardPage
	// Pause @ui: label="Pause clock", icon="pause-circle", action="pause", placement="row"
	// Pause @xyz: set="Running = false"
	Pause(WorldID) BoardPage
	// Sow @ui: label="Sow a seed-tray batch", icon="seedling", action="sow", entity="planting", placement="row"
	// Sow @xyz: guard="Input.TrayCells >= 1 and Input.TrayCells <= 72", refuse="400:tray batch must contain 1 to 72 cells"
	// Sow @xyz: guard="Input.SownDay >= 1", refuse="400:sowing day must be positive"
	// Sow @xyz: guard="exists(Plot) and exists(Crop) and exists(Player)", refuse="400:choose an existing plot, crop, and player"
	// Sow @xyz: create="Planting(PlotID = Input.PlotID, CropID = Input.CropID, PlayerID = Input.PlayerID, SownDay = Input.SownDay, TrayCells = Input.TrayCells, TrayMedium = Input.TrayMedium, Mulched = false, Harvested = false)"
	Sow(WorldID) BoardPage
	// Water @ui: label="Water this plot", icon="droplet", action="water", entity="watering", placement="row"
	// Water @xyz: guard="Input.Litres > 0.0 and Input.Litres <= 100.0", refuse="400:water must be between 0 and 100 litres"
	// Water @xyz: guard="exists(Plot) and exists(Player)", refuse="400:choose an existing plot and player"
	// Water @xyz: create="Watering(PlotID = Input.PlotID, PlayerID = Input.PlayerID, Day = Input.Day, Litres = Input.Litres)"
	Water(WorldID) BoardPage
	Inspect(PlantingID) PlantingPage
}

// PlantingPage @ui: route="/farm/planting/{planting_id}", title="Farm | planting"
// PlantingPage @xyz: guard="len(filter(table(Planting), .PlantingID == PlantingID)) == 1", refuse="404:planting not found"
// PlantingPage @xyz: value="SelectedPlanting = first(filter(table(Planting), .PlantingID == PlantingID))"
// PlantingPage @xyz: value="SelectedProgress = let p = first(filter(table(Planting), .PlantingID == PlantingID)); let heat = WorldDay >= p.SownDay ? sum(map(range(p.SownDay, WorldDay + 1, 1), max(0.0, 13.0 + 10.0 * sin(6.283185307179586 * (float(#) - 80.0) / 365.0) + (noise(WorldSeed, #, 17) - 0.5) * 4.0 - p.Crop.BaseTemperature))) : 0.0; clamp(heat / max(1.0, p.Crop.GDDToMaturity), 0.0, 1.0)"
// PlantingPage @xyz: value="SelectedProgressPercent = let p = first(filter(table(Planting), .PlantingID == PlantingID)); let heat = WorldDay >= p.SownDay ? sum(map(range(p.SownDay, WorldDay + 1, 1), max(0.0, 13.0 + 10.0 * sin(6.283185307179586 * (float(#) - 80.0) / 365.0) + (noise(WorldSeed, #, 17) - 0.5) * 4.0 - p.Crop.BaseTemperature))) : 0.0; clamp(heat / max(1.0, p.Crop.GDDToMaturity), 0.0, 1.0) * 100.0"
// PlantingPage @xyz: value="SelectedMoisture = let p = first(filter(table(Planting), .PlantingID == PlantingID)); let start = max(1, WorldDay - 6); let rain = sum(map(range(start, WorldDay + 1, 1), noise(WorldSeed, #, 41) * 16.0)); let water = sum(filter(table(Watering), .PlotID == p.PlotID and .Day >= start and .Day <= WorldDay), .Litres); clamp(32.0 + (rain + water) * p.Plot.WaterRetention - float(WorldDay - p.SownDay) * 2.0 + (p.Mulched ? 12.0 : 0.0), 0.0, 100.0)"
// PlantingPage @xyz: value="SelectedStress = let p = first(filter(table(Planting), .PlantingID == PlantingID)); let start = max(1, WorldDay - 6); let rain = sum(map(range(start, WorldDay + 1, 1), noise(WorldSeed, #, 41) * 16.0)); let water = sum(filter(table(Watering), .PlotID == p.PlotID and .Day >= start and .Day <= WorldDay), .Litres); clamp(p.Crop.WaterNeed - clamp(32.0 + (rain + water) * p.Plot.WaterRetention - float(WorldDay - p.SownDay) * 2.0 + (p.Mulched ? 12.0 : 0.0), 0.0, 100.0), 0.0, 100.0)"
type PlantingPage interface {
	Planting() Planting
	Home() HomePage
	// Mulch @ui: label="Add mulch", icon="layers", action="mulch", placement="row"
	// Mulch @xyz: guard="not Mulched and not Harvested", refuse="200:planting is already mulched or harvested"
	// Mulch @xyz: set="Mulched = true"
	Mulch(PlantingID) PlantingPage
	// Harvest @ui: label="Harvest this batch", icon="basket2", action="harvest", placement="row"
	// Harvest @xyz: guard="not Harvested", refuse="409:planting has already been harvested"
	// Harvest @xyz: set="Harvested = true"
	Harvest(PlantingID) PlantingPage
}
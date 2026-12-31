package contract

import "time"

type LastUpdate time.Time
type WorldID int32
type Day int32
type Season int32
type Seed int32
type Latitude float64
type SecondsPerDay int16
type PlayerID int32
type PlanID int32
type Name string
type PlotID int32
type PlotRow int16
type PlotColumn int16
type SoilType string
type SunHours float64
type WaterRetention float64
type CropID int32
type BaseTemperature float64
type GDDToMaturity float64
type WaterNeed float64
type Color string
type Glyph string
type PlantingID int32
type TrayCells int16
type TrayMedium string
type Mulched bool
type Harvested bool
type WateringID int32
type Litres float64

type Spec interface {
	// World @ui: sidebar_icon="sun"
	World() World
	// Player @ui: sidebar_icon="people"
	Player() Player
	// Plot @ui: sidebar_icon="grid-3x3-gap"
	Plot() Plot
	// Crop @ui: sidebar_icon="flower1"
	Crop() Crop
	// Planting @ui: sidebar_icon="flower2"
	Planting() Planting
	// Watering @ui: sidebar_icon="droplet"
	Watering() Watering
	// Plan @ui: sidebar_icon="calendar3"
	Plan() Plan
}

type World interface {
	// WorldID @ui: column_name="ID"
	WorldID() WorldID
	Season() Season
	Day() Day
	SeasonEnd() Day
	Running() bool
	Seed() Seed
	Latitude() Latitude
	StartDate() time.Time
	SecondsPerDay() SecondsPerDay
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
}

type Player interface {
	// PlayerID @ui: column_name="ID"
	PlayerID() PlayerID
	Name() Name
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
}

type Plot interface {
	// PlotID @ui: column_name="ID"
	PlotID() PlotID
	Row() PlotRow
	Column() PlotColumn
	SoilType() SoilType
	SunHours() SunHours
	WaterRetention() WaterRetention
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
	Plantings(target Planting, via Planting) []Planting
	Plans(target Plan, via Plan) []Plan
}

type Crop interface {
	// CropID @ui: column_name="ID"
	CropID() CropID
	Name() Name
	BaseTemperature() BaseTemperature
	GDDToMaturity() GDDToMaturity
	WaterNeed() WaterNeed
	Color() Color
	Glyph() Glyph
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
}

type Planting interface {
	// PlantingID @ui: column_name="ID"
	PlantingID() PlantingID
	WorldID() WorldID
	Season() Season
	PlotID() PlotID
	CropID() CropID
	PlayerID() PlayerID
	SownDay() Day
	HarvestDay() Day
	TrayCells() TrayCells
	TrayMedium() TrayMedium
	Mulched() Mulched
	Harvested() Harvested
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
	Plot(target Plot) Plot
	Crop(target Crop) Crop
	Player(target Player) Player
	World(target World) World
}

type Watering interface {
	// WateringID @ui: column_name="ID"
	WateringID() WateringID
	WorldID() WorldID
	Season() Season
	PlotID() PlotID
	PlayerID() PlayerID
	Day() Day
	Litres() Litres
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
	Plot(target Plot) Plot
	Player(target Player) Player
	World(target World) World
}

type Plan interface {
	// PlanID @ui: column_name="ID"
	PlanID() PlanID
	PlotID() PlotID
	CropID() CropID
	PlayerID() PlayerID
	SowOffset() Day
	TrayCells() TrayCells
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
	Plot(target Plot) Plot
	Crop(target Crop) Crop
	Player(target Player) Player
}
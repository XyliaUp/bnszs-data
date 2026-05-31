package game

import (
	"bnszs-data/models"
)

// Zoneenv2place 模型
type Zoneenv2place struct {
	models.Record
	Alias                                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RegionPoint                          []models.Vector32 `bns:"region-point;repeat:4;min:-2147483647;default:0,0,0" json:"region-point" xml:"region-point,attr"`
	Height                               models.Distance `bns:"height;min:-32768;max:32767;default:0" json:"height" xml:"height,attr"`
	ActionPoint                          models.Vector32 `bns:"action-point;required:true;min:-2147483647" json:"action-point" xml:"action-point,attr"`
	ActionRadius                         models.Distance `bns:"action-radius;required:true;min:-32768;max:32767" json:"action-radius" xml:"action-radius,attr"`
	UseManipulationPoint                 bool `bns:"use-manipulation-point;required:true;max:0" json:"use-manipulation-point" xml:"use-manipulation-point,attr"`
	ManipulationPoint                    models.Vector32 `bns:"manipulation-point;required:true;min:-2147483647" json:"manipulation-point" xml:"manipulation-point,attr"`
	ManipulationRadius                   models.Distance `bns:"manipulation-radius;required:true;min:-32768;max:32767" json:"manipulation-radius" xml:"manipulation-radius,attr"`
	ManipulationHeightUpper              models.Distance `bns:"manipulation-height-upper;required:true;min:-32768;max:32767" json:"manipulation-height-upper" xml:"manipulation-height-upper,attr"`
	ManipulationHeightLower              models.Distance `bns:"manipulation-height-lower;required:true;min:-32768;max:32767" json:"manipulation-height-lower" xml:"manipulation-height-lower,attr"`
	EnvActorname                         string `bns:"env-actorname;max:70" json:"env-actorname" xml:"env-actorname,attr"`
	SpawnEnv                             bool `bns:"spawn-env;max:0;default:n" json:"spawn-env" xml:"spawn-env,attr"`
	Zoneenv2placeButton                  Zoneenv2placeButton `bns:"button" json:"button" xml:"button"`
	Zoneenv2placeChest                   Zoneenv2placeChest `bns:"chest" json:"chest" xml:"chest"`
	Zoneenv2placePot                     Zoneenv2placePot `bns:"pot" json:"pot" xml:"pot"`
	Zoneenv2placeGate                    Zoneenv2placeGate `bns:"gate" json:"gate" xml:"gate"`
	Zoneenv2placeWall                    Zoneenv2placeWall `bns:"wall" json:"wall" xml:"wall"`
	Zoneenv2placeRefiner                 Zoneenv2placeRefiner `bns:"refiner" json:"refiner" xml:"refiner"`
	Zoneenv2placeControlPoint            Zoneenv2placeControlPoint `bns:"control-point" json:"control-point" xml:"control-point"`
	Zoneenv2placePortal                  Zoneenv2placePortal `bns:"portal" json:"portal" xml:"portal"`
	Zoneenv2placeFootSwitch              Zoneenv2placeFootSwitch `bns:"foot-switch" json:"foot-switch" xml:"foot-switch"`
	Zoneenv2placeEffectRegion            Zoneenv2placeEffectRegion `bns:"effect-region" json:"effect-region" xml:"effect-region"`
	Zoneenv2placeAirdash                 Zoneenv2placeAirdash `bns:"airdash" json:"airdash" xml:"airdash"`
	Zoneenv2placeAirdashLeave            Zoneenv2placeAirdashLeave `bns:"airdash-leave" json:"airdash-leave" xml:"airdash-leave"`
	Zoneenv2placeOceanicRegion           Zoneenv2placeOceanicRegion `bns:"oceanic-region" json:"oceanic-region" xml:"oceanic-region"`
	Zoneenv2placeFallDeath               Zoneenv2placeFallDeath `bns:"fall-death" json:"fall-death" xml:"fall-death"`
	Zoneenv2placeMultipleLoop            Zoneenv2placeMultipleLoop `bns:"multiple-loop" json:"multiple-loop" xml:"multiple-loop"`
	Zoneenv2placeDeck                    Zoneenv2placeDeck `bns:"deck" json:"deck" xml:"deck"`
	Zoneenv2placeFishingPoint            Zoneenv2placeFishingPoint `bns:"fishing-point" json:"fishing-point" xml:"fishing-point"`
	Zoneenv2placeAttractionPopup         Zoneenv2placeAttractionPopup `bns:"attraction-popup" json:"attraction-popup" xml:"attraction-popup"`
	Zoneenv2placeEnterArenaDungeonlobby  Zoneenv2placeEnterArenaDungeonlobby `bns:"enter-arena-dungeonlobby" json:"enter-arena-dungeonlobby" xml:"enter-arena-dungeonlobby"`
	Zoneenv2placeBoard                   Zoneenv2placeBoard `bns:"board" json:"board" xml:"board"`
}

// 指定表名
func (Zoneenv2place) TableName() string {
	return "Zoneenv2placeData.xml"
}

// 指定版本
func (Zoneenv2place) TableVersion() string {
	return "1.0"
}


// Zoneenv2placeButton 子结构
type Zoneenv2placeButton struct {
}

// Zoneenv2placeChest 子结构
type Zoneenv2placeChest struct {
}

// Zoneenv2placePot 子结构
type Zoneenv2placePot struct {
}

// Zoneenv2placeGate 子结构
type Zoneenv2placeGate struct {
}

// Zoneenv2placeWall 子结构
type Zoneenv2placeWall struct {
}

// Zoneenv2placeRefiner 子结构
type Zoneenv2placeRefiner struct {
}

// Zoneenv2placeControlPoint 子结构
type Zoneenv2placeControlPoint struct {
}

// Zoneenv2placePortal 子结构
type Zoneenv2placePortal struct {
}

// Zoneenv2placeFootSwitch 子结构
type Zoneenv2placeFootSwitch struct {
}

// Zoneenv2placeEffectRegion 子结构
type Zoneenv2placeEffectRegion struct {
}

// Zoneenv2placeAirdash 子结构
type Zoneenv2placeAirdash struct {
	Duration      string `bns:"duration;min:-2147483647;default:0" json:"duration" xml:"duration,attr"`
	EndPos        models.Vector32 `bns:"end-pos;required:true;min:-2147483647" json:"end-pos" xml:"end-pos,attr"`
	SummonEndPos  models.Vector32 `bns:"summon-end-pos;min:-2147483647;default:0,0,0" json:"summon-end-pos" xml:"summon-end-pos,attr"`
}

// Zoneenv2placeAirdashLeave 子结构
type Zoneenv2placeAirdashLeave struct {
}

// Zoneenv2placeOceanicRegion 子结构
type Zoneenv2placeOceanicRegion struct {
}

// Zoneenv2placeFallDeath 子结构
type Zoneenv2placeFallDeath struct {
}

// Zoneenv2placeMultipleLoop 子结构
type Zoneenv2placeMultipleLoop struct {
}

// Zoneenv2placeDeck 子结构
type Zoneenv2placeDeck struct {
}

// Zoneenv2placeFishingPoint 子结构
type Zoneenv2placeFishingPoint struct {
}

// Zoneenv2placeAttractionPopup 子结构
type Zoneenv2placeAttractionPopup struct {
}

// Zoneenv2placeEnterArenaDungeonlobby 子结构
type Zoneenv2placeEnterArenaDungeonlobby struct {
}

// Zoneenv2placeBoard 子结构
type Zoneenv2placeBoard struct {
}

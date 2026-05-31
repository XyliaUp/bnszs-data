package game

import (
	"bnszs-data/models"
)

// Zone 模型
type Zone struct {
	models.Record
	Id                                        int32 `bns:"id;key:true;required:true;min:-2147483647;max:30000" json:"id" xml:"id,attr"`
	Alias                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DeprecatedZone                            bool `bns:"deprecated-zone;max:0;default:n" json:"deprecated-zone" xml:"deprecated-zone,attr"`
	TransferPcspawnByDeprecated               string `bns:"transfer-pcspawn-by-deprecated;max:0" json:"transfer-pcspawn-by-deprecated" xml:"transfer-pcspawn-by-deprecated,attr"`
	ChatChannel                               string `bns:"chat-channel;max:0" json:"chat-channel" xml:"chat-channel,attr"`
	ZoneType2                                 ZoneZoneType2 `bns:"zone-type2;required:true;max:0" json:"zone-type2" xml:"zone-type2,attr"`
	Attraction                                string `bns:"attraction;max:0" json:"attraction" xml:"attraction,attr"`
	District                                  string `bns:"district;max:0" json:"district" xml:"district,attr"`
	SectorXmin                                int16 `bns:"sector-xmin;required:true;min:-32000;max:31999" json:"sector-xmin" xml:"sector-xmin,attr"`
	SectorXmax                                int16 `bns:"sector-xmax;required:true;min:-32000;max:31999" json:"sector-xmax" xml:"sector-xmax,attr"`
	SectorYmin                                int16 `bns:"sector-ymin;required:true;min:-32000;max:31999" json:"sector-ymin" xml:"sector-ymin,attr"`
	SectorYmax                                int16 `bns:"sector-ymax;required:true;min:-32000;max:31999" json:"sector-ymax" xml:"sector-ymax,attr"`
	PcMax                                     int16 `bns:"pc-max;min:50;max:1500" json:"pc-max" xml:"pc-max,attr"`
	PcMaxByMainFaction                        int16 `bns:"pc-max-by-main-faction;max:1500;default:0" json:"pc-max-by-main-faction" xml:"pc-max-by-main-faction,attr"`
	RecommendPcCount                          int16 `bns:"recommend-pc-count;required:true;min:24;max:1000" json:"recommend-pc-count" xml:"recommend-pc-count,attr"`
	NpcMax                                    int16 `bns:"npc-max;max:1400;default:64" json:"npc-max" xml:"npc-max,attr"`
	SightCube                                 bool `bns:"sight-cube;max:0;default:y" json:"sight-cube" xml:"sight-cube,attr"`
	Terrain                                   int16 `bns:"terrain;required:true;min:-32768;max:32767" json:"terrain" xml:"terrain,attr"`
	Region                                    int16 `bns:"region;required:true;min:-32768;max:32767" json:"region" xml:"region,attr"`
	Respawn                                   string `bns:"respawn;max:0" json:"respawn" xml:"respawn,attr"`
	RespawnByActivatedFactionRequiredFaction  []string `bns:"respawn-by-activated-faction-required-faction;repeat:2;max:0" json:"respawn-by-activated-faction-required-faction" xml:"respawn-by-activated-faction-required-faction,attr"`
	RespawnByActivatedFaction                 []string `bns:"respawn-by-activated-faction;repeat:2;max:0" json:"respawn-by-activated-faction" xml:"respawn-by-activated-faction,attr"`
	Basecamp                                  string `bns:"basecamp;max:0" json:"basecamp" xml:"basecamp,attr"`
	Description2                              string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	KismetName                                string `bns:"kismet-name;max:50" json:"kismet-name" xml:"kismet-name,attr"`
	EnterKismetName                           string `bns:"enter-kismet-name;max:50" json:"enter-kismet-name" xml:"enter-kismet-name,attr"`
	LeaveKismetName                           string `bns:"leave-kismet-name;max:50" json:"leave-kismet-name" xml:"leave-kismet-name,attr"`
	Aiid                                      string `bns:"aiid;max:50" json:"aiid" xml:"aiid,attr"`
	ReentrancePcspawn                         string `bns:"reentrance-pcspawn;max:0" json:"reentrance-pcspawn" xml:"reentrance-pcspawn,attr"`
	ReentrancePcspawnInArena                  string `bns:"reentrance-pcspawn-in-arena;max:0" json:"reentrance-pcspawn-in-arena" xml:"reentrance-pcspawn-in-arena,attr"`
	SealedDungeonReentrancePcspawnInArena     string `bns:"sealed-dungeon-reentrance-pcspawn-in-arena;max:0" json:"sealed-dungeon-reentrance-pcspawn-in-arena" xml:"sealed-dungeon-reentrance-pcspawn-in-arena,attr"`
	UseZoneExit                               bool `bns:"use-zone-exit;max:0;default:n" json:"use-zone-exit" xml:"use-zone-exit,attr"`
	Map                                       string `bns:"map;max:0" json:"map" xml:"map,attr"`
	Area                                      string `bns:"area;max:0" json:"area" xml:"area,attr"`
	EffectLinkType                            ZoneEffectLinkType `bns:"effect-link-type;max:0;default:effect-persistant" json:"effect-link-type" xml:"effect-link-type,attr"`
	Tutorial                                  bool `bns:"tutorial;max:0;default:n" json:"tutorial" xml:"tutorial,attr"`
	SharableCombatmode                        bool `bns:"sharable-combatmode;max:0;default:n" json:"sharable-combatmode" xml:"sharable-combatmode,attr"`
	UsePerfmon                                bool `bns:"use-perfmon;max:0;default:n" json:"use-perfmon" xml:"use-perfmon,attr"`
	RechargeExpBoost                          bool `bns:"recharge-exp-boost;max:0;default:n" json:"recharge-exp-boost" xml:"recharge-exp-boost,attr"`
	AvailableSextetParty                      bool `bns:"available-sextet-party;max:0;default:n" json:"available-sextet-party" xml:"available-sextet-party,attr"`
	WriteEquipinfoLog                         bool `bns:"write-equipinfo-log;max:0;default:n" json:"write-equipinfo-log" xml:"write-equipinfo-log,attr"`
	PhaseQuestCount                           int8 `bns:"phase-quest-count;min:-128;max:127;default:0" json:"phase-quest-count" xml:"phase-quest-count,attr"`
	PhaseQuest                                []string `bns:"phase-quest;repeat:40;max:0;default:0" json:"phase-quest" xml:"phase-quest,attr"`
	PhaseId                                   []int8 `bns:"phase-id;repeat:40;min:-128;max:127;default:0" json:"phase-id" xml:"phase-id,attr"`
	PhaseZone                                 []string `bns:"phase-zone;repeat:17;max:0" json:"phase-zone" xml:"phase-zone,attr"`
	PhaseZoneDisableInArena                   []bool `bns:"phase-zone-disable-in-arena;repeat:17;max:0;default:n" json:"phase-zone-disable-in-arena" xml:"phase-zone-disable-in-arena,attr"`
	DefaultPhaseZone                          bool `bns:"default-phase-zone;max:0;default:y" json:"default-phase-zone" xml:"default-phase-zone,attr"`
	PhaseMainZone                             string `bns:"phase-main-zone;max:0" json:"phase-main-zone" xml:"phase-main-zone,attr"`
	DefaultPhasePcSpawnId                     int16 `bns:"default-phase-pc-spawn-id;min:-32768;max:32767;default:0" json:"default-phase-pc-spawn-id" xml:"default-phase-pc-spawn-id,attr"`
	DungeonStep                               int8 `bns:"dungeon-step;max:16;default:0" json:"dungeon-step" xml:"dungeon-step,attr"`
	IsArenaEntrance                           bool `bns:"is-arena-entrance;max:0;default:n" json:"is-arena-entrance" xml:"is-arena-entrance,attr"`
	EnableGhostMode                           ZoneEnableGhostMode `bns:"enable-ghost-mode;max:0;default:none" json:"enable-ghost-mode" xml:"enable-ghost-mode,attr"`
	AvailableInfieldContents                  bool `bns:"available-infield-contents;max:0;default:n" json:"available-infield-contents" xml:"available-infield-contents,attr"`
}

// 指定表名
func (Zone) TableName() string {
	return "ZoneData.xml"
}

// 指定版本
func (Zone) TableVersion() string {
	return "9.1"
}


// ZoneZoneType2 枚举类型定义
type ZoneZoneType2 string

const (
	ZoneZoneType2_NONE ZoneZoneType2 = "none"
	ZoneZoneType2_PERSISTENT ZoneZoneType2 = "persistent"
	ZoneZoneType2_SINGLE ZoneZoneType2 = "single"
	ZoneZoneType2_INSTANT ZoneZoneType2 = "instant"
)

func (t *ZoneZoneType2) UnmarshalText(text []byte) error {
	*t = ZoneZoneType2(string(text))
	return nil
}


// ZoneEffectLinkType 枚举类型定义
type ZoneEffectLinkType string

const (
	ZoneEffectLinkType_EFFECT_PERSISTANT ZoneEffectLinkType = "effect-persistant"
	ZoneEffectLinkType_EFFECT_SINGLE ZoneEffectLinkType = "effect-single"
	ZoneEffectLinkType_EFFECT_INSTANT ZoneEffectLinkType = "effect-instant"
	ZoneEffectLinkType_EFFECT_CONFLICTAREA ZoneEffectLinkType = "effect-conflictarea"
	ZoneEffectLinkType_EFFECT_DUNGEON_WAYIN ZoneEffectLinkType = "effect-dungeon-wayin"
	ZoneEffectLinkType_EFFECT_DUNGEON ZoneEffectLinkType = "effect-dungeon"
	ZoneEffectLinkType_EFFECT_BLOCKED ZoneEffectLinkType = "effect-blocked"
	ZoneEffectLinkType_EFFECT_SINGLE_NORMAL ZoneEffectLinkType = "effect-single-normal"
	ZoneEffectLinkType_EFFECT_SINGLE_HIGHER ZoneEffectLinkType = "effect-single-higher"
	ZoneEffectLinkType_EFFECT_SINGLE_VERYHIGHER ZoneEffectLinkType = "effect-single-veryhigher"
	ZoneEffectLinkType_EFFECT_SINGLE_HERO ZoneEffectLinkType = "effect-single-hero"
	ZoneEffectLinkType_EFFECT_INSTANT_NORMAL ZoneEffectLinkType = "effect-instant-normal"
	ZoneEffectLinkType_EFFECT_INSTANT_HIGHER ZoneEffectLinkType = "effect-instant-higher"
	ZoneEffectLinkType_EFFECT_INSTANT_VERYHIGHER ZoneEffectLinkType = "effect-instant-veryhigher"
	ZoneEffectLinkType_EFFECT_RAID_DUNGEON ZoneEffectLinkType = "effect-raid-dungeon"
)

func (t *ZoneEffectLinkType) UnmarshalText(text []byte) error {
	*t = ZoneEffectLinkType(string(text))
	return nil
}


// ZoneEnableGhostMode 枚举类型定义
type ZoneEnableGhostMode string

const (
	ZoneEnableGhostMode_NONE ZoneEnableGhostMode = "none"
	ZoneEnableGhostMode_BASIC ZoneEnableGhostMode = "basic"
	ZoneEnableGhostMode_PHASE ZoneEnableGhostMode = "phase"
)

func (t *ZoneEnableGhostMode) UnmarshalText(text []byte) error {
	*t = ZoneEnableGhostMode(string(text))
	return nil
}


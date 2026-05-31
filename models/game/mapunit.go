package game

import (
	"bnszs-data/models"
)

// Mapunit 模型
type Mapunit struct {
	models.Record
	Id                                 int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias                              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Mapid                              int16 `bns:"mapid;required:true;min:-32768;max:32767" json:"mapid" xml:"mapid,attr"`
	ZoneId                             int32 `bns:"zone-id;min:-2147483647;default:0" json:"zone-id" xml:"zone-id,attr"`
	IsPhasingUnit                      bool `bns:"is-phasing-unit;max:0;default:n" json:"is-phasing-unit" xml:"is-phasing-unit,attr"`
	PositionX                          float32 `bns:"position-x;max:0;default:0" json:"position-x" xml:"position-x,attr"`
	PositionY                          float32 `bns:"position-y;max:0;default:0" json:"position-y" xml:"position-y,attr"`
	PositionZ                          float32 `bns:"position-z;max:0;default:0" json:"position-z" xml:"position-z,attr"`
	Category                           MapunitCategory `bns:"category;max:0;default:none" json:"category" xml:"category,attr"`
	MapDepth                           MapunitMapDepth `bns:"map-depth;max:0;default:1" json:"map-depth" xml:"map-depth,attr"`
	ArenaDungeonMapDepth               MapunitArenaDungeonMapDepth `bns:"arena-dungeon-map-depth;max:0;default:1" json:"arena-dungeon-map-depth" xml:"arena-dungeon-map-depth,attr"`
	Zoom                               bool `bns:"zoom;max:0;default:n" json:"zoom" xml:"zoom,attr"`
	Rotate                             bool `bns:"rotate;max:0;default:n" json:"rotate" xml:"rotate,attr"`
	Click                              bool `bns:"click;max:0;default:n" json:"click" xml:"click,attr"`
	Front                              bool `bns:"front;max:0;default:n" json:"front" xml:"front,attr"`
	ShowTooltip                        bool `bns:"show-tooltip;max:0;default:y" json:"show-tooltip" xml:"show-tooltip,attr"`
	Name2                              string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Opacity                            int16 `bns:"opacity;min:-32768;max:32767;default:0" json:"opacity" xml:"opacity,attr"`
	SizeX                              int16 `bns:"size-x;min:-32768;max:32767;default:0" json:"size-x" xml:"size-x,attr"`
	SizeY                              int16 `bns:"size-y;min:-32768;max:32767;default:0" json:"size-y" xml:"size-y,attr"`
	OufofsightSizeX                    int16 `bns:"oufofsight-size-x;min:-32768;max:32767;default:0" json:"oufofsight-size-x" xml:"oufofsight-size-x,attr"`
	OufofsightSizeY                    int16 `bns:"oufofsight-size-y;min:-32768;max:32767;default:0" json:"oufofsight-size-y" xml:"oufofsight-size-y,attr"`
	Imageset                           string `bns:"imageset;max:256" json:"imageset" xml:"imageset,attr"`
	OverImageset                       string `bns:"over-imageset;max:256" json:"over-imageset" xml:"over-imageset,attr"`
	PressedImageset                    string `bns:"pressed-imageset;max:256" json:"pressed-imageset" xml:"pressed-imageset,attr"`
	OutofsightImageset                 string `bns:"outofsight-imageset;max:256" json:"outofsight-imageset" xml:"outofsight-imageset,attr"`
	OutofsightOverImageset             string `bns:"outofsight-over-imageset;max:256" json:"outofsight-over-imageset" xml:"outofsight-over-imageset,attr"`
	OutofsightPressedImageset          string `bns:"outofsight-pressed-imageset;max:256" json:"outofsight-pressed-imageset" xml:"outofsight-pressed-imageset,attr"`
	CenterPosX                         float32 `bns:"center-pos-x;max:0;default:-1.0" json:"center-pos-x" xml:"center-pos-x,attr"`
	CenterPosY                         float32 `bns:"center-pos-y;max:0;default:-1.0" json:"center-pos-y" xml:"center-pos-y,attr"`
	MapunitStatic                      MapunitStatic `bns:"static" json:"static" xml:"static"`
	MapunitQuest                       MapunitQuest `bns:"quest" json:"quest" xml:"quest"`
	MapunitLink                        MapunitLink `bns:"link" json:"link" xml:"link"`
	MapunitNpc                         MapunitNpc `bns:"npc" json:"npc" xml:"npc"`
	MapunitBoss                        MapunitBoss `bns:"boss" json:"boss" xml:"boss"`
	MapunitAirdash                     MapunitAirdash `bns:"airdash" json:"airdash" xml:"airdash"`
	MapunitEnv                         MapunitEnv `bns:"env" json:"env" xml:"env"`
	MapunitAttraction                  MapunitAttraction `bns:"attraction" json:"attraction" xml:"attraction"`
	MapunitNpcGroup                    MapunitNpcGroup `bns:"npc-group" json:"npc-group" xml:"npc-group"`
	MapunitGuildBattleFieldPortal      MapunitGuildBattleFieldPortal `bns:"guild-battle-field-portal" json:"guild-battle-field-portal" xml:"guild-battle-field-portal"`
	MapunitPartyBattleStartpointAlpha  MapunitPartyBattleStartpointAlpha `bns:"party-battle-startpoint-alpha" json:"party-battle-startpoint-alpha" xml:"party-battle-startpoint-alpha"`
	MapunitPartyBattleStartpointBeta   MapunitPartyBattleStartpointBeta `bns:"party-battle-startpoint-beta" json:"party-battle-startpoint-beta" xml:"party-battle-startpoint-beta"`
	MapunitFishingField                MapunitFishingField `bns:"fishing-field" json:"fishing-field" xml:"fishing-field"`
}

// 指定表名
func (Mapunit) TableName() string {
	return "MapunitData.xml"
}

// 指定版本
func (Mapunit) TableVersion() string {
	return "1.81"
}


// MapunitCategory 枚举类型定义
type MapunitCategory string

const (
	MapunitCategory_NONE MapunitCategory = "none"
	MapunitCategory_PLAYER MapunitCategory = "player"
	MapunitCategory_PARTY MapunitCategory = "party"
	MapunitCategory_TEAM MapunitCategory = "team"
	MapunitCategory_GUILD MapunitCategory = "guild"
	MapunitCategory_FRIEND MapunitCategory = "friend"
	MapunitCategory_REVENGE_ENEMY MapunitCategory = "revenge-enemy"
	MapunitCategory_FACTION MapunitCategory = "faction"
	MapunitCategory_DUEL_ENEMY MapunitCategory = "duel-enemy"
	MapunitCategory_QUEST MapunitCategory = "quest"
	MapunitCategory_NPC MapunitCategory = "npc"
	MapunitCategory_ENV MapunitCategory = "env"
	MapunitCategory_TELEPORT MapunitCategory = "teleport"
	MapunitCategory_AIRDASH MapunitCategory = "airdash"
	MapunitCategory_LINK MapunitCategory = "link"
	MapunitCategory_CONVOY MapunitCategory = "convoy"
	MapunitCategory_SPAWNED_ENV MapunitCategory = "spawned-env"
	MapunitCategory_STATIC MapunitCategory = "static"
	MapunitCategory_AUCTION MapunitCategory = "auction"
	MapunitCategory_STORE MapunitCategory = "store"
	MapunitCategory_CAMP MapunitCategory = "camp"
	MapunitCategory_PARTY_CAMP MapunitCategory = "party-camp"
	MapunitCategory_ROULETTE MapunitCategory = "roulette"
	MapunitCategory_FIELD_BOSS MapunitCategory = "field-boss"
	MapunitCategory_GATHER MapunitCategory = "gather"
	MapunitCategory_CRAFT MapunitCategory = "craft"
	MapunitCategory_GATHER_ENV MapunitCategory = "gather-env"
	MapunitCategory_HEART MapunitCategory = "heart"
	MapunitCategory_ENTER_ARENA MapunitCategory = "enter-arena"
	MapunitCategory_WEAPON_BOX MapunitCategory = "weapon-box"
	MapunitCategory_REFINER MapunitCategory = "refiner"
	MapunitCategory_DUNGEON_3 MapunitCategory = "dungeon-3"
	MapunitCategory_DUNGEON_4 MapunitCategory = "dungeon-4"
	MapunitCategory_DUNGEON_5 MapunitCategory = "dungeon-5"
	MapunitCategory_RAID_DUNGEON MapunitCategory = "raid-dungeon"
	MapunitCategory_CLASSIC_FIELD MapunitCategory = "classic-field"
	MapunitCategory_FACTION_BATTLE_FIELD MapunitCategory = "faction-battle-field"
	MapunitCategory_GUILD_BATTLE_FIELD MapunitCategory = "guild-battle-field"
	MapunitCategory_PARTY_BATTLE_STARTPOINT MapunitCategory = "party-battle-startpoint"
	MapunitCategory_PARTY_BATTLE_ENEMY MapunitCategory = "party-battle-enemy"
	MapunitCategory_FISHING_FIELD MapunitCategory = "fishing-field"
	MapunitCategory_EXPEDITION_ENV MapunitCategory = "expedition-env"
	MapunitCategory_WANDERING_NPC MapunitCategory = "wandering-npc"
)

func (t *MapunitCategory) UnmarshalText(text []byte) error {
	*t = MapunitCategory(string(text))
	return nil
}


// MapunitMapDepth 枚举类型定义
type MapunitMapDepth string

const (
	MapunitMapDepth_1 MapunitMapDepth = "1"
	MapunitMapDepth_2 MapunitMapDepth = "2"
	MapunitMapDepth_3 MapunitMapDepth = "3"
	MapunitMapDepth_4 MapunitMapDepth = "4"
	MapunitMapDepth_5 MapunitMapDepth = "5"
)

func (t *MapunitMapDepth) UnmarshalText(text []byte) error {
	*t = MapunitMapDepth(string(text))
	return nil
}


// MapunitArenaDungeonMapDepth 枚举类型定义
type MapunitArenaDungeonMapDepth string

const (
	MapunitArenaDungeonMapDepth_1 MapunitArenaDungeonMapDepth = "1"
	MapunitArenaDungeonMapDepth_2 MapunitArenaDungeonMapDepth = "2"
	MapunitArenaDungeonMapDepth_3 MapunitArenaDungeonMapDepth = "3"
	MapunitArenaDungeonMapDepth_4 MapunitArenaDungeonMapDepth = "4"
	MapunitArenaDungeonMapDepth_5 MapunitArenaDungeonMapDepth = "5"
)

func (t *MapunitArenaDungeonMapDepth) UnmarshalText(text []byte) error {
	*t = MapunitArenaDungeonMapDepth(string(text))
	return nil
}


// MapunitStatic 子结构
type MapunitStatic struct {
}

// MapunitQuest 子结构
type MapunitQuest struct {
	IgnoreQuestMapLocation                     bool `bns:"ignore-quest-map-location;max:0;default:n" json:"ignore-quest-map-location" xml:"ignore-quest-map-location,attr"`
	ForceQuestIndicatorMapDepth                MapunitQuestForceQuestIndicatorMapDepth `bns:"force-quest-indicator-map-depth;max:0;default:1" json:"force-quest-indicator-map-depth" xml:"force-quest-indicator-map-depth,attr"`
	ForceTendencySimpleQuestIndicatorToChange  bool `bns:"force-tendency-simple-quest-indicator-to-change;max:0;default:n" json:"force-tendency-simple-quest-indicator-to-change" xml:"force-tendency-simple-quest-indicator-to-change,attr"`
}

// MapunitQuestForceQuestIndicatorMapDepth 枚举类型定义
type MapunitQuestForceQuestIndicatorMapDepth string

const (
	MapunitQuestForceQuestIndicatorMapDepth_1 MapunitQuestForceQuestIndicatorMapDepth = "1"
	MapunitQuestForceQuestIndicatorMapDepth_2 MapunitQuestForceQuestIndicatorMapDepth = "2"
	MapunitQuestForceQuestIndicatorMapDepth_3 MapunitQuestForceQuestIndicatorMapDepth = "3"
	MapunitQuestForceQuestIndicatorMapDepth_4 MapunitQuestForceQuestIndicatorMapDepth = "4"
	MapunitQuestForceQuestIndicatorMapDepth_5 MapunitQuestForceQuestIndicatorMapDepth = "5"
)

func (t *MapunitQuestForceQuestIndicatorMapDepth) UnmarshalText(text []byte) error {
	*t = MapunitQuestForceQuestIndicatorMapDepth(string(text))
	return nil
}


// MapunitLink 子结构
type MapunitLink struct {
	LinkMapid         int16 `bns:"link-mapid;min:-32768;max:32767;default:0" json:"link-mapid" xml:"link-mapid,attr"`
	LinkMapLocationX  float32 `bns:"link-map-location-x;max:0;default:0" json:"link-map-location-x" xml:"link-map-location-x,attr"`
	LinkMapLocationY  float32 `bns:"link-map-location-y;max:0;default:0" json:"link-map-location-y" xml:"link-map-location-y,attr"`
}

// MapunitNpc 子结构
type MapunitNpc struct {
	Npc              string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
	IgnoreObjectPos  bool `bns:"ignore-object-pos;max:0;default:n" json:"ignore-object-pos" xml:"ignore-object-pos,attr"`
	InSightOnly      bool `bns:"in-sight-only;max:0;default:n" json:"in-sight-only" xml:"in-sight-only,attr"`
	ManyCounts       bool `bns:"many-counts;max:0;default:n" json:"many-counts" xml:"many-counts,attr"`
}

// MapunitBoss 子结构
type MapunitBoss struct {
	Npc                              string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
	CombatImageset                   string `bns:"combat-imageset;max:256" json:"combat-imageset" xml:"combat-imageset,attr"`
	CombatOverImageset               string `bns:"combat-over-imageset;max:256" json:"combat-over-imageset" xml:"combat-over-imageset,attr"`
	CombatPressedImageset            string `bns:"combat-pressed-imageset;max:256" json:"combat-pressed-imageset" xml:"combat-pressed-imageset,attr"`
	CombatOutofsightImageset         string `bns:"combat-outofsight-imageset;max:256" json:"combat-outofsight-imageset" xml:"combat-outofsight-imageset,attr"`
	CombatOutofsightOverImageset     string `bns:"combat-outofsight-over-imageset;max:256" json:"combat-outofsight-over-imageset" xml:"combat-outofsight-over-imageset,attr"`
	CombatOutofsightPressedImageset  string `bns:"combat-outofsight-pressed-imageset;max:256" json:"combat-outofsight-pressed-imageset" xml:"combat-outofsight-pressed-imageset,attr"`
	ManyCounts                       bool `bns:"many-counts;max:0;default:n" json:"many-counts" xml:"many-counts,attr"`
}

// MapunitAirdash 子结构
type MapunitAirdash struct {
	Env2spawn  string `bns:"env2spawn;max:0" json:"env2spawn" xml:"env2spawn,attr"`
}

// MapunitEnv 子结构
type MapunitEnv struct {
	Env2  string `bns:"env2;max:0" json:"env2" xml:"env2,attr"`
}

// MapunitAttraction 子结构
type MapunitAttraction struct {
	Attraction           string `bns:"attraction;max:0" json:"attraction" xml:"attraction,attr"`
	AttractionPositionX  float32 `bns:"attraction-position-x;max:0;default:0" json:"attraction-position-x" xml:"attraction-position-x,attr"`
	AttractionPositionY  float32 `bns:"attraction-position-y;max:0;default:0" json:"attraction-position-y" xml:"attraction-position-y,attr"`
	PartyChatChannel     string `bns:"party-chat-channel;max:0" json:"party-chat-channel" xml:"party-chat-channel,attr"`
}

// MapunitNpcGroup 子结构
type MapunitNpcGroup struct {
	Npc  string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
}

// MapunitGuildBattleFieldPortal 子结构
type MapunitGuildBattleFieldPortal struct {
	Env2spawn                         string `bns:"env2spawn;max:0" json:"env2spawn" xml:"env2spawn,attr"`
	DisableImageset                   string `bns:"disable-imageset;max:256" json:"disable-imageset" xml:"disable-imageset,attr"`
	DisableOverImageset               string `bns:"disable-over-imageset;max:256" json:"disable-over-imageset" xml:"disable-over-imageset,attr"`
	DisablePressedImageset            string `bns:"disable-pressed-imageset;max:256" json:"disable-pressed-imageset" xml:"disable-pressed-imageset,attr"`
	DisableOutofsightImageset         string `bns:"disable-outofsight-imageset;max:256" json:"disable-outofsight-imageset" xml:"disable-outofsight-imageset,attr"`
	DisableOutofsightOverImageset     string `bns:"disable-outofsight-over-imageset;max:256" json:"disable-outofsight-over-imageset" xml:"disable-outofsight-over-imageset,attr"`
	DisableOutofsightPressedImageset  string `bns:"disable-outofsight-pressed-imageset;max:256" json:"disable-outofsight-pressed-imageset" xml:"disable-outofsight-pressed-imageset,attr"`
}

// MapunitPartyBattleStartpointAlpha 子结构
type MapunitPartyBattleStartpointAlpha struct {
	EnemySideImageset  string `bns:"enemy-side-imageset;max:256" json:"enemy-side-imageset" xml:"enemy-side-imageset,attr"`
}

// MapunitPartyBattleStartpointBeta 子结构
type MapunitPartyBattleStartpointBeta struct {
	EnemySideImageset  string `bns:"enemy-side-imageset;max:256" json:"enemy-side-imageset" xml:"enemy-side-imageset,attr"`
}

// MapunitFishingField 子结构
type MapunitFishingField struct {
	FishingPointEnv  string `bns:"fishing-point-env;max:0" json:"fishing-point-env" xml:"fishing-point-env,attr"`
}

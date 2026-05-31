package game

import (
	"bnszs-data/models"
)

// Zoneenv2spawn 模型
type Zoneenv2spawn struct {
	models.Record
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                         int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id                           int16 `bns:"id;key:true;required:true;min:-32768;max:255" json:"id" xml:"id,attr"`
	Env2                         string `bns:"env2;required:true;max:0" json:"env2" xml:"env2,attr"`
	Env2place                    string `bns:"env2place;required:true;max:0" json:"env2place" xml:"env2place,attr"`
	RandomGroup                  string `bns:"random-group;max:0" json:"random-group" xml:"random-group,attr"`
	RequiredEnv                  string `bns:"required-env;max:0" json:"required-env" xml:"required-env,attr"`
	MapunitMapDepth              Zoneenv2spawnMapunitMapDepth `bns:"mapunit-map-depth;max:0;default:3" json:"mapunit-map-depth" xml:"mapunit-map-depth,attr"`
	MapunitArenaDungeonMapDepth  Zoneenv2spawnMapunitArenaDungeonMapDepth `bns:"mapunit-arena-dungeon-map-depth;max:0;default:3" json:"mapunit-arena-dungeon-map-depth" xml:"mapunit-arena-dungeon-map-depth,attr"`
}

// 指定表名
func (Zoneenv2spawn) TableName() string {
	return "Zoneenv2spawnData.xml"
}

// 指定版本
func (Zoneenv2spawn) TableVersion() string {
	return "0.9"
}


// Zoneenv2spawnMapunitMapDepth 枚举类型定义
type Zoneenv2spawnMapunitMapDepth string

const (
	Zoneenv2spawnMapunitMapDepth_1 Zoneenv2spawnMapunitMapDepth = "1"
	Zoneenv2spawnMapunitMapDepth_2 Zoneenv2spawnMapunitMapDepth = "2"
	Zoneenv2spawnMapunitMapDepth_3 Zoneenv2spawnMapunitMapDepth = "3"
	Zoneenv2spawnMapunitMapDepth_4 Zoneenv2spawnMapunitMapDepth = "4"
	Zoneenv2spawnMapunitMapDepth_5 Zoneenv2spawnMapunitMapDepth = "5"
)

func (t *Zoneenv2spawnMapunitMapDepth) UnmarshalText(text []byte) error {
	*t = Zoneenv2spawnMapunitMapDepth(string(text))
	return nil
}


// Zoneenv2spawnMapunitArenaDungeonMapDepth 枚举类型定义
type Zoneenv2spawnMapunitArenaDungeonMapDepth string

const (
	Zoneenv2spawnMapunitArenaDungeonMapDepth_1 Zoneenv2spawnMapunitArenaDungeonMapDepth = "1"
	Zoneenv2spawnMapunitArenaDungeonMapDepth_2 Zoneenv2spawnMapunitArenaDungeonMapDepth = "2"
	Zoneenv2spawnMapunitArenaDungeonMapDepth_3 Zoneenv2spawnMapunitArenaDungeonMapDepth = "3"
	Zoneenv2spawnMapunitArenaDungeonMapDepth_4 Zoneenv2spawnMapunitArenaDungeonMapDepth = "4"
	Zoneenv2spawnMapunitArenaDungeonMapDepth_5 Zoneenv2spawnMapunitArenaDungeonMapDepth = "5"
)

func (t *Zoneenv2spawnMapunitArenaDungeonMapDepth) UnmarshalText(text []byte) error {
	*t = Zoneenv2spawnMapunitArenaDungeonMapDepth(string(text))
	return nil
}


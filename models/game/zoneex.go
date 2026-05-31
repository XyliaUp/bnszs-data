package game

import (
	"bnszs-data/models"
)

// Zoneex 模型
type Zoneex struct {
	models.Record
	Zone              int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	DownloadLevel     int8 `bns:"download-level;min:-128;max:127;default:0" json:"download-level" xml:"download-level,attr"`
	DungeonGuidePath  string `bns:"dungeon-guide-path;max:100" json:"dungeon-guide-path" xml:"dungeon-guide-path,attr"`
}

// 指定表名
func (Zoneex) TableName() string {
	return "ZoneexData.xml"
}

// 指定版本
func (Zoneex) TableVersion() string {
	return "0.4"
}


package game

import (
	"bnszs-data/models"
)

// Zonepathway 模型
type Zonepathway struct {
	models.Record
	Zone         int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id           int16 `bns:"id;key:true;required:true;min:-32768;max:250" json:"id" xml:"id,attr"`
	Waypoint     int16 `bns:"waypoint;key:true;required:true;min:-32768;max:32767" json:"waypoint" xml:"waypoint,attr"`
	Alias        string `bns:"alias;max:70" json:"alias" xml:"alias,attr"`
	Pos          models.Vector32 `bns:"pos;required:true;min:-2147483647" json:"pos" xml:"pos,attr"`
	MoveType     ZonepathwayMoveType `bns:"move-type;required:true;max:0" json:"move-type" xml:"move-type,attr"`
	WarpSocial   string `bns:"warp-social;max:0" json:"warp-social" xml:"warp-social,attr"`
	Description  string `bns:"description;max:50" json:"description" xml:"description,attr"`
	Sync         int16 `bns:"sync;min:-32768;max:32767;default:0" json:"sync" xml:"sync,attr"`
}

// 指定表名
func (Zonepathway) TableName() string {
	return "ZonepathwayData.xml"
}

// 指定版本
func (Zonepathway) TableVersion() string {
	return "1.52"
}


// ZonepathwayMoveType 枚举类型定义
type ZonepathwayMoveType string

const (
	ZonepathwayMoveType_WALK ZonepathwayMoveType = "walk"
	ZonepathwayMoveType_RUN ZonepathwayMoveType = "run"
	ZonepathwayMoveType_WARP ZonepathwayMoveType = "warp"
	ZonepathwayMoveType_SPRINT ZonepathwayMoveType = "sprint"
)

func (t *ZonepathwayMoveType) UnmarshalText(text []byte) error {
	*t = ZonepathwayMoveType(string(text))
	return nil
}


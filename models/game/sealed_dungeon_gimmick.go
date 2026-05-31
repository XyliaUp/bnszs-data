package game

import (
	"bnszs-data/models"
)

// SealedDungeonGimmick 模型
type SealedDungeonGimmick struct {
	models.Record
	Id           int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	IconName     string `bns:"icon-name;max:0" json:"icon-name" xml:"icon-name,attr"`
	IconTooltip  string `bns:"icon-tooltip;max:0" json:"icon-tooltip" xml:"icon-tooltip,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
}

// 指定表名
func (SealedDungeonGimmick) TableName() string {
	return "SealedDungeonGimmickData.xml"
}

// 指定版本
func (SealedDungeonGimmick) TableVersion() string {
	return "1.1"
}


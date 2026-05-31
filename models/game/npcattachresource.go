package game

import (
	"bnszs-data/models"
)

// Npcattachresource 模型
type Npcattachresource struct {
	models.Record
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DataVersion   int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	ResourceName  string `bns:"resource-name;max:256" json:"resource-name" xml:"resource-name,attr"`
}

// 指定表名
func (Npcattachresource) TableName() string {
	return "NpcattachresourceData.xml"
}

// 指定版本
func (Npcattachresource) TableVersion() string {
	return "0.5"
}


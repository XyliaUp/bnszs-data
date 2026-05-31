package game

import (
	"bnszs-data/models"
)

// FlyingCircusGame 模型
type FlyingCircusGame struct {
	models.Record
	Alias       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone        string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Id          int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Group       string `bns:"group;max:0" json:"group" xml:"group,attr"`
	PublicRaid  string `bns:"public-raid;required:true;max:0" json:"public-raid" xml:"public-raid,attr"`
}

// 指定表名
func (FlyingCircusGame) TableName() string {
	return "FlyingCircusGameData.xml"
}

// 指定版本
func (FlyingCircusGame) TableVersion() string {
	return "0.1"
}


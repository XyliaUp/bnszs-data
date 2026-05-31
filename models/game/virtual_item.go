package game

import (
	"bnszs-data/models"
)

// VirtualItem 模型
type VirtualItem struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Icon         models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Name2        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Talkable     bool `bns:"talkable;max:0;default:n" json:"talkable" xml:"talkable,attr"`
	TalkMesh     string `bns:"talk-mesh;max:256" json:"talk-mesh" xml:"talk-mesh,attr"`
	TalkAnimset  string `bns:"talk-animset;max:256" json:"talk-animset" xml:"talk-animset,attr"`
	Message      []string `bns:"message;repeat:9;max:0" json:"message" xml:"message,attr"`
}

// 指定表名
func (VirtualItem) TableName() string {
	return "VirtualItemData.xml"
}

// 指定版本
func (VirtualItem) TableVersion() string {
	return "0.3"
}


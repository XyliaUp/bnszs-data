package game

import (
	"bnszs-data/models"
)

// ItemGroup 模型
type ItemGroup struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MemberItem       []string `bns:"member-item;repeat:50;max:0" json:"member-item" xml:"member-item,attr"`
	MemberItemCount  int8 `bns:"member-item-count;min:-128;max:127;default:0" json:"member-item-count" xml:"member-item-count,attr"`
}

// 指定表名
func (ItemGroup) TableName() string {
	return "ItemGroupData.xml"
}

// 指定版本
func (ItemGroup) TableVersion() string {
	return "1.3"
}


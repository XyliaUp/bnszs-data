package game

import (
	"bnszs-data/models"
)

// Worldbossspawn 模型
type Worldbossspawn struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Npc             string `bns:"npc;required:true;max:0" json:"npc" xml:"npc,attr"`
	Reward          string `bns:"reward;required:true;max:0" json:"reward" xml:"reward,attr"`
	Teleport        string `bns:"teleport;max:0" json:"teleport" xml:"teleport,attr"`
	RecommandLevel  int8 `bns:"recommand-level;min:1;max:100;default:1" json:"recommand-level" xml:"recommand-level,attr"`
	Description     string `bns:"description;max:0" json:"description" xml:"description,attr"`
	SymbolImageset  string `bns:"symbol-imageset;max:256" json:"symbol-imageset" xml:"symbol-imageset,attr"`
}

// 指定表名
func (Worldbossspawn) TableName() string {
	return "WorldbossspawnData.xml"
}

// 指定版本
func (Worldbossspawn) TableVersion() string {
	return "3.4"
}


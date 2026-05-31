package game

import (
	"bnszs-data/models"
)

// PcHiddenCharacter 模型
type PcHiddenCharacter struct {
	models.Record
	Race            models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex             models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	HiddenMeshPath  string `bns:"hidden-mesh-path;max:256" json:"hidden-mesh-path" xml:"hidden-mesh-path,attr"`
}

// 指定表名
func (PcHiddenCharacter) TableName() string {
	return "PcHiddenCharacterData.xml"
}

// 指定版本
func (PcHiddenCharacter) TableVersion() string {
	return "0.1"
}


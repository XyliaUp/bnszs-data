package game

import (
	"bnszs-data/models"
)

// DifficultyType 模型
type DifficultyType struct {
	models.Record
	Id                   DifficultyTypeId `bns:"id;key:true;required:true;max:0" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MaxPartyMemberCount  int8 `bns:"max-party-member-count;min:1;max:6;default:6" json:"max-party-member-count" xml:"max-party-member-count,attr"`
	Default              bool `bns:"default;max:0;default:n" json:"default" xml:"default,attr"`
	IsPvp                bool `bns:"is-pvp;max:0;default:n" json:"is-pvp" xml:"is-pvp,attr"`
	Name                 string `bns:"name;max:0" json:"name" xml:"name,attr"`
}

// 指定表名
func (DifficultyType) TableName() string {
	return "DifficultyTypeData.xml"
}

// 指定版本
func (DifficultyType) TableVersion() string {
	return "0.3"
}


// DifficultyTypeId 枚举类型定义
type DifficultyTypeId string

const (
	DifficultyTypeId_NONE DifficultyTypeId = "none"
	DifficultyTypeId_EASY DifficultyTypeId = "easy"
	DifficultyTypeId_NORMAL DifficultyTypeId = "normal"
	DifficultyTypeId_HARD DifficultyTypeId = "hard"
)

func (t *DifficultyTypeId) UnmarshalText(text []byte) error {
	*t = DifficultyTypeId(string(text))
	return nil
}


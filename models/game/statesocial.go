package game

import (
	"bnszs-data/models"
)

// Statesocial 模型
type Statesocial struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SitStateSocial  string `bns:"sit-state-social;max:0" json:"sit-state-social" xml:"sit-state-social,attr"`
	CanSitdown      bool `bns:"can-sitdown;max:0;default:n" json:"can-sitdown" xml:"can-sitdown,attr"`
	StartTransit    string `bns:"start-transit;max:80" json:"start-transit" xml:"start-transit,attr"`
	Idle            string `bns:"idle;max:80" json:"idle" xml:"idle,attr"`
	EndTransit      string `bns:"end-transit;max:80" json:"end-transit" xml:"end-transit,attr"`
}

// 指定表名
func (Statesocial) TableName() string {
	return "StatesocialData.xml"
}

// 指定版本
func (Statesocial) TableVersion() string {
	return "0.1"
}


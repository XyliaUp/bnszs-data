package game

import (
	"bnszs-data/models"
)

// Boast 模型
type Boast struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2                string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	ResultShowDelayTime  float32 `bns:"result-show-delay-time;max:0;default:0" json:"result-show-delay-time" xml:"result-show-delay-time,attr"`
	BoastNpcKill         BoastNpcKill `bns:"npc-kill" json:"npc-kill" xml:"npc-kill"`
	BoastDuel            BoastDuel `bns:"duel" json:"duel" xml:"duel"`
}

// 指定表名
func (Boast) TableName() string {
	return "BoastData.xml"
}

// 指定版本
func (Boast) TableVersion() string {
	return "2.3"
}


// BoastNpcKill 子结构
type BoastNpcKill struct {
	Npc  string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
}

// BoastDuel 子结构
type BoastDuel struct {
	Duel  string `bns:"duel;max:0" json:"duel" xml:"duel,attr"`
}

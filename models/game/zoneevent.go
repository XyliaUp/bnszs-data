package game

import (
	"bnszs-data/models"
)

// Zoneevent 模型
type Zoneevent struct {
	models.Record
	Zone                       int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id                         int8 `bns:"id;key:true;required:true;min:1;max:5" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	StartKismetName            string `bns:"start-kismet-name;max:50" json:"start-kismet-name" xml:"start-kismet-name,attr"`
	EndKismetName              string `bns:"end-kismet-name;max:50" json:"end-kismet-name" xml:"end-kismet-name,attr"`
	ZoneeventFactionKillCount  ZoneeventFactionKillCount `bns:"faction-kill-count" json:"faction-kill-count" xml:"faction-kill-count"`
	ZoneeventKillNpc           ZoneeventKillNpc `bns:"kill-npc" json:"kill-npc" xml:"kill-npc"`
}

// 指定表名
func (Zoneevent) TableName() string {
	return "ZoneeventData.xml"
}

// 指定版本
func (Zoneevent) TableVersion() string {
	return "0.5"
}


// ZoneeventFactionKillCount 子结构
type ZoneeventFactionKillCount struct {
	SpawnDelay  []string `bns:"spawn-delay;repeat:3;min:-2147483647;default:0" json:"spawn-delay" xml:"spawn-delay,attr"`
}

// ZoneeventKillNpc 子结构
type ZoneeventKillNpc struct {
}

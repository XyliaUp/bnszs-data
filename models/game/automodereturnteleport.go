package game

import (
	"bnszs-data/models"
)

// Automodereturnteleport 模型
type Automodereturnteleport struct {
	models.Record
	Index     int16 `bns:"index;key:true;required:true;min:-32768;max:32767" json:"index" xml:"index,attr"`
	Name      string `bns:"name;max:70" json:"name" xml:"name,attr"`
	Teleport  string `bns:"teleport;max:0" json:"teleport" xml:"teleport,attr"`
	Npc       string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
}

// 指定表名
func (Automodereturnteleport) TableName() string {
	return "AutomodereturnteleportData.xml"
}

// 指定版本
func (Automodereturnteleport) TableVersion() string {
	return "0.1"
}


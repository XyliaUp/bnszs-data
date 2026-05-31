package game

import (
	"bnszs-data/models"
)

// Campfire 模型
type Campfire struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	AdditionalHealPercent  int16 `bns:"additional-heal-percent;required:true;max:1000" json:"additional-heal-percent" xml:"additional-heal-percent,attr"`
	RemainDuration         string `bns:"remain-duration;required:true" json:"remain-duration" xml:"remain-duration,attr"`
	MeshId                 string `bns:"mesh-id;max:256" json:"mesh-id" xml:"mesh-id,attr"`
	AnimsetName            string `bns:"animset-name;max:256" json:"animset-name" xml:"animset-name,attr"`
	AnimShow               string `bns:"anim-show;max:256" json:"anim-show" xml:"anim-show,attr"`
	DespawnShow            string `bns:"despawn-show;max:256" json:"despawn-show" xml:"despawn-show,attr"`
	PartyMatch             string `bns:"party-match;max:0" json:"party-match" xml:"party-match,attr"`
	MapTooltip             string `bns:"map-tooltip;max:0" json:"map-tooltip" xml:"map-tooltip,attr"`
}

// 指定表名
func (Campfire) TableName() string {
	return "CampfireData.xml"
}

// 指定版本
func (Campfire) TableVersion() string {
	return "0.8"
}


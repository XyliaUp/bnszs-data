package game

import (
	"bnszs-data/models"
)

// SoulNpcSkill 模型
type SoulNpcSkill struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Skill3            []string `bns:"skill3;required:true;repeat:10;max:0" json:"skill3" xml:"skill3,attr"`
	SoulParticle      string `bns:"soul-particle;max:80" json:"soul-particle" xml:"soul-particle,attr"`
	TargetUiImageset  string `bns:"target-ui-imageset;max:100" json:"target-ui-imageset" xml:"target-ui-imageset,attr"`
	SoulTooltip       string `bns:"soul-tooltip;max:0" json:"soul-tooltip" xml:"soul-tooltip,attr"`
}

// 指定表名
func (SoulNpcSkill) TableName() string {
	return "SoulNpcSkillData.xml"
}

// 指定版本
func (SoulNpcSkill) TableVersion() string {
	return "0.4"
}


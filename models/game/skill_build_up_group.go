package game

import (
	"bnszs-data/models"
)

// SkillBuildUpGroup 模型
type SkillBuildUpGroup struct {
	models.Record
	Id                                  int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkillBuildUpSkill                   []string `bns:"skill-build-up-skill;repeat:127;max:0" json:"skill-build-up-skill" xml:"skill-build-up-skill,attr"`
	SkillBuildUpSkillTotalCount         int8 `bns:"skill-build-up-skill-total-count;min:-128;max:127;default:0" json:"skill-build-up-skill-total-count" xml:"skill-build-up-skill-total-count,attr"`
	SkillBuildUpSkillLevelMin           []int16 `bns:"skill-build-up-skill-level-min;repeat:127;max:32768;default:0" json:"skill-build-up-skill-level-min" xml:"skill-build-up-skill-level-min,attr"`
	SkillBuildUpSkillLevelMax           []int16 `bns:"skill-build-up-skill-level-max;repeat:127;max:32768;default:0" json:"skill-build-up-skill-level-max" xml:"skill-build-up-skill-level-max,attr"`
	SkillBuildUpSkillLevelDistribution  []string `bns:"skill-build-up-skill-level-distribution;repeat:127;max:0" json:"skill-build-up-skill-level-distribution" xml:"skill-build-up-skill-level-distribution,attr"`
}

// 指定表名
func (SkillBuildUpGroup) TableName() string {
	return "SkillBuildUpGroupData.xml"
}

// 指定版本
func (SkillBuildUpGroup) TableVersion() string {
	return "3.1"
}


package game

import (
	"bnszs-data/models"
)

// Skillresultcontroll3 模型
type Skillresultcontroll3 struct {
	models.Record
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ImmuneTargetCounterSkill       []bool `bns:"immune-target-counter-skill;repeat:5;max:0;default:n" json:"immune-target-counter-skill" xml:"immune-target-counter-skill,attr"`
	ImmuneTargetParrySkill         []bool `bns:"immune-target-parry-skill;repeat:5;max:0;default:n" json:"immune-target-parry-skill" xml:"immune-target-parry-skill,attr"`
	ImmuneTargetPerfectParrySkill  []bool `bns:"immune-target-perfect-parry-skill;repeat:5;max:0;default:n" json:"immune-target-perfect-parry-skill" xml:"immune-target-perfect-parry-skill,attr"`
	ImmuneTargetBounceSkill        []bool `bns:"immune-target-bounce-skill;repeat:5;max:0;default:n" json:"immune-target-bounce-skill" xml:"immune-target-bounce-skill,attr"`
	ImmuneTargetDodgeSkill         []bool `bns:"immune-target-dodge-skill;repeat:5;max:0;default:n" json:"immune-target-dodge-skill" xml:"immune-target-dodge-skill,attr"`
	ImmuneMissResult               []bool `bns:"immune-miss-result;repeat:5;max:0;default:n" json:"immune-miss-result" xml:"immune-miss-result,attr"`
}

// 指定表名
func (Skillresultcontroll3) TableName() string {
	return "Skillresultcontroll3Data.xml"
}

// 指定版本
func (Skillresultcontroll3) TableVersion() string {
	return "0.8"
}


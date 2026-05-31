package game

import (
	"bnszs-data/models"
)

// SkillModifyInfo 模型
type SkillModifyInfo struct {
	models.Record
	Alias                                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RecycleDurationModifyPercent         int16 `bns:"recycle-duration-modify-percent;min:-30000;max:30000;default:0" json:"recycle-duration-modify-percent" xml:"recycle-duration-modify-percent,attr"`
	RecycleDurationModifyDiff            string `bns:"recycle-duration-modify-diff;min:-6000000;max:6000000;default:0" json:"recycle-duration-modify-diff" xml:"recycle-duration-modify-diff,attr"`
	SpConsumeModifyDiff                  []int16 `bns:"sp-consume-modify-diff;repeat:2;min:-32768;max:32767;default:0" json:"sp-consume-modify-diff" xml:"sp-consume-modify-diff,attr"`
	DamagePowerPercentModifyPercent      int16 `bns:"damage-power-percent-modify-percent;min:-30000;max:30000;default:0" json:"damage-power-percent-modify-percent" xml:"damage-power-percent-modify-percent,attr"`
	DamagePowerPercentModifyDiff         int32 `bns:"damage-power-percent-modify-diff;min:-2147483647;default:0" json:"damage-power-percent-modify-diff" xml:"damage-power-percent-modify-diff,attr"`
	HpDrainPercentModifyPercent          int16 `bns:"hp-drain-percent-modify-percent;min:-30000;max:30000;default:0" json:"hp-drain-percent-modify-percent" xml:"hp-drain-percent-modify-percent,attr"`
	HpDrainPercentModifyDiff             int32 `bns:"hp-drain-percent-modify-diff;min:-2147483647;default:0" json:"hp-drain-percent-modify-diff" xml:"hp-drain-percent-modify-diff,attr"`
	HealPercentModifyPercent             int16 `bns:"heal-percent-modify-percent;min:-30000;max:30000;default:0" json:"heal-percent-modify-percent" xml:"heal-percent-modify-percent,attr"`
	HealPercentModifyDiff                int32 `bns:"heal-percent-modify-diff;min:-2147483647;default:0" json:"heal-percent-modify-diff" xml:"heal-percent-modify-diff,attr"`
	Description                          string `bns:"description;max:0" json:"description" xml:"description,attr"`
	SkillModifyInfoNormal                SkillModifyInfoNormal `bns:"normal" json:"normal" xml:"normal"`
	SkillModifyInfoSkill                 SkillModifyInfoSkill `bns:"skill" json:"skill" xml:"skill"`
	SkillModifyInfoSkillsystematization  SkillModifyInfoSkillsystematization `bns:"skillsystematization" json:"skillsystematization" xml:"skillsystematization"`
}

// 指定表名
func (SkillModifyInfo) TableName() string {
	return "SkillModifyInfoData.xml"
}

// 指定版本
func (SkillModifyInfo) TableVersion() string {
	return "0.3"
}


// SkillModifyInfoNormal 子结构
type SkillModifyInfoNormal struct {
}

// SkillModifyInfoSkill 子结构
type SkillModifyInfoSkill struct {
	ParentSkill3Id  []int32 `bns:"parent-skill3-id;repeat:4;min:-2147483647;default:0" json:"parent-skill3-id" xml:"parent-skill3-id,attr"`
}

// SkillModifyInfoSkillsystematization 子结构
type SkillModifyInfoSkillsystematization struct {
	Systematization  string `bns:"systematization;required:true;max:0" json:"systematization" xml:"systematization,attr"`
}

package game

import (
	"bnszs-data/models"
)

// DuelNpcChallengeStrategicSkill 模型
type DuelNpcChallengeStrategicSkill struct {
	models.Record
	Id                                     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MaxStrategicSkillLevel                 int8 `bns:"max-strategic-skill-level;min:-128;max:10;default:1" json:"max-strategic-skill-level" xml:"max-strategic-skill-level,attr"`
	IconTexture                            string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex                              int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Grade                                  int8 `bns:"grade;min:-128;max:127;default:1" json:"grade" xml:"grade,attr"`
	SkillImageSet                          string `bns:"skill-image-set;max:150" json:"skill-image-set" xml:"skill-image-set,attr"`
	SkillTooltip                           string `bns:"skill-tooltip;max:0" json:"skill-tooltip" xml:"skill-tooltip,attr"`
	Description2                           string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	Name2                                  string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	DuelNpcChallengeStrategicSkillActive   DuelNpcChallengeStrategicSkillActive `bns:"active" json:"active" xml:"active"`
	DuelNpcChallengeStrategicSkillPassive  DuelNpcChallengeStrategicSkillPassive `bns:"passive" json:"passive" xml:"passive"`
}

// 指定表名
func (DuelNpcChallengeStrategicSkill) TableName() string {
	return "DuelNpcChallengeStrategicSkillData.xml"
}

// 指定版本
func (DuelNpcChallengeStrategicSkill) TableVersion() string {
	return "2.0"
}


// DuelNpcChallengeStrategicSkillActive 子结构
type DuelNpcChallengeStrategicSkillActive struct {
	StrategicSkill  string `bns:"strategic-skill;max:0" json:"strategic-skill" xml:"strategic-skill,attr"`
	Unlimited       bool `bns:"unlimited;max:0;default:n" json:"unlimited" xml:"unlimited,attr"`
	BulletCount     int8 `bns:"bullet-count;min:-128;max:127;default:0" json:"bullet-count" xml:"bullet-count,attr"`
}

// DuelNpcChallengeStrategicSkillPassive 子结构
type DuelNpcChallengeStrategicSkillPassive struct {
	ConditionEvent  []string `bns:"condition-event;repeat:3;max:0" json:"condition-event" xml:"condition-event,attr"`
}

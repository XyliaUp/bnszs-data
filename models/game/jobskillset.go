package game

import (
	"bnszs-data/models"
)

// Jobskillset 模型
type Jobskillset struct {
	models.Record
	Job               models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Skill             []int32 `bns:"skill;repeat:100;min:-2147483647;default:0" json:"skill" xml:"skill,attr"`
	AcquireType       JobskillsetAcquireType `bns:"acquire-type;repeat:100;max:0;default:none" json:"acquire-type" xml:"acquire-type,attr"`
	StyleLevel2Skill  []int32 `bns:"style-level-2-skill;repeat:2;min:-2147483647;default:0" json:"style-level-2-skill" xml:"style-level-2-skill,attr"`
	StyleLevel3Skill  []int32 `bns:"style-level-3-skill;repeat:2;min:-2147483647;default:0" json:"style-level-3-skill" xml:"style-level-3-skill,attr"`
	StyleLevel4Skill  []int32 `bns:"style-level-4-skill;repeat:2;min:-2147483647;default:0" json:"style-level-4-skill" xml:"style-level-4-skill,attr"`
	StyleLevel5Skill  []int32 `bns:"style-level-5-skill;repeat:2;min:-2147483647;default:0" json:"style-level-5-skill" xml:"style-level-5-skill,attr"`
}

// 指定表名
func (Jobskillset) TableName() string {
	return "JobskillsetData.xml"
}

// 指定版本
func (Jobskillset) TableVersion() string {
	return "0.3"
}


// JobskillsetAcquireType 枚举类型定义
type JobskillsetAcquireType string

const (
	JobskillsetAcquireType_NONE JobskillsetAcquireType = "none"
	JobskillsetAcquireType_BY_QUEST JobskillsetAcquireType = "by-quest"
	JobskillsetAcquireType_BY_LEVEL_UP JobskillsetAcquireType = "by-level-up"
	JobskillsetAcquireType_BY_TRAINING JobskillsetAcquireType = "by-training"
)

func (t *JobskillsetAcquireType) UnmarshalText(text []byte) error {
	*t = JobskillsetAcquireType(string(text))
	return nil
}


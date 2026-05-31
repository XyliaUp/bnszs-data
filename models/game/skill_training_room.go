package game

import (
	"bnszs-data/models"
)

// SkillTrainingRoom 模型
type SkillTrainingRoom struct {
	models.Record
	Id                                   int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                                 string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	RequiredLevel                        int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                 int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest               []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck          SkillTrainingRoomRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	JumpingCharacterQuestForBackToWorld  []string `bns:"jumping-character-quest-for-back-to-world;repeat:3;max:0" json:"jumping-character-quest-for-back-to-world" xml:"jumping-character-quest-for-back-to-world,attr"`
	Group                                string `bns:"group;max:0" json:"group" xml:"group,attr"`
	SkillTrainingRoomName2               string `bns:"skill-training-room-name2;max:0" json:"skill-training-room-name2" xml:"skill-training-room-name2,attr"`
	StartDefaultKismetName               []string `bns:"start-default-kismet-name;repeat:2;max:50" json:"start-default-kismet-name" xml:"start-default-kismet-name,attr"`
	EndDefaultKismetName                 []string `bns:"end-default-kismet-name;repeat:2;max:50" json:"end-default-kismet-name" xml:"end-default-kismet-name,attr"`
	StageChangeShow                      string `bns:"stage-change-show;max:50" json:"stage-change-show" xml:"stage-change-show,attr"`
}

// 指定表名
func (SkillTrainingRoom) TableName() string {
	return "SkillTrainingRoomData.xml"
}

// 指定版本
func (SkillTrainingRoom) TableVersion() string {
	return "0.9"
}


// SkillTrainingRoomRequiredPrecedingQuestCheck 枚举类型定义
type SkillTrainingRoomRequiredPrecedingQuestCheck string

const (
	SkillTrainingRoomRequiredPrecedingQuestCheck_AND SkillTrainingRoomRequiredPrecedingQuestCheck = "and"
	SkillTrainingRoomRequiredPrecedingQuestCheck_OR SkillTrainingRoomRequiredPrecedingQuestCheck = "or"
)

func (t *SkillTrainingRoomRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = SkillTrainingRoomRequiredPrecedingQuestCheck(string(text))
	return nil
}


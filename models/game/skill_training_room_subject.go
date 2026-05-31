package game

import (
	"bnszs-data/models"
)

// SkillTrainingRoomSubject 模型
type SkillTrainingRoomSubject struct {
	models.Record
	Id                                     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	SubjectName                            string `bns:"subject-name;max:0" json:"subject-name" xml:"subject-name,attr"`
	GroupDataId                            string `bns:"group-data-id;max:0;default:0" json:"group-data-id" xml:"group-data-id,attr"`
	SystemMsg                              string `bns:"system-msg;max:0" json:"system-msg" xml:"system-msg,attr"`
	StartKismetName                        []string `bns:"start-kismet-name;repeat:2;max:50" json:"start-kismet-name" xml:"start-kismet-name,attr"`
	EndKismetName                          []string `bns:"end-kismet-name;repeat:2;max:50" json:"end-kismet-name" xml:"end-kismet-name,attr"`
	SortNumber                             int16 `bns:"sort-number;min:-32768;max:32767;default:0" json:"sort-number" xml:"sort-number,attr"`
	SkillTrainingRoomSubjectClassTraining  SkillTrainingRoomSubjectClassTraining `bns:"class-training" json:"class-training" xml:"class-training"`
	SkillTrainingRoomSubjectBossTraining   SkillTrainingRoomSubjectBossTraining `bns:"boss-training" json:"boss-training" xml:"boss-training"`
}

// 指定表名
func (SkillTrainingRoomSubject) TableName() string {
	return "SkillTrainingRoomSubjectData.xml"
}

// 指定版本
func (SkillTrainingRoomSubject) TableVersion() string {
	return "0.11"
}


// SkillTrainingRoomSubjectClassTraining 子结构
type SkillTrainingRoomSubjectClassTraining struct {
	MainSkill                    string `bns:"main-skill;max:0" json:"main-skill" xml:"main-skill,attr"`
	SkillComboDesc               string `bns:"skill-combo-desc;max:0" json:"skill-combo-desc" xml:"skill-combo-desc,attr"`
	SkillComboTipsMain           string `bns:"skill-combo-tips-main;max:0" json:"skill-combo-tips-main" xml:"skill-combo-tips-main,attr"`
	SkillComboTipsDesc           string `bns:"skill-combo-tips-desc;max:0" json:"skill-combo-tips-desc" xml:"skill-combo-tips-desc,attr"`
	SkillTrainingSequence        string `bns:"skill-training-sequence;required:true;max:0" json:"skill-training-sequence" xml:"skill-training-sequence,attr"`
	GuideText                    string `bns:"guide-text;max:0" json:"guide-text" xml:"guide-text,attr"`
	BaseJobStyle                 SkillTrainingRoomSubjectClassTrainingBaseJobStyle `bns:"base-job-style;required:true;max:0" json:"base-job-style" xml:"base-job-style,attr"`
	AdvancedJobStyle             SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle `bns:"advanced-job-style;required:true;max:0" json:"advanced-job-style" xml:"advanced-job-style,attr"`
	AdvancedTierVariation        []int8 `bns:"advanced-tier-variation;repeat:5;max:3;default:0" json:"advanced-tier-variation" xml:"advanced-tier-variation,attr"`
	AdvancedTierVariationFlagOp  SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp `bns:"advanced-tier-variation-flag-op;repeat:5;max:0;default:equal" json:"advanced-tier-variation-flag-op" xml:"advanced-tier-variation-flag-op,attr"`
}

// SkillTrainingRoomSubjectClassTrainingBaseJobStyle 枚举类型定义
type SkillTrainingRoomSubjectClassTrainingBaseJobStyle string

const (
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_BASE_1 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "base-1"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_BASE_2 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "base-2"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_BASE_3 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "base-3"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_BASE_4 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "base-4"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_BASE_5 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "base-5"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_ADVANCED_1 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "advanced-1"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_ADVANCED_2 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "advanced-2"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_ADVANCED_3 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "advanced-3"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_ADVANCED_4 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "advanced-4"
	SkillTrainingRoomSubjectClassTrainingBaseJobStyle_ADVANCED_5 SkillTrainingRoomSubjectClassTrainingBaseJobStyle = "advanced-5"
)

func (t *SkillTrainingRoomSubjectClassTrainingBaseJobStyle) UnmarshalText(text []byte) error {
	*t = SkillTrainingRoomSubjectClassTrainingBaseJobStyle(string(text))
	return nil
}


// SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle 枚举类型定义
type SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle string

const (
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_BASE_1 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "base-1"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_BASE_2 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "base-2"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_BASE_3 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "base-3"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_BASE_4 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "base-4"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_BASE_5 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "base-5"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_ADVANCED_1 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "advanced-1"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_ADVANCED_2 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "advanced-2"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_ADVANCED_3 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "advanced-3"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_ADVANCED_4 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "advanced-4"
	SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle_ADVANCED_5 SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle = "advanced-5"
)

func (t *SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle) UnmarshalText(text []byte) error {
	*t = SkillTrainingRoomSubjectClassTrainingAdvancedJobStyle(string(text))
	return nil
}


// SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp 枚举类型定义
type SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp string

const (
	SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp_EQUAL SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp = "equal"
	SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp_NOT SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp = "not"
)

func (t *SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp) UnmarshalText(text []byte) error {
	*t = SkillTrainingRoomSubjectClassTrainingAdvancedTierVariationFlagOp(string(text))
	return nil
}


// SkillTrainingRoomSubjectBossTraining 子结构
type SkillTrainingRoomSubjectBossTraining struct {
	BossNpc             string `bns:"boss-npc;max:0" json:"boss-npc" xml:"boss-npc,attr"`
	BossDesc            string `bns:"boss-desc;max:0" json:"boss-desc" xml:"boss-desc,attr"`
	BossCombatDesc      string `bns:"boss-combat-desc;max:0" json:"boss-combat-desc" xml:"boss-combat-desc,attr"`
	BossCombatTipsDesc  string `bns:"boss-combat-tips-desc;max:0" json:"boss-combat-tips-desc" xml:"boss-combat-tips-desc,attr"`
	BossImage           string `bns:"boss-image;max:50" json:"boss-image" xml:"boss-image,attr"`
	DungeonName         string `bns:"dungeon-name;max:0" json:"dungeon-name" xml:"dungeon-name,attr"`
	DungeonGroup        SkillTrainingRoomSubjectBossTrainingDungeonGroup `bns:"dungeon-group;max:0;default:none" json:"dungeon-group" xml:"dungeon-group,attr"`
}

// SkillTrainingRoomSubjectBossTrainingDungeonGroup 枚举类型定义
type SkillTrainingRoomSubjectBossTrainingDungeonGroup string

const (
	SkillTrainingRoomSubjectBossTrainingDungeonGroup_NONE SkillTrainingRoomSubjectBossTrainingDungeonGroup = "none"
	SkillTrainingRoomSubjectBossTrainingDungeonGroup_PARTY SkillTrainingRoomSubjectBossTrainingDungeonGroup = "party"
	SkillTrainingRoomSubjectBossTrainingDungeonGroup_TEAM SkillTrainingRoomSubjectBossTrainingDungeonGroup = "team"
)

func (t *SkillTrainingRoomSubjectBossTrainingDungeonGroup) UnmarshalText(text []byte) error {
	*t = SkillTrainingRoomSubjectBossTrainingDungeonGroup(string(text))
	return nil
}


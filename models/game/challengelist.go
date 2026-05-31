package game

import (
	"bnszs-data/models"
)

// Challengelist 模型
type Challengelist struct {
	models.Record
	ChallengeType                ChallengelistChallengeType `bns:"challenge-type;key:true;required:true;max:0" json:"challenge-type" xml:"challenge-type,attr"`
	RequiredLevel                int8 `bns:"required-level;max:127;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel         int8 `bns:"required-mastery-level;max:127;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	ChallengeQuestBasic          []string `bns:"challenge-quest-basic;repeat:20;max:0" json:"challenge-quest-basic" xml:"challenge-quest-basic,attr"`
	ChallengeQuestExpansion      []string `bns:"challenge-quest-expansion;repeat:20;max:0" json:"challenge-quest-expansion" xml:"challenge-quest-expansion,attr"`
	ChallengeQuestGrade          ChallengelistChallengeQuestGrade `bns:"challenge-quest-grade;repeat:20;max:0;default:none" json:"challenge-quest-grade" xml:"challenge-quest-grade,attr"`
	ChallengeQuestCompleteCount  int8 `bns:"challenge-quest-complete-count;min:-128;max:127;default:0" json:"challenge-quest-complete-count" xml:"challenge-quest-complete-count,attr"`
	ChallengeQuestAttraction     []string `bns:"challenge-quest-attraction;repeat:20;max:0" json:"challenge-quest-attraction" xml:"challenge-quest-attraction,attr"`
	ChallengeQuestTotalCount     int8 `bns:"challenge-quest-total-count;min:-128;max:127;default:0" json:"challenge-quest-total-count" xml:"challenge-quest-total-count,attr"`
	ChallengeNpcDifficulty       ChallengelistChallengeNpcDifficulty `bns:"challenge-npc-difficulty;repeat:20;max:0;default:none" json:"challenge-npc-difficulty" xml:"challenge-npc-difficulty,attr"`
	ChallengeNpcKill             []string `bns:"challenge-npc-kill;repeat:20;max:0" json:"challenge-npc-kill" xml:"challenge-npc-kill,attr"`
	ChallengeNpcAttraction       []string `bns:"challenge-npc-attraction;repeat:20;max:0" json:"challenge-npc-attraction" xml:"challenge-npc-attraction,attr"`
	ChallengeNpcGrade            ChallengelistChallengeNpcGrade `bns:"challenge-npc-grade;repeat:20;max:0;default:none" json:"challenge-npc-grade" xml:"challenge-npc-grade,attr"`
	ChallengeNpcQuest            []string `bns:"challenge-npc-quest;repeat:20;max:0" json:"challenge-npc-quest" xml:"challenge-npc-quest,attr"`
	ChallengeNpcTotalCount       int8 `bns:"challenge-npc-total-count;min:-128;max:127;default:0" json:"challenge-npc-total-count" xml:"challenge-npc-total-count,attr"`
	ChallengeRewardTotalCount    int8 `bns:"challenge-reward-total-count;min:-128;max:127;default:0" json:"challenge-reward-total-count" xml:"challenge-reward-total-count,attr"`
	ChallengeCountForReward      []int8 `bns:"challenge-count-for-reward;repeat:20;max:127;default:0" json:"challenge-count-for-reward" xml:"challenge-count-for-reward,attr"`
	Reward                       []string `bns:"reward;repeat:20;max:0" json:"reward" xml:"reward,attr"`
	AccountRewardQuota           []string `bns:"account-reward-quota;repeat:20;max:0" json:"account-reward-quota" xml:"account-reward-quota,attr"`
	ChallengelistDayofweek       ChallengelistDayofweek `bns:"dayofweek" json:"dayofweek" xml:"dayofweek"`
	ChallengelistWeek            ChallengelistWeek `bns:"week" json:"week" xml:"week"`
}

// 指定表名
func (Challengelist) TableName() string {
	return "ChallengelistData.xml"
}

// 指定版本
func (Challengelist) TableVersion() string {
	return "1.0"
}


// ChallengelistChallengeType 枚举类型定义
type ChallengelistChallengeType string

const (
	ChallengelistChallengeType_NONE ChallengelistChallengeType = "none"
	ChallengelistChallengeType_SUN ChallengelistChallengeType = "sun"
	ChallengelistChallengeType_MON ChallengelistChallengeType = "mon"
	ChallengelistChallengeType_TUE ChallengelistChallengeType = "tue"
	ChallengelistChallengeType_WED ChallengelistChallengeType = "wed"
	ChallengelistChallengeType_THU ChallengelistChallengeType = "thu"
	ChallengelistChallengeType_FRI ChallengelistChallengeType = "fri"
	ChallengelistChallengeType_SAT ChallengelistChallengeType = "sat"
	ChallengelistChallengeType_WEEK1 ChallengelistChallengeType = "week1"
	ChallengelistChallengeType_WEEK2 ChallengelistChallengeType = "week2"
	ChallengelistChallengeType_WEEK3 ChallengelistChallengeType = "week3"
	ChallengelistChallengeType_WEEK4 ChallengelistChallengeType = "week4"
	ChallengelistChallengeType_WEEK5 ChallengelistChallengeType = "week5"
	ChallengelistChallengeType_WEEK6 ChallengelistChallengeType = "week6"
	ChallengelistChallengeType_WEEK7 ChallengelistChallengeType = "week7"
	ChallengelistChallengeType_WEEK8 ChallengelistChallengeType = "week8"
	ChallengelistChallengeType_WEEK9 ChallengelistChallengeType = "week9"
	ChallengelistChallengeType_WEEK10 ChallengelistChallengeType = "week10"
)

func (t *ChallengelistChallengeType) UnmarshalText(text []byte) error {
	*t = ChallengelistChallengeType(string(text))
	return nil
}


// ChallengelistChallengeQuestGrade 枚举类型定义
type ChallengelistChallengeQuestGrade string

const (
	ChallengelistChallengeQuestGrade_NONE ChallengelistChallengeQuestGrade = "none"
	ChallengelistChallengeQuestGrade_GRADE1 ChallengelistChallengeQuestGrade = "grade1"
	ChallengelistChallengeQuestGrade_GRADE2 ChallengelistChallengeQuestGrade = "grade2"
	ChallengelistChallengeQuestGrade_GRADE3 ChallengelistChallengeQuestGrade = "grade3"
)

func (t *ChallengelistChallengeQuestGrade) UnmarshalText(text []byte) error {
	*t = ChallengelistChallengeQuestGrade(string(text))
	return nil
}


// ChallengelistChallengeNpcDifficulty 枚举类型定义
type ChallengelistChallengeNpcDifficulty string

const (
	ChallengelistChallengeNpcDifficulty_NONE ChallengelistChallengeNpcDifficulty = "none"
	ChallengelistChallengeNpcDifficulty_EASY ChallengelistChallengeNpcDifficulty = "easy"
	ChallengelistChallengeNpcDifficulty_NORMAL ChallengelistChallengeNpcDifficulty = "normal"
	ChallengelistChallengeNpcDifficulty_HARD ChallengelistChallengeNpcDifficulty = "hard"
)

func (t *ChallengelistChallengeNpcDifficulty) UnmarshalText(text []byte) error {
	*t = ChallengelistChallengeNpcDifficulty(string(text))
	return nil
}


// ChallengelistChallengeNpcGrade 枚举类型定义
type ChallengelistChallengeNpcGrade string

const (
	ChallengelistChallengeNpcGrade_NONE ChallengelistChallengeNpcGrade = "none"
	ChallengelistChallengeNpcGrade_GRADE1 ChallengelistChallengeNpcGrade = "grade1"
	ChallengelistChallengeNpcGrade_GRADE2 ChallengelistChallengeNpcGrade = "grade2"
	ChallengelistChallengeNpcGrade_GRADE3 ChallengelistChallengeNpcGrade = "grade3"
)

func (t *ChallengelistChallengeNpcGrade) UnmarshalText(text []byte) error {
	*t = ChallengelistChallengeNpcGrade(string(text))
	return nil
}


// ChallengelistDayofweek 子结构
type ChallengelistDayofweek struct {
}

// ChallengelistWeek 子结构
type ChallengelistWeek struct {
	WeekStartDateTime  string `bns:"week-start-date-time;max:0" json:"week-start-date-time" xml:"week-start-date-time,attr"`
}

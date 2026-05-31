package game

import (
	"bnszs-data/models"
)

// ContentsGuide 模型
type ContentsGuide struct {
	models.Record
	Category                  ContentsGuideCategory `bns:"category;max:0;default:none" json:"category" xml:"category,attr"`
	MinLevel                  int8 `bns:"min-level;min:1;max:100;default:1" json:"min-level" xml:"min-level,attr"`
	MaxLevel                  int8 `bns:"max-level;min:1;max:100;default:1" json:"max-level" xml:"max-level,attr"`
	Title                     string `bns:"title;max:0" json:"title" xml:"title,attr"`
	Description               string `bns:"description;max:0" json:"description" xml:"description,attr"`
	ContentsGuideBossMonster  ContentsGuideBossMonster `bns:"boss-monster" json:"boss-monster" xml:"boss-monster"`
}

// 指定表名
func (ContentsGuide) TableName() string {
	return "ContentsGuideData.xml"
}

// 指定版本
func (ContentsGuide) TableVersion() string {
	return "0.5"
}


// ContentsGuideCategory 枚举类型定义
type ContentsGuideCategory string

const (
	ContentsGuideCategory_NONE ContentsGuideCategory = "none"
	ContentsGuideCategory_BOSS_MONSTER ContentsGuideCategory = "boss-monster"
	ContentsGuideCategory_CRAFT ContentsGuideCategory = "craft"
	ContentsGuideCategory_ACHIEVEMENT ContentsGuideCategory = "achievement"
	ContentsGuideCategory_DAILY_QUEST ContentsGuideCategory = "daily-quest"
	ContentsGuideCategory_FACTION_BATTLE ContentsGuideCategory = "faction-battle"
	ContentsGuideCategory_ARENA_MATCH ContentsGuideCategory = "arena-match"
)

func (t *ContentsGuideCategory) UnmarshalText(text []byte) error {
	*t = ContentsGuideCategory(string(text))
	return nil
}


// ContentsGuideBossMonster 子结构
type ContentsGuideBossMonster struct {
	BossId                   string `bns:"boss-id;required:true;max:0" json:"boss-id" xml:"boss-id,attr"`
	LinkedBossId             string `bns:"linked-boss-id;max:0" json:"linked-boss-id" xml:"linked-boss-id,attr"`
	BossDescription          string `bns:"boss-description;max:0" json:"boss-description" xml:"boss-description,attr"`
	BossPositionDescription  string `bns:"boss-position-description;max:0" json:"boss-position-description" xml:"boss-position-description,attr"`
	RewardSummary            string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
}

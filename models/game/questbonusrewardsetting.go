package game

import (
	"bnszs-data/models"
)

// Questbonusrewardsetting 模型
type Questbonusrewardsetting struct {
	models.Record
	Id                                       int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Quest                                    string `bns:"quest;required:true;max:0" json:"quest" xml:"quest,attr"`
	Reward                                   string `bns:"reward;required:true;max:0" json:"reward" xml:"reward,attr"`
	BasicQuota                               string `bns:"basic-quota;required:true;max:0" json:"basic-quota" xml:"basic-quota,attr"`
	ContentsReset                            []string `bns:"contents-reset;repeat:10;max:0" json:"contents-reset" xml:"contents-reset,attr"`
	QuestbonusrewardsettingSealedLevel       QuestbonusrewardsettingSealedLevel `bns:"sealed-level" json:"sealed-level" xml:"sealed-level"`
	QuestbonusrewardsettingDifficultyType    QuestbonusrewardsettingDifficultyType `bns:"difficulty-type" json:"difficulty-type" xml:"difficulty-type"`
	QuestbonusrewardsettingIgnoreDifficulty  QuestbonusrewardsettingIgnoreDifficulty `bns:"ignore-difficulty" json:"ignore-difficulty" xml:"ignore-difficulty"`
}

// 指定表名
func (Questbonusrewardsetting) TableName() string {
	return "QuestbonusrewardsettingData.xml"
}

// 指定版本
func (Questbonusrewardsetting) TableVersion() string {
	return "3.0"
}


// QuestbonusrewardsettingSealedLevel 子结构
type QuestbonusrewardsettingSealedLevel struct {
	SealedLevel  int8 `bns:"sealed-level;required:true;max:127" json:"sealed-level" xml:"sealed-level,attr"`
}

// QuestbonusrewardsettingDifficultyType 子结构
type QuestbonusrewardsettingDifficultyType struct {
	DifficultyType  QuestbonusrewardsettingDifficultyTypeDifficultyType `bns:"difficulty-type;required:true;max:0" json:"difficulty-type" xml:"difficulty-type,attr"`
}

// QuestbonusrewardsettingDifficultyTypeDifficultyType 枚举类型定义
type QuestbonusrewardsettingDifficultyTypeDifficultyType string

const (
	QuestbonusrewardsettingDifficultyTypeDifficultyType_NONE QuestbonusrewardsettingDifficultyTypeDifficultyType = "none"
	QuestbonusrewardsettingDifficultyTypeDifficultyType_EASY QuestbonusrewardsettingDifficultyTypeDifficultyType = "easy"
	QuestbonusrewardsettingDifficultyTypeDifficultyType_NORMAL QuestbonusrewardsettingDifficultyTypeDifficultyType = "normal"
	QuestbonusrewardsettingDifficultyTypeDifficultyType_HARD QuestbonusrewardsettingDifficultyTypeDifficultyType = "hard"
)

func (t *QuestbonusrewardsettingDifficultyTypeDifficultyType) UnmarshalText(text []byte) error {
	*t = QuestbonusrewardsettingDifficultyTypeDifficultyType(string(text))
	return nil
}


// QuestbonusrewardsettingIgnoreDifficulty 子结构
type QuestbonusrewardsettingIgnoreDifficulty struct {
}

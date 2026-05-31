package game

import (
	"bnszs-data/models"
)

// Challengelistreward 模型
type Challengelistreward struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher         ChallengelistrewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	RewardItem        []string `bns:"reward-item;repeat:6;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount   []int16 `bns:"reward-item-count;repeat:6;min:-32768;max:32767;default:1" json:"reward-item-count" xml:"reward-item-count,attr"`
	RewardMoney       int32 `bns:"reward-money;default:0" json:"reward-money" xml:"reward-money,attr"`
	RewardAccountExp  int32 `bns:"reward-account-exp;min:-2147483647;default:0" json:"reward-account-exp" xml:"reward-account-exp,attr"`
}

// 指定表名
func (Challengelistreward) TableName() string {
	return "ChallengelistrewardData.xml"
}

// 指定版本
func (Challengelistreward) TableVersion() string {
	return "1.1"
}


// ChallengelistrewardPublisher 枚举类型定义
type ChallengelistrewardPublisher string

const (
	ChallengelistrewardPublisher_NONE ChallengelistrewardPublisher = "NONE"
	ChallengelistrewardPublisher_NCK ChallengelistrewardPublisher = "NCK"
	ChallengelistrewardPublisher_NCA ChallengelistrewardPublisher = "NCA"
	ChallengelistrewardPublisher_NCJ ChallengelistrewardPublisher = "NCJ"
	ChallengelistrewardPublisher_NCT ChallengelistrewardPublisher = "NCT"
	ChallengelistrewardPublisher_INV ChallengelistrewardPublisher = "INV"
	ChallengelistrewardPublisher_TX ChallengelistrewardPublisher = "TX"
	ChallengelistrewardPublisher_NCK_NEO_GOLD ChallengelistrewardPublisher = "NCK_NEO_GOLD"
)

func (t *ChallengelistrewardPublisher) UnmarshalText(text []byte) error {
	*t = ChallengelistrewardPublisher(string(text))
	return nil
}


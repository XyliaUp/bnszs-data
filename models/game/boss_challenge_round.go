package game

import (
	"bnszs-data/models"
)

// BossChallengeRound 模型
type BossChallengeRound struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Round           int16 `bns:"round;key:true;required:true;min:1;max:32767" json:"round" xml:"round,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SpawnEffect     []string `bns:"spawn-effect;repeat:2;max:0" json:"spawn-effect" xml:"spawn-effect,attr"`
	BossSpawnDelay  string `bns:"boss-spawn-delay;min:-2147483647;default:0" json:"boss-spawn-delay" xml:"boss-spawn-delay,attr"`
}

// 指定表名
func (BossChallengeRound) TableName() string {
	return "BossChallengeRoundData.xml"
}

// 指定版本
func (BossChallengeRound) TableVersion() string {
	return "0.3"
}


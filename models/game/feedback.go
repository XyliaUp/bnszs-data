package game

import (
	"bnszs-data/models"
)

// Feedback 模型
type Feedback struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MaxScoreExceptBossNpc  int32 `bns:"max-score-except-boss-npc;default:0" json:"max-score-except-boss-npc" xml:"max-score-except-boss-npc,attr"`
	BossNpcKillCount       int8 `bns:"boss-npc-kill-count;min:1;max:8;default:1" json:"boss-npc-kill-count" xml:"boss-npc-kill-count,attr"`
	BossNpc                []string `bns:"boss-npc;repeat:8;max:0" json:"boss-npc" xml:"boss-npc,attr"`
	UseProgressInfoUi      bool `bns:"use-progress-info-ui;max:0;default:n" json:"use-progress-info-ui" xml:"use-progress-info-ui,attr"`
	UseSimpleResultUi      bool `bns:"use-simple-result-ui;max:0;default:n" json:"use-simple-result-ui" xml:"use-simple-result-ui,attr"`
	UseCombatSignalUi      bool `bns:"use-combat-signal-ui;max:0;default:n" json:"use-combat-signal-ui" xml:"use-combat-signal-ui,attr"`
	AttackDamageRank       string `bns:"attack-damage-rank;max:0" json:"attack-damage-rank" xml:"attack-damage-rank,attr"`
	ReceivedDamageRank     string `bns:"received-damage-rank;max:0" json:"received-damage-rank" xml:"received-damage-rank,attr"`
	AttackResponseRank     string `bns:"attack-response-rank;max:0" json:"attack-response-rank" xml:"attack-response-rank,attr"`
}

// 指定表名
func (Feedback) TableName() string {
	return "FeedbackData.xml"
}

// 指定版本
func (Feedback) TableVersion() string {
	return "5.0"
}


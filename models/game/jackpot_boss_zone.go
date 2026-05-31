package game

import (
	"bnszs-data/models"
)

// JackpotBossZone 模型
type JackpotBossZone struct {
	models.Record
	Id                           int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                         string `bns:"zone;max:0" json:"zone" xml:"zone,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	TransferJackpotPercent       int16 `bns:"transfer-jackpot-percent;max:100;default:0" json:"transfer-jackpot-percent" xml:"transfer-jackpot-percent,attr"`
	BossMaxFactionScore          int32 `bns:"boss-max-faction-score;max:1000000;default:0" json:"boss-max-faction-score" xml:"boss-max-faction-score,attr"`
	SpawnBossFactionScore        int32 `bns:"spawn-boss-faction-score;max:1000000;default:0" json:"spawn-boss-faction-score" xml:"spawn-boss-faction-score,attr"`
	BossNpcFaction1              string `bns:"boss-npc-faction-1;max:0" json:"boss-npc-faction-1" xml:"boss-npc-faction-1,attr"`
	BossNpcFaction2              string `bns:"boss-npc-faction-2;max:0" json:"boss-npc-faction-2" xml:"boss-npc-faction-2,attr"`
	DespawnForceFaction1         bool `bns:"despawn-force-faction-1;max:0;default:y" json:"despawn-force-faction-1" xml:"despawn-force-faction-1,attr"`
	RespawnAfterDespawnFaction1  bool `bns:"respawn-after-despawn-faction-1;max:0;default:n" json:"respawn-after-despawn-faction-1" xml:"respawn-after-despawn-faction-1,attr"`
	SpawnDelayFaction1           string `bns:"spawn-delay-faction-1;min:-2147483647;default:0" json:"spawn-delay-faction-1" xml:"spawn-delay-faction-1,attr"`
	DespawnForceFaction2         bool `bns:"despawn-force-faction-2;max:0;default:y" json:"despawn-force-faction-2" xml:"despawn-force-faction-2,attr"`
	RespawnAfterDespawnFaction2  bool `bns:"respawn-after-despawn-faction-2;max:0;default:n" json:"respawn-after-despawn-faction-2" xml:"respawn-after-despawn-faction-2,attr"`
	SpawnDelayFaction2           string `bns:"spawn-delay-faction-2;min:-2147483647;default:0" json:"spawn-delay-faction-2" xml:"spawn-delay-faction-2,attr"`
	AttractionQuest              []string `bns:"attraction-quest;repeat:5;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	UiFilterAttractionQuestOnly  bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	Name2                        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Desc                         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	UiTextGrade                  int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
}

// 指定表名
func (JackpotBossZone) TableName() string {
	return "JackpotBossZoneData.xml"
}

// 指定版本
func (JackpotBossZone) TableVersion() string {
	return "0.5"
}


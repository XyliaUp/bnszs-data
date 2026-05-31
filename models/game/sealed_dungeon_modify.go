package game

import (
	"bnszs-data/models"
)

// SealedDungeonModify 模型
type SealedDungeonModify struct {
	models.Record
	Id                                  int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	SealedLevel                         int8 `bns:"sealed-level;key:true;required:true;max:127" json:"sealed-level" xml:"sealed-level,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ModifyNpcExpPercent                 int16 `bns:"modify-npc-exp-percent;max:32767;default:0" json:"modify-npc-exp-percent" xml:"modify-npc-exp-percent,attr"`
	ModifyNpcSealedDungeonExpPercent    int16 `bns:"modify-npc-sealed-dungeon-exp-percent;max:32767;default:0" json:"modify-npc-sealed-dungeon-exp-percent" xml:"modify-npc-sealed-dungeon-exp-percent,attr"`
	ModifyClearSealedDungeonExpPercent  int32 `bns:"modify-clear-sealed-dungeon-exp-percent;default:0" json:"modify-clear-sealed-dungeon-exp-percent" xml:"modify-clear-sealed-dungeon-exp-percent,attr"`
	ModifyNpcImmuneBreakerCount         int8 `bns:"modify-npc-immune-breaker-count;max:127;default:0" json:"modify-npc-immune-breaker-count" xml:"modify-npc-immune-breaker-count,attr"`
	ModifyNpcImmuneBreakerInitDuration  string `bns:"modify-npc-immune-breaker-init-duration;default:0" json:"modify-npc-immune-breaker-init-duration" xml:"modify-npc-immune-breaker-init-duration,attr"`
	ModifySkillDuration                 int16 `bns:"modify-skill-duration;min:100;max:32767;default:100" json:"modify-skill-duration" xml:"modify-skill-duration,attr"`
	GimmickOptionFixed                  []string `bns:"gimmick-option-fixed;repeat:5;max:0" json:"gimmick-option-fixed" xml:"gimmick-option-fixed,attr"`
	GimmickOptionWeek1                  []string `bns:"gimmick-option-week-1;repeat:2;max:0" json:"gimmick-option-week-1" xml:"gimmick-option-week-1,attr"`
	GimmickOptionWeek2                  []string `bns:"gimmick-option-week-2;repeat:2;max:0" json:"gimmick-option-week-2" xml:"gimmick-option-week-2,attr"`
	GimmickOptionWeek3                  []string `bns:"gimmick-option-week-3;repeat:2;max:0" json:"gimmick-option-week-3" xml:"gimmick-option-week-3,attr"`
	GimmickOptionWeek4                  []string `bns:"gimmick-option-week-4;repeat:2;max:0" json:"gimmick-option-week-4" xml:"gimmick-option-week-4,attr"`
	GimmickOptionWeek5                  []string `bns:"gimmick-option-week-5;repeat:2;max:0" json:"gimmick-option-week-5" xml:"gimmick-option-week-5,attr"`
	TargetBossNpc                       []string `bns:"target-boss-npc;repeat:3;max:0" json:"target-boss-npc" xml:"target-boss-npc,attr"`
	BossNpcEffectWeek1                  []string `bns:"boss-npc-effect-week-1;repeat:5;max:0" json:"boss-npc-effect-week-1" xml:"boss-npc-effect-week-1,attr"`
	BossNpcEffectWeek2                  []string `bns:"boss-npc-effect-week-2;repeat:5;max:0" json:"boss-npc-effect-week-2" xml:"boss-npc-effect-week-2,attr"`
	BossNpcEffectWeek3                  []string `bns:"boss-npc-effect-week-3;repeat:5;max:0" json:"boss-npc-effect-week-3" xml:"boss-npc-effect-week-3,attr"`
	BossNpcEffectWeek4                  []string `bns:"boss-npc-effect-week-4;repeat:5;max:0" json:"boss-npc-effect-week-4" xml:"boss-npc-effect-week-4,attr"`
	BossNpcEffectWeek5                  []string `bns:"boss-npc-effect-week-5;repeat:5;max:0" json:"boss-npc-effect-week-5" xml:"boss-npc-effect-week-5,attr"`
	BossNpcEffectTooltipWeek1           string `bns:"boss-npc-effect-tooltip-week-1;max:90" json:"boss-npc-effect-tooltip-week-1" xml:"boss-npc-effect-tooltip-week-1,attr"`
	BossNpcEffectTooltipWeek2           string `bns:"boss-npc-effect-tooltip-week-2;max:90" json:"boss-npc-effect-tooltip-week-2" xml:"boss-npc-effect-tooltip-week-2,attr"`
	BossNpcEffectTooltipWeek3           string `bns:"boss-npc-effect-tooltip-week-3;max:90" json:"boss-npc-effect-tooltip-week-3" xml:"boss-npc-effect-tooltip-week-3,attr"`
	BossNpcEffectTooltipWeek4           string `bns:"boss-npc-effect-tooltip-week-4;max:90" json:"boss-npc-effect-tooltip-week-4" xml:"boss-npc-effect-tooltip-week-4,attr"`
	BossNpcEffectTooltipWeek5           string `bns:"boss-npc-effect-tooltip-week-5;max:90" json:"boss-npc-effect-tooltip-week-5" xml:"boss-npc-effect-tooltip-week-5,attr"`
	BossNpcEffectIconWeek1              string `bns:"boss-npc-effect-icon-week-1;max:0" json:"boss-npc-effect-icon-week-1" xml:"boss-npc-effect-icon-week-1,attr"`
	BossNpcEffectIconWeek2              string `bns:"boss-npc-effect-icon-week-2;max:0" json:"boss-npc-effect-icon-week-2" xml:"boss-npc-effect-icon-week-2,attr"`
	BossNpcEffectIconWeek3              string `bns:"boss-npc-effect-icon-week-3;max:0" json:"boss-npc-effect-icon-week-3" xml:"boss-npc-effect-icon-week-3,attr"`
	BossNpcEffectIconWeek4              string `bns:"boss-npc-effect-icon-week-4;max:0" json:"boss-npc-effect-icon-week-4" xml:"boss-npc-effect-icon-week-4,attr"`
	BossNpcEffectIconWeek5              string `bns:"boss-npc-effect-icon-week-5;max:0" json:"boss-npc-effect-icon-week-5" xml:"boss-npc-effect-icon-week-5,attr"`
	BossNpcEffectIconIndexWeek1         int16 `bns:"boss-npc-effect-icon-index-week-1;min:-32768;max:32767;default:0" json:"boss-npc-effect-icon-index-week-1" xml:"boss-npc-effect-icon-index-week-1,attr"`
	BossNpcEffectIconIndexWeek2         int16 `bns:"boss-npc-effect-icon-index-week-2;min:-32768;max:32767;default:0" json:"boss-npc-effect-icon-index-week-2" xml:"boss-npc-effect-icon-index-week-2,attr"`
	BossNpcEffectIconIndexWeek3         int16 `bns:"boss-npc-effect-icon-index-week-3;min:-32768;max:32767;default:0" json:"boss-npc-effect-icon-index-week-3" xml:"boss-npc-effect-icon-index-week-3,attr"`
	BossNpcEffectIconIndexWeek4         int16 `bns:"boss-npc-effect-icon-index-week-4;min:-32768;max:32767;default:0" json:"boss-npc-effect-icon-index-week-4" xml:"boss-npc-effect-icon-index-week-4,attr"`
	BossNpcEffectIconIndexWeek5         int16 `bns:"boss-npc-effect-icon-index-week-5;min:-32768;max:32767;default:0" json:"boss-npc-effect-icon-index-week-5" xml:"boss-npc-effect-icon-index-week-5,attr"`
	ContentsReset                       string `bns:"contents-reset;max:0" json:"contents-reset" xml:"contents-reset,attr"`
	UseLevelFirstClear                  bool `bns:"use-level-first-clear;max:0;default:n" json:"use-level-first-clear" xml:"use-level-first-clear,attr"`
	UseLevelFirstClearNextLevel         int8 `bns:"use-level-first-clear-next-level;min:-128;max:127;default:0" json:"use-level-first-clear-next-level" xml:"use-level-first-clear-next-level,attr"`
	DungeonId                           string `bns:"dungeon-id;max:0" json:"dungeon-id" xml:"dungeon-id,attr"`
	RewardSummary                       string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	ScrollBossImageset                  string `bns:"scroll-boss-imageset;max:256" json:"scroll-boss-imageset" xml:"scroll-boss-imageset,attr"`
	ScrollBossBackImageset              string `bns:"scroll-boss-back-imageset;max:256" json:"scroll-boss-back-imageset" xml:"scroll-boss-back-imageset,attr"`
	RecommendAttackPowerSealedDungeon   int16 `bns:"recommend-attack-power-sealed-dungeon;min:-32768;max:32767;default:0" json:"recommend-attack-power-sealed-dungeon" xml:"recommend-attack-power-sealed-dungeon,attr"`
	RecommendAliasSealedDungeon         string `bns:"recommend-alias-sealed-dungeon;max:0" json:"recommend-alias-sealed-dungeon" xml:"recommend-alias-sealed-dungeon,attr"`
	HideSkillDecal                      bool `bns:"hide-skill-decal;max:0;default:n" json:"hide-skill-decal" xml:"hide-skill-decal,attr"`
}

// 指定表名
func (SealedDungeonModify) TableName() string {
	return "SealedDungeonModifyData.xml"
}

// 指定版本
func (SealedDungeonModify) TableVersion() string {
	return "6.4"
}


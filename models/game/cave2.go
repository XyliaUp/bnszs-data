package game

import (
	"bnszs-data/models"
)

// Cave2 模型
type Cave2 struct {
	models.Record
	Id                                        int16 `bns:"id;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group                                     string `bns:"group;max:0" json:"group" xml:"group,attr"`
	Zone                                      []string `bns:"zone;repeat:16;max:0" json:"zone" xml:"zone,attr"`
	EnableHeartCount                          bool `bns:"enable-heart-count;max:0;default:n" json:"enable-heart-count" xml:"enable-heart-count,attr"`
	MaxInstantHeartCount                      int8 `bns:"max-instant-heart-count;min:-128;max:127;default:0" json:"max-instant-heart-count" xml:"max-instant-heart-count,attr"`
	PcMax                                     int16 `bns:"pc-max;max:12;default:0" json:"pc-max" xml:"pc-max,attr"`
	EnableSkillScore                          bool `bns:"enable-skill-score;max:0;default:n" json:"enable-skill-score" xml:"enable-skill-score,attr"`
	SkillScoreRecommendGearScore              int32 `bns:"skill-score-recommend-gear-score;min:-2147483647;default:0" json:"skill-score-recommend-gear-score" xml:"skill-score-recommend-gear-score,attr"`
	SkillScoreRecommendClearTimeStep          []string `bns:"skill-score-recommend-clear-time-step;repeat:5;min:-2147483647;default:0" json:"skill-score-recommend-clear-time-step" xml:"skill-score-recommend-clear-time-step,attr"`
	SkillScoreRecommendClearTimeBonus         []int16 `bns:"skill-score-recommend-clear-time-bonus;repeat:5;min:-32768;max:32767;default:0" json:"skill-score-recommend-clear-time-bonus" xml:"skill-score-recommend-clear-time-bonus,attr"`
	SkillScoreRecommandPartyMemberCountBonus  int16 `bns:"skill-score-recommand-party-member-count-bonus;min:-32768;max:32767;default:0" json:"skill-score-recommand-party-member-count-bonus" xml:"skill-score-recommand-party-member-count-bonus,attr"`
	SkillScoreRecommendHpStep                 []int32 `bns:"skill-score-recommend-hp-step;repeat:5;min:-2147483647;default:0" json:"skill-score-recommend-hp-step" xml:"skill-score-recommend-hp-step,attr"`
	SkillScoreRecommendHpBonus                []int16 `bns:"skill-score-recommend-hp-bonus;repeat:5;min:-32768;max:32767;default:0" json:"skill-score-recommend-hp-bonus" xml:"skill-score-recommend-hp-bonus,attr"`
	SkillScoreRecommendUseHeartCount          int16 `bns:"skill-score-recommend-use-heart-count;min:-32768;max:32767;default:0" json:"skill-score-recommend-use-heart-count" xml:"skill-score-recommend-use-heart-count,attr"`
	SkillScoreRecommendUseHeartCountBonus     int16 `bns:"skill-score-recommend-use-heart-count-bonus;min:-32768;max:32767;default:0" json:"skill-score-recommend-use-heart-count-bonus" xml:"skill-score-recommend-use-heart-count-bonus,attr"`
	SkillScoreRecommendUseItemPoint           int32 `bns:"skill-score-recommend-use-item-point;min:-2147483647;default:0" json:"skill-score-recommend-use-item-point" xml:"skill-score-recommend-use-item-point,attr"`
	SkillScoreRecommendUseItemBonus           int16 `bns:"skill-score-recommend-use-item-bonus;min:-32768;max:32767;default:0" json:"skill-score-recommend-use-item-bonus" xml:"skill-score-recommend-use-item-bonus,attr"`
	SkillScoreBossNpc                         string `bns:"skill-score-boss-npc;max:0" json:"skill-score-boss-npc" xml:"skill-score-boss-npc,attr"`
	SkillScoreBossNpcBonus                    int16 `bns:"skill-score-boss-npc-bonus;min:-32768;max:32767;default:0" json:"skill-score-boss-npc-bonus" xml:"skill-score-boss-npc-bonus,attr"`
	AttractionQuest                           []string `bns:"attraction-quest;repeat:5;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	UiFilterAttractionQuestOnly               bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	RespawnConfirmText                        string `bns:"respawn-confirm-text;max:0" json:"respawn-confirm-text" xml:"respawn-confirm-text,attr"`
	EscapeCaveConfirmText                     string `bns:"escape-cave-confirm-text;max:0" json:"escape-cave-confirm-text" xml:"escape-cave-confirm-text,attr"`
	UiTextGrade                               int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	Cave2Name2                                string `bns:"cave2-name2;required:true;max:0" json:"cave2-name2" xml:"cave2-name2,attr"`
	Cave2Desc                                 string `bns:"cave2-desc;required:true;max:0" json:"cave2-desc" xml:"cave2-desc,attr"`
	ArenaEntranceZone                         string `bns:"arena-entrance-zone;max:0" json:"arena-entrance-zone" xml:"arena-entrance-zone,attr"`
	ArenaMinimap                              string `bns:"arena-minimap;max:70" json:"arena-minimap" xml:"arena-minimap,attr"`
	ArenaDisableZonePhase                     bool `bns:"arena-disable-zone-phase;max:0;default:n" json:"arena-disable-zone-phase" xml:"arena-disable-zone-phase,attr"`
	RequiredLevel                             int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                      int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	QuestForIgnoringRequiredLevel             string `bns:"quest-for-ignoring-required-level;max:0" json:"quest-for-ignoring-required-level" xml:"quest-for-ignoring-required-level,attr"`
	GsItemBladeMaster                         string `bns:"gs-item-blade-master;required:true;max:0" json:"gs-item-blade-master" xml:"gs-item-blade-master,attr"`
	GsItemKungFuFighter                       string `bns:"gs-item-kung-fu-fighter;required:true;max:0" json:"gs-item-kung-fu-fighter" xml:"gs-item-kung-fu-fighter,attr"`
	GsItemForceMaster                         string `bns:"gs-item-force-master;required:true;max:0" json:"gs-item-force-master" xml:"gs-item-force-master,attr"`
	GsItemDestroyer                           string `bns:"gs-item-destroyer;required:true;max:0" json:"gs-item-destroyer" xml:"gs-item-destroyer,attr"`
	GsItemSummoner                            string `bns:"gs-item-summoner;required:true;max:0" json:"gs-item-summoner" xml:"gs-item-summoner,attr"`
	GsItemAssassin                            string `bns:"gs-item-assassin;required:true;max:0" json:"gs-item-assassin" xml:"gs-item-assassin,attr"`
	GsItemSwordMaster                         string `bns:"gs-item-sword-master;required:true;max:0" json:"gs-item-sword-master" xml:"gs-item-sword-master,attr"`
	GsItemWarlock                             string `bns:"gs-item-warlock;required:true;max:0" json:"gs-item-warlock" xml:"gs-item-warlock,attr"`
	GsItemSoulFighter                         string `bns:"gs-item-soul-fighter;required:true;max:0" json:"gs-item-soul-fighter" xml:"gs-item-soul-fighter,attr"`
	GsItemShooter                             string `bns:"gs-item-shooter;required:true;max:0" json:"gs-item-shooter" xml:"gs-item-shooter,attr"`
	GsItemWarrior                             string `bns:"gs-item-warrior;required:true;max:0" json:"gs-item-warrior" xml:"gs-item-warrior,attr"`
	GsItemArcher                              string `bns:"gs-item-archer;required:true;max:0" json:"gs-item-archer" xml:"gs-item-archer,attr"`
	GsItemSpearMaster                         string `bns:"gs-item-spear-master;required:true;max:0" json:"gs-item-spear-master" xml:"gs-item-spear-master,attr"`
	GsItemThunderer                           string `bns:"gs-item-thunderer;required:true;max:0" json:"gs-item-thunderer" xml:"gs-item-thunderer,attr"`
	GsItemDualBlader                          string `bns:"gs-item-dual-blader;required:true;max:0" json:"gs-item-dual-blader" xml:"gs-item-dual-blader,attr"`
	GsItemBard                                string `bns:"gs-item-bard;required:true;max:0" json:"gs-item-bard" xml:"gs-item-bard,attr"`
	RecommendAttackPower                      int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon                        string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	RewardSummary                             string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	RecommandLevelMin                         int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax                         int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin                  int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax                  int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	DisplayQuests                             []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	Tactic                                    string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias                            string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
}

// 指定表名
func (Cave2) TableName() string {
	return "Cave2Data.xml"
}

// 指定版本
func (Cave2) TableVersion() string {
	return "0.37"
}


package game

import (
	"bnszs-data/models"
)

// Dungeon 模型
type Dungeon struct {
	models.Record
	Id                                                      int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                                                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DungeonType                                             DungeonDungeonType `bns:"dungeon-type;max:0;default:unbind" json:"dungeon-type" xml:"dungeon-type,attr"`
	Group                                                   string `bns:"group;max:0" json:"group" xml:"group,attr"`
	ZoneNeutral                                             []string `bns:"zone-neutral;repeat:2;max:0" json:"zone-neutral" xml:"zone-neutral,attr"`
	Zone                                                    []string `bns:"zone;repeat:9;max:0" json:"zone" xml:"zone,attr"`
	ZoneMissionStep                                         []int8 `bns:"zone-mission-step;repeat:9;max:16;default:0" json:"zone-mission-step" xml:"zone-mission-step,attr"`
	Feedback                                                string `bns:"feedback;max:0" json:"feedback" xml:"feedback,attr"`
	ArenaEntranceZone                                       string `bns:"arena-entrance-zone;max:0" json:"arena-entrance-zone" xml:"arena-entrance-zone,attr"`
	RequiredLevel                                           int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                                    int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest                                  []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck                             DungeonRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	EnableHeartCount                                        bool `bns:"enable-heart-count;max:0;default:n" json:"enable-heart-count" xml:"enable-heart-count,attr"`
	MaxInstantHeartCountDifficultyType                      []int8 `bns:"max-instant-heart-count-difficulty-type;repeat:3;min:-128;max:127;default:0" json:"max-instant-heart-count-difficulty-type" xml:"max-instant-heart-count-difficulty-type,attr"`
	GsItemBladeMaster                                       string `bns:"gs-item-blade-master;required:true;max:0" json:"gs-item-blade-master" xml:"gs-item-blade-master,attr"`
	GsItemBladeMasterHard                                   string `bns:"gs-item-blade-master-hard;required:true;max:0" json:"gs-item-blade-master-hard" xml:"gs-item-blade-master-hard,attr"`
	GsItemBladeMasterEasy                                   string `bns:"gs-item-blade-master-easy;required:true;max:0" json:"gs-item-blade-master-easy" xml:"gs-item-blade-master-easy,attr"`
	GsItemKungFuFighter                                     string `bns:"gs-item-kung-fu-fighter;required:true;max:0" json:"gs-item-kung-fu-fighter" xml:"gs-item-kung-fu-fighter,attr"`
	GsItemKungFuFighterHard                                 string `bns:"gs-item-kung-fu-fighter-hard;required:true;max:0" json:"gs-item-kung-fu-fighter-hard" xml:"gs-item-kung-fu-fighter-hard,attr"`
	GsItemKungFuFighterEasy                                 string `bns:"gs-item-kung-fu-fighter-easy;required:true;max:0" json:"gs-item-kung-fu-fighter-easy" xml:"gs-item-kung-fu-fighter-easy,attr"`
	GsItemForceMaster                                       string `bns:"gs-item-force-master;required:true;max:0" json:"gs-item-force-master" xml:"gs-item-force-master,attr"`
	GsItemForceMasterHard                                   string `bns:"gs-item-force-master-hard;required:true;max:0" json:"gs-item-force-master-hard" xml:"gs-item-force-master-hard,attr"`
	GsItemForceMasterEasy                                   string `bns:"gs-item-force-master-easy;required:true;max:0" json:"gs-item-force-master-easy" xml:"gs-item-force-master-easy,attr"`
	GsItemDestroyer                                         string `bns:"gs-item-destroyer;required:true;max:0" json:"gs-item-destroyer" xml:"gs-item-destroyer,attr"`
	GsItemDestroyerHard                                     string `bns:"gs-item-destroyer-hard;required:true;max:0" json:"gs-item-destroyer-hard" xml:"gs-item-destroyer-hard,attr"`
	GsItemDestroyerEasy                                     string `bns:"gs-item-destroyer-easy;required:true;max:0" json:"gs-item-destroyer-easy" xml:"gs-item-destroyer-easy,attr"`
	GsItemSummoner                                          string `bns:"gs-item-summoner;required:true;max:0" json:"gs-item-summoner" xml:"gs-item-summoner,attr"`
	GsItemSummonerHard                                      string `bns:"gs-item-summoner-hard;required:true;max:0" json:"gs-item-summoner-hard" xml:"gs-item-summoner-hard,attr"`
	GsItemSummonerEasy                                      string `bns:"gs-item-summoner-easy;required:true;max:0" json:"gs-item-summoner-easy" xml:"gs-item-summoner-easy,attr"`
	GsItemAssassin                                          string `bns:"gs-item-assassin;required:true;max:0" json:"gs-item-assassin" xml:"gs-item-assassin,attr"`
	GsItemAssassinHard                                      string `bns:"gs-item-assassin-hard;required:true;max:0" json:"gs-item-assassin-hard" xml:"gs-item-assassin-hard,attr"`
	GsItemAssassinEasy                                      string `bns:"gs-item-assassin-easy;required:true;max:0" json:"gs-item-assassin-easy" xml:"gs-item-assassin-easy,attr"`
	GsItemSwordMaster                                       string `bns:"gs-item-sword-master;required:true;max:0" json:"gs-item-sword-master" xml:"gs-item-sword-master,attr"`
	GsItemSwordMasterHard                                   string `bns:"gs-item-sword-master-hard;required:true;max:0" json:"gs-item-sword-master-hard" xml:"gs-item-sword-master-hard,attr"`
	GsItemSwordMasterEasy                                   string `bns:"gs-item-sword-master-easy;required:true;max:0" json:"gs-item-sword-master-easy" xml:"gs-item-sword-master-easy,attr"`
	GsItemWarlock                                           string `bns:"gs-item-warlock;required:true;max:0" json:"gs-item-warlock" xml:"gs-item-warlock,attr"`
	GsItemWarlockHard                                       string `bns:"gs-item-warlock-hard;required:true;max:0" json:"gs-item-warlock-hard" xml:"gs-item-warlock-hard,attr"`
	GsItemWarlockEasy                                       string `bns:"gs-item-warlock-easy;required:true;max:0" json:"gs-item-warlock-easy" xml:"gs-item-warlock-easy,attr"`
	GsItemSoulFighter                                       string `bns:"gs-item-soul-fighter;required:true;max:0" json:"gs-item-soul-fighter" xml:"gs-item-soul-fighter,attr"`
	GsItemSoulFighterHard                                   string `bns:"gs-item-soul-fighter-hard;required:true;max:0" json:"gs-item-soul-fighter-hard" xml:"gs-item-soul-fighter-hard,attr"`
	GsItemSoulFighterEasy                                   string `bns:"gs-item-soul-fighter-easy;required:true;max:0" json:"gs-item-soul-fighter-easy" xml:"gs-item-soul-fighter-easy,attr"`
	GsItemShooter                                           string `bns:"gs-item-shooter;required:true;max:0" json:"gs-item-shooter" xml:"gs-item-shooter,attr"`
	GsItemShooterHard                                       string `bns:"gs-item-shooter-hard;required:true;max:0" json:"gs-item-shooter-hard" xml:"gs-item-shooter-hard,attr"`
	GsItemShooterEasy                                       string `bns:"gs-item-shooter-easy;required:true;max:0" json:"gs-item-shooter-easy" xml:"gs-item-shooter-easy,attr"`
	GsItemWarrior                                           string `bns:"gs-item-warrior;required:true;max:0" json:"gs-item-warrior" xml:"gs-item-warrior,attr"`
	GsItemWarriorHard                                       string `bns:"gs-item-warrior-hard;required:true;max:0" json:"gs-item-warrior-hard" xml:"gs-item-warrior-hard,attr"`
	GsItemWarriorEasy                                       string `bns:"gs-item-warrior-easy;required:true;max:0" json:"gs-item-warrior-easy" xml:"gs-item-warrior-easy,attr"`
	GsItemArcher                                            string `bns:"gs-item-archer;required:true;max:0" json:"gs-item-archer" xml:"gs-item-archer,attr"`
	GsItemArcherHard                                        string `bns:"gs-item-archer-hard;required:true;max:0" json:"gs-item-archer-hard" xml:"gs-item-archer-hard,attr"`
	GsItemArcherEasy                                        string `bns:"gs-item-archer-easy;required:true;max:0" json:"gs-item-archer-easy" xml:"gs-item-archer-easy,attr"`
	GsItemSpearMaster                                       string `bns:"gs-item-spear-master;required:true;max:0" json:"gs-item-spear-master" xml:"gs-item-spear-master,attr"`
	GsItemSpearMasterHard                                   string `bns:"gs-item-spear-master-hard;required:true;max:0" json:"gs-item-spear-master-hard" xml:"gs-item-spear-master-hard,attr"`
	GsItemSpearMasterEasy                                   string `bns:"gs-item-spear-master-easy;required:true;max:0" json:"gs-item-spear-master-easy" xml:"gs-item-spear-master-easy,attr"`
	GsItemThunderer                                         string `bns:"gs-item-thunderer;required:true;max:0" json:"gs-item-thunderer" xml:"gs-item-thunderer,attr"`
	GsItemThundererHard                                     string `bns:"gs-item-thunderer-hard;required:true;max:0" json:"gs-item-thunderer-hard" xml:"gs-item-thunderer-hard,attr"`
	GsItemThundererEasy                                     string `bns:"gs-item-thunderer-easy;required:true;max:0" json:"gs-item-thunderer-easy" xml:"gs-item-thunderer-easy,attr"`
	GsItemDualBlader                                        string `bns:"gs-item-dual-blader;required:true;max:0" json:"gs-item-dual-blader" xml:"gs-item-dual-blader,attr"`
	GsItemDualBladerHard                                    string `bns:"gs-item-dual-blader-hard;required:true;max:0" json:"gs-item-dual-blader-hard" xml:"gs-item-dual-blader-hard,attr"`
	GsItemDualBladerEasy                                    string `bns:"gs-item-dual-blader-easy;required:true;max:0" json:"gs-item-dual-blader-easy" xml:"gs-item-dual-blader-easy,attr"`
	GsItemBard                                              string `bns:"gs-item-bard;required:true;max:0" json:"gs-item-bard" xml:"gs-item-bard,attr"`
	GsItemBardHard                                          string `bns:"gs-item-bard-hard;required:true;max:0" json:"gs-item-bard-hard" xml:"gs-item-bard-hard,attr"`
	GsItemBardEasy                                          string `bns:"gs-item-bard-easy;required:true;max:0" json:"gs-item-bard-easy" xml:"gs-item-bard-easy,attr"`
	ApplyContentsBanId                                      int8 `bns:"apply-contents-ban-id;min:-128;max:127;default:0" json:"apply-contents-ban-id" xml:"apply-contents-ban-id,attr"`
	PcMax                                                   int16 `bns:"pc-max;max:6;default:0" json:"pc-max" xml:"pc-max,attr"`
	IgnorePartyDifficultyType                               bool `bns:"ignore-party-difficulty-type;max:0;default:n" json:"ignore-party-difficulty-type" xml:"ignore-party-difficulty-type,attr"`
	NpcForStep                                              []string `bns:"npc-for-step;repeat:9;max:0" json:"npc-for-step" xml:"npc-for-step,attr"`
	PcSpawnForStep                                          []int16 `bns:"pc-spawn-for-step;repeat:9;min:-32768;max:32767;default:0" json:"pc-spawn-for-step" xml:"pc-spawn-for-step,attr"`
	MoneyForStep                                            []int32 `bns:"money-for-step;repeat:9;default:0" json:"money-for-step" xml:"money-for-step,attr"`
	ItemForStep                                             []string `bns:"item-for-step;repeat:9;max:0" json:"item-for-step" xml:"item-for-step,attr"`
	ItemCountForStep                                        []int16 `bns:"item-count-for-step;repeat:9;max:1000;default:0" json:"item-count-for-step" xml:"item-count-for-step,attr"`
	QuestForStep                                            []string `bns:"quest-for-step;repeat:9;max:0" json:"quest-for-step" xml:"quest-for-step,attr"`
	Quest                                                   string `bns:"quest;max:0" json:"quest" xml:"quest,attr"`
	DungeonQuestDifficultyType                              []string `bns:"dungeon-quest-difficulty-type;repeat:3;max:0" json:"dungeon-quest-difficulty-type" xml:"dungeon-quest-difficulty-type,attr"`
	EffectPcDifficultyType                                  []string `bns:"effect-pc-difficulty-type;repeat:3;max:0" json:"effect-pc-difficulty-type" xml:"effect-pc-difficulty-type,attr"`
	EffectNpcDifficultyType                                 []string `bns:"effect-npc-difficulty-type;repeat:3;max:0" json:"effect-npc-difficulty-type" xml:"effect-npc-difficulty-type,attr"`
	EnableSkillScore                                        bool `bns:"enable-skill-score;max:0;default:n" json:"enable-skill-score" xml:"enable-skill-score,attr"`
	SkillScoreRecommendGearScore                            int32 `bns:"skill-score-recommend-gear-score;min:-2147483647;default:0" json:"skill-score-recommend-gear-score" xml:"skill-score-recommend-gear-score,attr"`
	SkillScoreRecommendClearTimeStep                        []string `bns:"skill-score-recommend-clear-time-step;repeat:5;min:-2147483647;default:0" json:"skill-score-recommend-clear-time-step" xml:"skill-score-recommend-clear-time-step,attr"`
	SkillScoreRecommendClearTimeBonus                       []int16 `bns:"skill-score-recommend-clear-time-bonus;repeat:5;min:-32768;max:32767;default:0" json:"skill-score-recommend-clear-time-bonus" xml:"skill-score-recommend-clear-time-bonus,attr"`
	SkillScoreRecommandPartyMemberCountBonusDifficultyType  []int16 `bns:"skill-score-recommand-party-member-count-bonus-difficulty-type;repeat:3;min:-32768;max:32767;default:0" json:"skill-score-recommand-party-member-count-bonus-difficulty-type" xml:"skill-score-recommand-party-member-count-bonus-difficulty-type,attr"`
	SkillScoreRecommendHpStep                               []int32 `bns:"skill-score-recommend-hp-step;repeat:5;min:-2147483647;default:0" json:"skill-score-recommend-hp-step" xml:"skill-score-recommend-hp-step,attr"`
	SkillScoreRecommendHpBonus                              []int16 `bns:"skill-score-recommend-hp-bonus;repeat:5;min:-32768;max:32767;default:0" json:"skill-score-recommend-hp-bonus" xml:"skill-score-recommend-hp-bonus,attr"`
	SkillScoreRecommendUseHeartCount                        int16 `bns:"skill-score-recommend-use-heart-count;min:-32768;max:32767;default:0" json:"skill-score-recommend-use-heart-count" xml:"skill-score-recommend-use-heart-count,attr"`
	SkillScoreRecommendUseHeartCountBonus                   int16 `bns:"skill-score-recommend-use-heart-count-bonus;min:-32768;max:32767;default:0" json:"skill-score-recommend-use-heart-count-bonus" xml:"skill-score-recommend-use-heart-count-bonus,attr"`
	SkillScoreRecommendUseItemPoint                         int32 `bns:"skill-score-recommend-use-item-point;min:-2147483647;default:0" json:"skill-score-recommend-use-item-point" xml:"skill-score-recommend-use-item-point,attr"`
	SkillScoreRecommendUseItemBonus                         int16 `bns:"skill-score-recommend-use-item-bonus;min:-32768;max:32767;default:0" json:"skill-score-recommend-use-item-bonus" xml:"skill-score-recommend-use-item-bonus,attr"`
	SkillScoreBossNpc                                       string `bns:"skill-score-boss-npc;max:0" json:"skill-score-boss-npc" xml:"skill-score-boss-npc,attr"`
	SkillScoreBossNpcBonus                                  int16 `bns:"skill-score-boss-npc-bonus;min:-32768;max:32767;default:0" json:"skill-score-boss-npc-bonus" xml:"skill-score-boss-npc-bonus,attr"`
	AttractionQuest                                         []string `bns:"attraction-quest;repeat:10;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	UiFilterAttractionQuestOnly                             bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	RespawnConfirmText                                      string `bns:"respawn-confirm-text;max:0" json:"respawn-confirm-text" xml:"respawn-confirm-text,attr"`
	EscapeCaveConfirmText                                   string `bns:"escape-cave-confirm-text;max:0" json:"escape-cave-confirm-text" xml:"escape-cave-confirm-text,attr"`
	UiTextGrade                                             int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	DungeonName2                                            string `bns:"dungeon-name2;required:true;max:0" json:"dungeon-name2" xml:"dungeon-name2,attr"`
	DungeonDesc                                             string `bns:"dungeon-desc;required:true;max:0" json:"dungeon-desc" xml:"dungeon-desc,attr"`
	FactionBattleField                                      bool `bns:"faction-battle-field;max:0;default:n" json:"faction-battle-field" xml:"faction-battle-field,attr"`
	ArenaMinimap                                            string `bns:"arena-minimap;max:256" json:"arena-minimap" xml:"arena-minimap,attr"`
	RecommendAttackPowerEasy                                int16 `bns:"recommend-attack-power-easy;max:9999;default:0" json:"recommend-attack-power-easy" xml:"recommend-attack-power-easy,attr"`
	RecommendAttackPowerNormal                              int16 `bns:"recommend-attack-power-normal;max:9999;default:0" json:"recommend-attack-power-normal" xml:"recommend-attack-power-normal,attr"`
	RecommendAttackPowerHard                                int16 `bns:"recommend-attack-power-hard;max:9999;default:0" json:"recommend-attack-power-hard" xml:"recommend-attack-power-hard,attr"`
	StandardGearWeaponEasy                                  string `bns:"standard-gear-weapon-easy;required:true;max:0" json:"standard-gear-weapon-easy" xml:"standard-gear-weapon-easy,attr"`
	StandardGearWeaponNormal                                string `bns:"standard-gear-weapon-normal;required:true;max:0" json:"standard-gear-weapon-normal" xml:"standard-gear-weapon-normal,attr"`
	StandardGearWeaponHard                                  string `bns:"standard-gear-weapon-hard;required:true;max:0" json:"standard-gear-weapon-hard" xml:"standard-gear-weapon-hard,attr"`
	UseDifficultyNormal                                     bool `bns:"use-difficulty-normal;max:0;default:n" json:"use-difficulty-normal" xml:"use-difficulty-normal,attr"`
	UseDifficultyHard                                       bool `bns:"use-difficulty-hard;max:0;default:n" json:"use-difficulty-hard" xml:"use-difficulty-hard,attr"`
	RewardSummary                                           string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	RecommandLevelMin                                       int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax                                       int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin                                int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax                                int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	DisplayQuests                                           []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	TacticNormal                                            string `bns:"tactic-normal;max:0" json:"tactic-normal" xml:"tactic-normal,attr"`
	TacticHard                                              string `bns:"tactic-hard;max:0" json:"tactic-hard" xml:"tactic-hard,attr"`
	TacticEasy                                              string `bns:"tactic-easy;max:0" json:"tactic-easy" xml:"tactic-easy,attr"`
	RecommendAliasNormal                                    string `bns:"recommend-alias-normal;max:0" json:"recommend-alias-normal" xml:"recommend-alias-normal,attr"`
	RecommendAliasHard                                      string `bns:"recommend-alias-hard;max:0" json:"recommend-alias-hard" xml:"recommend-alias-hard,attr"`
	RecommendAliasEasy                                      string `bns:"recommend-alias-easy;max:0" json:"recommend-alias-easy" xml:"recommend-alias-easy,attr"`
	BossUiExtendDistance                                    bool `bns:"boss-ui-extend-distance;max:0;default:n" json:"boss-ui-extend-distance" xml:"boss-ui-extend-distance,attr"`
	BossNpcAlias                                            []string `bns:"boss-npc-alias;repeat:8;max:0" json:"boss-npc-alias" xml:"boss-npc-alias,attr"`
	BossNpcSection                                          []string `bns:"boss-npc-section;repeat:8;max:0" json:"boss-npc-section" xml:"boss-npc-section,attr"`
	DungeonChallengeRewardMinCombatPower                    int32 `bns:"dungeon-challenge-reward-min-combat-power;min:-2147483647;default:0" json:"dungeon-challenge-reward-min-combat-power" xml:"dungeon-challenge-reward-min-combat-power,attr"`
	DungeonChallengeRewardRecommendCombatPower              int32 `bns:"dungeon-challenge-reward-recommend-combat-power;min:-2147483647;default:0" json:"dungeon-challenge-reward-recommend-combat-power" xml:"dungeon-challenge-reward-recommend-combat-power,attr"`
	DungeonChallengeRewardIntervalCount                     int16 `bns:"dungeon-challenge-reward-interval-count;max:32767;default:0" json:"dungeon-challenge-reward-interval-count" xml:"dungeon-challenge-reward-interval-count,attr"`
	DungeonChallengeRewardNpc                               string `bns:"dungeon-challenge-reward-npc;max:0" json:"dungeon-challenge-reward-npc" xml:"dungeon-challenge-reward-npc,attr"`
	DungeonNone                                             DungeonNone `bns:"none" json:"none" xml:"none"`
	DungeonNormal                                           DungeonNormal `bns:"normal" json:"normal" xml:"normal"`
	DungeonSealed                                           DungeonSealed `bns:"sealed" json:"sealed" xml:"sealed"`
	DungeonWave                                             DungeonWave `bns:"wave" json:"wave" xml:"wave"`
}

// 指定表名
func (Dungeon) TableName() string {
	return "DungeonData.xml"
}

// 指定版本
func (Dungeon) TableVersion() string {
	return "10.0"
}


// DungeonDungeonType 枚举类型定义
type DungeonDungeonType string

const (
	DungeonDungeonType_UNBIND DungeonDungeonType = "unbind"
	DungeonDungeonType_BIND DungeonDungeonType = "bind"
)

func (t *DungeonDungeonType) UnmarshalText(text []byte) error {
	*t = DungeonDungeonType(string(text))
	return nil
}


// DungeonRequiredPrecedingQuestCheck 枚举类型定义
type DungeonRequiredPrecedingQuestCheck string

const (
	DungeonRequiredPrecedingQuestCheck_AND DungeonRequiredPrecedingQuestCheck = "and"
	DungeonRequiredPrecedingQuestCheck_OR DungeonRequiredPrecedingQuestCheck = "or"
)

func (t *DungeonRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = DungeonRequiredPrecedingQuestCheck(string(text))
	return nil
}


// DungeonNone 子结构
type DungeonNone struct {
}

// DungeonNormal 子结构
type DungeonNormal struct {
}

// DungeonSealed 子结构
type DungeonSealed struct {
	MaxSealedLevel            int8 `bns:"max-sealed-level;min:-128;max:127;default:0" json:"max-sealed-level" xml:"max-sealed-level,attr"`
	ModifyData                string `bns:"modify-data;required:true;max:0" json:"modify-data" xml:"modify-data,attr"`
	BindQuota                 string `bns:"bind-quota;max:0" json:"bind-quota" xml:"bind-quota,attr"`
	ThemeVersion              int16 `bns:"theme-version;min:-32768;max:32767;default:0" json:"theme-version" xml:"theme-version,attr"`
	ThemeArenaEntranceZone    string `bns:"theme-arena-entrance-zone;max:0" json:"theme-arena-entrance-zone" xml:"theme-arena-entrance-zone,attr"`
	GimmickWeekStartDateTime  string `bns:"gimmick-week-start-date-time;max:0" json:"gimmick-week-start-date-time" xml:"gimmick-week-start-date-time,attr"`
	UiScrollSlotIndex         int8 `bns:"ui-scroll-slot-index;min:-128;max:127;default:0" json:"ui-scroll-slot-index" xml:"ui-scroll-slot-index,attr"`
}

// DungeonWave 子结构
type DungeonWave struct {
	MaxWave          int8 `bns:"max-wave;required:true;max:127" json:"max-wave" xml:"max-wave,attr"`
	EntranceQuota    string `bns:"entrance-quota;max:0" json:"entrance-quota" xml:"entrance-quota,attr"`
	RewardBoxDataId  int16 `bns:"reward-box-data-id;min:-32768;max:32767;default:0" json:"reward-box-data-id" xml:"reward-box-data-id,attr"`
	RewardDataId     int16 `bns:"reward-data-id;min:-32768;max:32767;default:0" json:"reward-data-id" xml:"reward-data-id,attr"`
	ContentsReset    string `bns:"contents-reset;max:0" json:"contents-reset" xml:"contents-reset,attr"`
}

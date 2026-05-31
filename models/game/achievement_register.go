package game

import (
	"bnszs-data/models"
)

// AchievementRegister 模型
type AchievementRegister struct {
	models.Record
	Alias                                                             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Id                                                                int16 `bns:"id;key:true;required:true;min:1;max:10000" json:"id" xml:"id,attr"`
	Job                                                               models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Version                                                           int16 `bns:"version;required:true;min:1;max:100" json:"version" xml:"version,attr"`
	MaxValue                                                          int32 `bns:"max-value;min:-2147483647;default:0" json:"max-value" xml:"max-value,attr"`
	ForNewbieCare                                                     bool `bns:"for-newbie-care;max:0;default:n" json:"for-newbie-care" xml:"for-newbie-care,attr"`
	Persistant                                                        bool `bns:"persistant;max:0;default:n" json:"persistant" xml:"persistant,attr"`
	IncrementFromClient                                               bool `bns:"increment-from-client;max:0;default:n" json:"increment-from-client" xml:"increment-from-client,attr"`
	Achievement                                                       []string `bns:"achievement;repeat:8;max:0" json:"achievement" xml:"achievement,attr"`
	RegisterName                                                      string `bns:"register-name;max:0" json:"register-name" xml:"register-name,attr"`
	AchievementRegisterNull                                           AchievementRegisterNull `bns:"null" json:"null" xml:"null"`
	AchievementRegisterKillBossNpc                                    AchievementRegisterKillBossNpc `bns:"kill-boss-npc" json:"kill-boss-npc" xml:"kill-boss-npc"`
	AchievementRegisterKillNpc                                        AchievementRegisterKillNpc `bns:"kill-npc" json:"kill-npc" xml:"kill-npc"`
	AchievementRegisterKillPc                                         AchievementRegisterKillPc `bns:"kill-pc" json:"kill-pc" xml:"kill-pc"`
	AchievementRegisterEquipItemBrandN                                AchievementRegisterEquipItemBrandN `bns:"equip-item-brand-n" json:"equip-item-brand-n" xml:"equip-item-brand-n"`
	AchievementRegisterEquipItemN                                     AchievementRegisterEquipItemN `bns:"equip-item-n" json:"equip-item-n" xml:"equip-item-n"`
	AchievementRegisterUseGrocery                                     AchievementRegisterUseGrocery `bns:"use-grocery" json:"use-grocery" xml:"use-grocery"`
	AchievementRegisterUseGroceryN                                    AchievementRegisterUseGroceryN `bns:"use-grocery-n" json:"use-grocery-n" xml:"use-grocery-n"`
	AchievementRegisterUseGroceryBrandN                               AchievementRegisterUseGroceryBrandN `bns:"use-grocery-brand-n" json:"use-grocery-brand-n" xml:"use-grocery-brand-n"`
	AchievementRegisterTime                                           AchievementRegisterTime `bns:"time" json:"time" xml:"time"`
	AchievementRegisterUseSkillToNpc                                  AchievementRegisterUseSkillToNpc `bns:"use-skill-to-npc" json:"use-skill-to-npc" xml:"use-skill-to-npc"`
	AchievementRegisterDefendNpcSkill                                 AchievementRegisterDefendNpcSkill `bns:"defend-npc-skill" json:"defend-npc-skill" xml:"defend-npc-skill"`
	AchievementRegisterPcExhaustion                                   AchievementRegisterPcExhaustion `bns:"pc-exhaustion" json:"pc-exhaustion" xml:"pc-exhaustion"`
	AchievementRegisterPcDead                                         AchievementRegisterPcDead `bns:"pc-dead" json:"pc-dead" xml:"pc-dead"`
	AchievementRegisterUseGadgetToNpc                                 AchievementRegisterUseGadgetToNpc `bns:"use-gadget-to-npc" json:"use-gadget-to-npc" xml:"use-gadget-to-npc"`
	AchievementRegisterQuestComplete                                  AchievementRegisterQuestComplete `bns:"quest-complete" json:"quest-complete" xml:"quest-complete"`
	AchievementRegisterQuestCompleteCount                             AchievementRegisterQuestCompleteCount `bns:"quest-complete-count" json:"quest-complete-count" xml:"quest-complete-count"`
	AchievementRegisterTendencyQuestCompleteCount                     AchievementRegisterTendencyQuestCompleteCount `bns:"tendency-quest-complete-count" json:"tendency-quest-complete-count" xml:"tendency-quest-complete-count"`
	AchievementRegisterDuelWinCount                                   AchievementRegisterDuelWinCount `bns:"duel-win-count" json:"duel-win-count" xml:"duel-win-count"`
	AchievementRegisterDuelGrade                                      AchievementRegisterDuelGrade `bns:"duel-grade" json:"duel-grade" xml:"duel-grade"`
	AchievementRegisterManipulateEnv                                  AchievementRegisterManipulateEnv `bns:"manipulate-env" json:"manipulate-env" xml:"manipulate-env"`
	AchievementRegisterExchangeFactionScoreCount                      AchievementRegisterExchangeFactionScoreCount `bns:"exchange-faction-score-count" json:"exchange-faction-score-count" xml:"exchange-faction-score-count"`
	AchievementRegisterTeleportCount                                  AchievementRegisterTeleportCount `bns:"teleport-count" json:"teleport-count" xml:"teleport-count"`
	AchievementRegisterHelpRestoration                                AchievementRegisterHelpRestoration `bns:"help-restoration" json:"help-restoration" xml:"help-restoration"`
	AchievementRegisterHelpResurrect                                  AchievementRegisterHelpResurrect `bns:"help-resurrect" json:"help-resurrect" xml:"help-resurrect"`
	AchievementRegisterGetContributionCount                           AchievementRegisterGetContributionCount `bns:"get-contribution-count" json:"get-contribution-count" xml:"get-contribution-count"`
	AchievementRegisterGetContributionScore                           AchievementRegisterGetContributionScore `bns:"get-contribution-score" json:"get-contribution-score" xml:"get-contribution-score"`
	AchievementRegisterGiveFactionScoreToRefiner                      AchievementRegisterGiveFactionScoreToRefiner `bns:"give-faction-score-to-refiner" json:"give-faction-score-to-refiner" xml:"give-faction-score-to-refiner"`
	AchievementRegisterDuelBotChallengeFinishedFloor                  AchievementRegisterDuelBotChallengeFinishedFloor `bns:"duel-bot-challenge-finished-floor" json:"duel-bot-challenge-finished-floor" xml:"duel-bot-challenge-finished-floor"`
	AchievementRegisterAccumulateFieldPlayPointBySimpleTendencyQuest  AchievementRegisterAccumulateFieldPlayPointBySimpleTendencyQuest `bns:"accumulate-field-play-point-by-simple-tendency-quest" json:"accumulate-field-play-point-by-simple-tendency-quest" xml:"accumulate-field-play-point-by-simple-tendency-quest"`
	AchievementRegisterAccumulateFactionScore                         AchievementRegisterAccumulateFactionScore `bns:"accumulate-faction-score" json:"accumulate-faction-score" xml:"accumulate-faction-score"`
	AchievementRegisterGrowthItem                                     AchievementRegisterGrowthItem `bns:"growth-item" json:"growth-item" xml:"growth-item"`
	AchievementRegisterAttachEquipGemPiece                            AchievementRegisterAttachEquipGemPiece `bns:"attach-equip-gem-piece" json:"attach-equip-gem-piece" xml:"attach-equip-gem-piece"`
	AchievementRegisterDecomposeItem                                  AchievementRegisterDecomposeItem `bns:"decompose-item" json:"decompose-item" xml:"decompose-item"`
	AchievementRegisterDecomposeItemN                                 AchievementRegisterDecomposeItemN `bns:"decompose-item-n" json:"decompose-item-n" xml:"decompose-item-n"`
	AchievementRegisterDecomposeItemEquipTypeN                        AchievementRegisterDecomposeItemEquipTypeN `bns:"decompose-item-equip-type-n" json:"decompose-item-equip-type-n" xml:"decompose-item-equip-type-n"`
	AchievementRegisterDecomposeItemWeaponGemLevelN                   AchievementRegisterDecomposeItemWeaponGemLevelN `bns:"decompose-item-weapon-gem-level-n" json:"decompose-item-weapon-gem-level-n" xml:"decompose-item-weapon-gem-level-n"`
	AchievementRegisterAttachGemToWeapon                              AchievementRegisterAttachGemToWeapon `bns:"attach-gem-to-weapon" json:"attach-gem-to-weapon" xml:"attach-gem-to-weapon"`
	AchievementRegisterAttachGemToWeaponN                             AchievementRegisterAttachGemToWeaponN `bns:"attach-gem-to-weapon-n" json:"attach-gem-to-weapon-n" xml:"attach-gem-to-weapon-n"`
	AchievementRegisterAwakeningItem                                  AchievementRegisterAwakeningItem `bns:"awakening-item" json:"awakening-item" xml:"awakening-item"`
	AchievementRegisterTransformItemBrand                             AchievementRegisterTransformItemBrand `bns:"transform-item-brand" json:"transform-item-brand" xml:"transform-item-brand"`
	AchievementRegisterTransformItem                                  AchievementRegisterTransformItem `bns:"transform-item" json:"transform-item" xml:"transform-item"`
	AchievementRegisterZeroDurability                                 AchievementRegisterZeroDurability `bns:"zero-durability" json:"zero-durability" xml:"zero-durability"`
	AchievementRegisterRepairItem                                     AchievementRegisterRepairItem `bns:"repair-item" json:"repair-item" xml:"repair-item"`
	AchievementRegisterCheckCombinationCount                          AchievementRegisterCheckCombinationCount `bns:"check-combination-count" json:"check-combination-count" xml:"check-combination-count"`
	AchievementRegisterCompleteStarWords                              AchievementRegisterCompleteStarWords `bns:"complete-star-words" json:"complete-star-words" xml:"complete-star-words"`
	AchievementRegisterDetachPostAttachmentCount                      AchievementRegisterDetachPostAttachmentCount `bns:"detach-post-attachment-count" json:"detach-post-attachment-count" xml:"detach-post-attachment-count"`
	AchievementRegisterDetachPostAttachmentMoney                      AchievementRegisterDetachPostAttachmentMoney `bns:"detach-post-attachment-money" json:"detach-post-attachment-money" xml:"detach-post-attachment-money"`
	AchievementRegisterDetachPostAttachmentItem                       AchievementRegisterDetachPostAttachmentItem `bns:"detach-post-attachment-item" json:"detach-post-attachment-item" xml:"detach-post-attachment-item"`
	AchievementRegisterDetachPostAttachmentItemN                      AchievementRegisterDetachPostAttachmentItemN `bns:"detach-post-attachment-item-n" json:"detach-post-attachment-item-n" xml:"detach-post-attachment-item-n"`
	AchievementRegisterTakeCraftCount                                 AchievementRegisterTakeCraftCount `bns:"take-craft-count" json:"take-craft-count" xml:"take-craft-count"`
	AchievementRegisterTakeCraftItem                                  AchievementRegisterTakeCraftItem `bns:"take-craft-item" json:"take-craft-item" xml:"take-craft-item"`
	AchievementRegisterTakeCraftItemN                                 AchievementRegisterTakeCraftItemN `bns:"take-craft-item-n" json:"take-craft-item-n" xml:"take-craft-item-n"`
	AchievementRegisterInventorySize                                  AchievementRegisterInventorySize `bns:"inventory-size" json:"inventory-size" xml:"inventory-size"`
	AchievementRegisterWardrobeSize                                   AchievementRegisterWardrobeSize `bns:"wardrobe-size" json:"wardrobe-size" xml:"wardrobe-size"`
	AchievementRegisterDepotSize                                      AchievementRegisterDepotSize `bns:"depot-size" json:"depot-size" xml:"depot-size"`
	AchievementRegisterDepository2Size                                AchievementRegisterDepository2Size `bns:"depository-2-size" json:"depository-2-size" xml:"depository-2-size"`
	AchievementRegisterPcLevel                                        AchievementRegisterPcLevel `bns:"pc-level" json:"pc-level" xml:"pc-level"`
	AchievementRegisterPcMasteryLevel                                 AchievementRegisterPcMasteryLevel `bns:"pc-mastery-level" json:"pc-mastery-level" xml:"pc-mastery-level"`
	AchievementRegisterClientOnly                                     AchievementRegisterClientOnly `bns:"client-only" json:"client-only" xml:"client-only"`
	AchievementRegisterPartyBattleWinCount                            AchievementRegisterPartyBattleWinCount `bns:"party-battle-win-count" json:"party-battle-win-count" xml:"party-battle-win-count"`
	AchievementRegisterPartyBattleChallengeCount                      AchievementRegisterPartyBattleChallengeCount `bns:"party-battle-challenge-count" json:"party-battle-challenge-count" xml:"party-battle-challenge-count"`
	AchievementRegisterPartyBattleGrade                               AchievementRegisterPartyBattleGrade `bns:"party-battle-grade" json:"party-battle-grade" xml:"party-battle-grade"`
	AchievementRegisterLeadTheBallGoalInCount                         AchievementRegisterLeadTheBallGoalInCount `bns:"lead-the-ball-goal-in-count" json:"lead-the-ball-goal-in-count" xml:"lead-the-ball-goal-in-count"`
	AchievementRegisterSkillTrainingSubjectComplete                   AchievementRegisterSkillTrainingSubjectComplete `bns:"skill-training-subject-complete" json:"skill-training-subject-complete" xml:"skill-training-subject-complete"`
	AchievementRegisterDisposeItemBuyPriceRequiredPoint               AchievementRegisterDisposeItemBuyPriceRequiredPoint `bns:"dispose-item-buy-price-required-point" json:"dispose-item-buy-price-required-point" xml:"dispose-item-buy-price-required-point"`
	AchievementRegisterAccumulatePartyBattlePointByPartyBattleField   AchievementRegisterAccumulatePartyBattlePointByPartyBattleField `bns:"accumulate-party-battle-point-by-party-battle-field" json:"accumulate-party-battle-point-by-party-battle-field" xml:"accumulate-party-battle-point-by-party-battle-field"`
	AchievementRegisterAcquireFishCount                               AchievementRegisterAcquireFishCount `bns:"acquire-fish-count" json:"acquire-fish-count" xml:"acquire-fish-count"`
	AchievementRegisterAcquireSpecificFishCount                       AchievementRegisterAcquireSpecificFishCount `bns:"acquire-specific-fish-count" json:"acquire-specific-fish-count" xml:"acquire-specific-fish-count"`
	AchievementRegisterAcquireFishSizeCount                           AchievementRegisterAcquireFishSizeCount `bns:"acquire-fish-size-count" json:"acquire-fish-size-count" xml:"acquire-fish-size-count"`
	AchievementRegisterAcquireFishGradeCount                          AchievementRegisterAcquireFishGradeCount `bns:"acquire-fish-grade-count" json:"acquire-fish-grade-count" xml:"acquire-fish-grade-count"`
	AchievementRegisterAcquireFishSizeGradeCount                      AchievementRegisterAcquireFishSizeGradeCount `bns:"acquire-fish-size-grade-count" json:"acquire-fish-size-grade-count" xml:"acquire-fish-size-grade-count"`
	AchievementRegisterAccumulateLifeContentsPointByFishing           AchievementRegisterAccumulateLifeContentsPointByFishing `bns:"accumulate-life-contents-point-by-fishing" json:"accumulate-life-contents-point-by-fishing" xml:"accumulate-life-contents-point-by-fishing"`
	AchievementRegisterHyperRacingGameParticipation                   AchievementRegisterHyperRacingGameParticipation `bns:"hyper-racing-game-participation" json:"hyper-racing-game-participation" xml:"hyper-racing-game-participation"`
	AchievementRegisterHyperRacingGameFinish                          AchievementRegisterHyperRacingGameFinish `bns:"hyper-racing-game-finish" json:"hyper-racing-game-finish" xml:"hyper-racing-game-finish"`
	AchievementRegisterHyperRacingGameRecord                          AchievementRegisterHyperRacingGameRecord `bns:"hyper-racing-game-record" json:"hyper-racing-game-record" xml:"hyper-racing-game-record"`
	AchievementRegisterFinishFeedback                                 AchievementRegisterFinishFeedback `bns:"finish-feedback" json:"finish-feedback" xml:"finish-feedback"`
	AchievementRegisterDuelNpcChallengeFinishedFloor                  AchievementRegisterDuelNpcChallengeFinishedFloor `bns:"duel-npc-challenge-finished-floor" json:"duel-npc-challenge-finished-floor" xml:"duel-npc-challenge-finished-floor"`
}

// 指定表名
func (AchievementRegister) TableName() string {
	return "AchievementRegisterData.xml"
}

// 指定版本
func (AchievementRegister) TableVersion() string {
	return "5.1"
}


// AchievementRegisterNull 子结构
type AchievementRegisterNull struct {
}

// AchievementRegisterKillBossNpc 子结构
type AchievementRegisterKillBossNpc struct {
	BossNpc              []string `bns:"boss-npc;required:true;repeat:8;max:0" json:"boss-npc" xml:"boss-npc,attr"`
	FirstAttacker        bool `bns:"first-attacker;max:0;default:n" json:"first-attacker" xml:"first-attacker,attr"`
	LastAttacker         bool `bns:"last-attacker;max:0;default:n" json:"last-attacker" xml:"last-attacker,attr"`
	MaxLevel             int8 `bns:"max-level;min:-128;max:127;default:0" json:"max-level" xml:"max-level,attr"`
	TeamBroadcast        bool `bns:"team-broadcast;max:0;default:n" json:"team-broadcast" xml:"team-broadcast,attr"`
	DifficultyType       AchievementRegisterKillBossNpcDifficultyType `bns:"difficulty-type;max:0;default:none" json:"difficulty-type" xml:"difficulty-type,attr"`
	PartyMemberMinCount  int8 `bns:"party-member-min-count;min:-128;max:127;default:0" json:"party-member-min-count" xml:"party-member-min-count,attr"`
	PartyMemberMaxCount  int8 `bns:"party-member-max-count;min:-128;max:127;default:0" json:"party-member-max-count" xml:"party-member-max-count,attr"`
	PartySameJob         bool `bns:"party-same-job;max:0;default:n" json:"party-same-job" xml:"party-same-job,attr"`
	MinSealedLevel       int8 `bns:"min-sealed-level;min:-128;max:127;default:0" json:"min-sealed-level" xml:"min-sealed-level,attr"`
	MinSealedLevelOp     AchievementRegisterKillBossNpcMinSealedLevelOp `bns:"min-sealed-level-op;max:0;default:none" json:"min-sealed-level-op" xml:"min-sealed-level-op,attr"`
	MaxSealedLevel       int8 `bns:"max-sealed-level;min:-128;max:127;default:0" json:"max-sealed-level" xml:"max-sealed-level,attr"`
	MaxSealedLevelOp     AchievementRegisterKillBossNpcMaxSealedLevelOp `bns:"max-sealed-level-op;max:0;default:none" json:"max-sealed-level-op" xml:"max-sealed-level-op,attr"`
}

// AchievementRegisterKillBossNpcDifficultyType 枚举类型定义
type AchievementRegisterKillBossNpcDifficultyType string

const (
	AchievementRegisterKillBossNpcDifficultyType_NONE AchievementRegisterKillBossNpcDifficultyType = "none"
	AchievementRegisterKillBossNpcDifficultyType_EASY AchievementRegisterKillBossNpcDifficultyType = "easy"
	AchievementRegisterKillBossNpcDifficultyType_NORMAL AchievementRegisterKillBossNpcDifficultyType = "normal"
	AchievementRegisterKillBossNpcDifficultyType_HARD AchievementRegisterKillBossNpcDifficultyType = "hard"
)

func (t *AchievementRegisterKillBossNpcDifficultyType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterKillBossNpcDifficultyType(string(text))
	return nil
}


// AchievementRegisterKillBossNpcMinSealedLevelOp 枚举类型定义
type AchievementRegisterKillBossNpcMinSealedLevelOp string

const (
	AchievementRegisterKillBossNpcMinSealedLevelOp_NONE AchievementRegisterKillBossNpcMinSealedLevelOp = "none"
	AchievementRegisterKillBossNpcMinSealedLevelOp_OR_MORE AchievementRegisterKillBossNpcMinSealedLevelOp = "or-more"
	AchievementRegisterKillBossNpcMinSealedLevelOp_OR_LESS AchievementRegisterKillBossNpcMinSealedLevelOp = "or-less"
	AchievementRegisterKillBossNpcMinSealedLevelOp_OVER AchievementRegisterKillBossNpcMinSealedLevelOp = "over"
	AchievementRegisterKillBossNpcMinSealedLevelOp_UNDER AchievementRegisterKillBossNpcMinSealedLevelOp = "under"
	AchievementRegisterKillBossNpcMinSealedLevelOp_EQUAL AchievementRegisterKillBossNpcMinSealedLevelOp = "equal"
)

func (t *AchievementRegisterKillBossNpcMinSealedLevelOp) UnmarshalText(text []byte) error {
	*t = AchievementRegisterKillBossNpcMinSealedLevelOp(string(text))
	return nil
}


// AchievementRegisterKillBossNpcMaxSealedLevelOp 枚举类型定义
type AchievementRegisterKillBossNpcMaxSealedLevelOp string

const (
	AchievementRegisterKillBossNpcMaxSealedLevelOp_NONE AchievementRegisterKillBossNpcMaxSealedLevelOp = "none"
	AchievementRegisterKillBossNpcMaxSealedLevelOp_OR_MORE AchievementRegisterKillBossNpcMaxSealedLevelOp = "or-more"
	AchievementRegisterKillBossNpcMaxSealedLevelOp_OR_LESS AchievementRegisterKillBossNpcMaxSealedLevelOp = "or-less"
	AchievementRegisterKillBossNpcMaxSealedLevelOp_OVER AchievementRegisterKillBossNpcMaxSealedLevelOp = "over"
	AchievementRegisterKillBossNpcMaxSealedLevelOp_UNDER AchievementRegisterKillBossNpcMaxSealedLevelOp = "under"
	AchievementRegisterKillBossNpcMaxSealedLevelOp_EQUAL AchievementRegisterKillBossNpcMaxSealedLevelOp = "equal"
)

func (t *AchievementRegisterKillBossNpcMaxSealedLevelOp) UnmarshalText(text []byte) error {
	*t = AchievementRegisterKillBossNpcMaxSealedLevelOp(string(text))
	return nil
}


// AchievementRegisterKillNpc 子结构
type AchievementRegisterKillNpc struct {
	Npc      []string `bns:"npc;repeat:8;max:0" json:"npc" xml:"npc,attr"`
	Faction  string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
}

// AchievementRegisterKillPc 子结构
type AchievementRegisterKillPc struct {
	Faction     string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	Race        models.RaceSeq `bns:"race;max:0;default:race-none" json:"race" xml:"race,attr"`
	TargetJob   models.JobSeq `bns:"target-job;max:0;default:job-none" json:"target-job" xml:"target-job,attr"`
	AboveLevel  int8 `bns:"above-level;min:-128;max:127;default:0" json:"above-level" xml:"above-level,attr"`
	BelowLevel  int8 `bns:"below-level;min:-128;max:127;default:0" json:"below-level" xml:"below-level,attr"`
}

// AchievementRegisterEquipItemBrandN 子结构
type AchievementRegisterEquipItemBrandN struct {
	ItemBrand     []string `bns:"item-brand;repeat:8;max:0" json:"item-brand" xml:"item-brand,attr"`
	EquipType     AchievementRegisterEquipItemBrandNEquipType `bns:"equip-type;repeat:8;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
	ItemMinLevel  []int8 `bns:"item-min-level;repeat:8;min:-128;max:127;default:0" json:"item-min-level" xml:"item-min-level,attr"`
	SlotName      []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterEquipItemBrandNEquipType 枚举类型定义
type AchievementRegisterEquipItemBrandNEquipType string

const (
	AchievementRegisterEquipItemBrandNEquipType_NONE AchievementRegisterEquipItemBrandNEquipType = "none"
	AchievementRegisterEquipItemBrandNEquipType_WEAPON AchievementRegisterEquipItemBrandNEquipType = "weapon"
	AchievementRegisterEquipItemBrandNEquipType_COSTUME AchievementRegisterEquipItemBrandNEquipType = "costume"
	AchievementRegisterEquipItemBrandNEquipType_EARRING AchievementRegisterEquipItemBrandNEquipType = "earring"
	AchievementRegisterEquipItemBrandNEquipType_EYEGLASS AchievementRegisterEquipItemBrandNEquipType = "eyeglass"
	AchievementRegisterEquipItemBrandNEquipType_HAT AchievementRegisterEquipItemBrandNEquipType = "hat"
	AchievementRegisterEquipItemBrandNEquipType_RING AchievementRegisterEquipItemBrandNEquipType = "ring"
	AchievementRegisterEquipItemBrandNEquipType_NECKLACE AchievementRegisterEquipItemBrandNEquipType = "necklace"
	AchievementRegisterEquipItemBrandNEquipType_GEM_1 AchievementRegisterEquipItemBrandNEquipType = "gem-1"
	AchievementRegisterEquipItemBrandNEquipType_GEM_2 AchievementRegisterEquipItemBrandNEquipType = "gem-2"
	AchievementRegisterEquipItemBrandNEquipType_GEM_3 AchievementRegisterEquipItemBrandNEquipType = "gem-3"
	AchievementRegisterEquipItemBrandNEquipType_GEM_4 AchievementRegisterEquipItemBrandNEquipType = "gem-4"
	AchievementRegisterEquipItemBrandNEquipType_GEM_5 AchievementRegisterEquipItemBrandNEquipType = "gem-5"
	AchievementRegisterEquipItemBrandNEquipType_GEM_6 AchievementRegisterEquipItemBrandNEquipType = "gem-6"
	AchievementRegisterEquipItemBrandNEquipType_GEM_7 AchievementRegisterEquipItemBrandNEquipType = "gem-7"
	AchievementRegisterEquipItemBrandNEquipType_GEM_8 AchievementRegisterEquipItemBrandNEquipType = "gem-8"
	AchievementRegisterEquipItemBrandNEquipType_ATTACH AchievementRegisterEquipItemBrandNEquipType = "attach"
	AchievementRegisterEquipItemBrandNEquipType_BELT AchievementRegisterEquipItemBrandNEquipType = "belt"
	AchievementRegisterEquipItemBrandNEquipType_BRACELET AchievementRegisterEquipItemBrandNEquipType = "bracelet"
	AchievementRegisterEquipItemBrandNEquipType_SOUL AchievementRegisterEquipItemBrandNEquipType = "soul"
	AchievementRegisterEquipItemBrandNEquipType_SOUL_2 AchievementRegisterEquipItemBrandNEquipType = "soul-2"
	AchievementRegisterEquipItemBrandNEquipType_GLOVES AchievementRegisterEquipItemBrandNEquipType = "gloves"
	AchievementRegisterEquipItemBrandNEquipType_PET_1 AchievementRegisterEquipItemBrandNEquipType = "pet-1"
	AchievementRegisterEquipItemBrandNEquipType_PET_2 AchievementRegisterEquipItemBrandNEquipType = "pet-2"
	AchievementRegisterEquipItemBrandNEquipType_RUNE_1 AchievementRegisterEquipItemBrandNEquipType = "rune-1"
	AchievementRegisterEquipItemBrandNEquipType_RUNE_2 AchievementRegisterEquipItemBrandNEquipType = "rune-2"
	AchievementRegisterEquipItemBrandNEquipType_NOVA AchievementRegisterEquipItemBrandNEquipType = "nova"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_1_PREMIUM AchievementRegisterEquipItemBrandNEquipType = "badge-1-premium"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_2_PREMIUM AchievementRegisterEquipItemBrandNEquipType = "badge-2-premium"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_3_PREMIUM AchievementRegisterEquipItemBrandNEquipType = "badge-3-premium"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_1_NORMAL AchievementRegisterEquipItemBrandNEquipType = "badge-1-normal"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_2_NORMAL AchievementRegisterEquipItemBrandNEquipType = "badge-2-normal"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_3_NORMAL AchievementRegisterEquipItemBrandNEquipType = "badge-3-normal"
	AchievementRegisterEquipItemBrandNEquipType_BADGE_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "badge-appearance"
	AchievementRegisterEquipItemBrandNEquipType_VEHICLE AchievementRegisterEquipItemBrandNEquipType = "vehicle"
	AchievementRegisterEquipItemBrandNEquipType_NORMAL_STATE_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "normal-state-appearance"
	AchievementRegisterEquipItemBrandNEquipType_IDLE_STATE_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "idle-state-appearance"
	AchievementRegisterEquipItemBrandNEquipType_CHATTING_SYMBOL AchievementRegisterEquipItemBrandNEquipType = "chatting-symbol"
	AchievementRegisterEquipItemBrandNEquipType_PORTRAIT_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "portrait-appearance"
	AchievementRegisterEquipItemBrandNEquipType_HYPERMOVE_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "hypermove-appearance"
	AchievementRegisterEquipItemBrandNEquipType_NAME_PLATE_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "name-plate-appearance"
	AchievementRegisterEquipItemBrandNEquipType_SPEECH_BUBBLE_APPEARANCE AchievementRegisterEquipItemBrandNEquipType = "speech-bubble-appearance"
	AchievementRegisterEquipItemBrandNEquipType_TALK_SOCIAL AchievementRegisterEquipItemBrandNEquipType = "talk-social"
	AchievementRegisterEquipItemBrandNEquipType_ARMLET_1 AchievementRegisterEquipItemBrandNEquipType = "armlet-1"
	AchievementRegisterEquipItemBrandNEquipType_ARMLET_2 AchievementRegisterEquipItemBrandNEquipType = "armlet-2"
)

func (t *AchievementRegisterEquipItemBrandNEquipType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterEquipItemBrandNEquipType(string(text))
	return nil
}


// AchievementRegisterEquipItemN 子结构
type AchievementRegisterEquipItemN struct {
	Item      []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	SlotName  []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterUseGrocery 子结构
type AchievementRegisterUseGrocery struct {
	Item  []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
}

// AchievementRegisterUseGroceryN 子结构
type AchievementRegisterUseGroceryN struct {
	Item      []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	SlotName  []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterUseGroceryBrandN 子结构
type AchievementRegisterUseGroceryBrandN struct {
	ItemBrand  []string `bns:"item-brand;repeat:8;max:0" json:"item-brand" xml:"item-brand,attr"`
	SlotName   []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterTime 子结构
type AchievementRegisterTime struct {
}

// AchievementRegisterUseSkillToNpc 子结构
type AchievementRegisterUseSkillToNpc struct {
	SkillId  []int32 `bns:"skill-id;repeat:8;min:-2147483647;default:0" json:"skill-id" xml:"skill-id,attr"`
	Npc      []string `bns:"npc;repeat:4;max:0" json:"npc" xml:"npc,attr"`
}

// AchievementRegisterDefendNpcSkill 子结构
type AchievementRegisterDefendNpcSkill struct {
	NpcSkill  string `bns:"npc-skill;required:true;max:0" json:"npc-skill" xml:"npc-skill,attr"`
	SkillId   []int32 `bns:"skill-id;repeat:8;min:-2147483647;default:0" json:"skill-id" xml:"skill-id,attr"`
}

// AchievementRegisterPcExhaustion 子结构
type AchievementRegisterPcExhaustion struct {
}

// AchievementRegisterPcDead 子结构
type AchievementRegisterPcDead struct {
}

// AchievementRegisterUseGadgetToNpc 子结构
type AchievementRegisterUseGadgetToNpc struct {
	Gadget  string `bns:"gadget;required:true;max:0" json:"gadget" xml:"gadget,attr"`
	Npc     string `bns:"npc;required:true;max:0" json:"npc" xml:"npc,attr"`
}

// AchievementRegisterQuestComplete 子结构
type AchievementRegisterQuestComplete struct {
	Quest  string `bns:"quest;required:true;max:0" json:"quest" xml:"quest,attr"`
}

// AchievementRegisterQuestCompleteCount 子结构
type AchievementRegisterQuestCompleteCount struct {
	ResetType           AchievementRegisterQuestCompleteCountResetType `bns:"reset-type;max:0;default:none" json:"reset-type" xml:"reset-type,attr"`
	ResetByAcquireTime  AchievementRegisterQuestCompleteCountResetByAcquireTime `bns:"reset-by-acquire-time;max:0;default:none" json:"reset-by-acquire-time" xml:"reset-by-acquire-time,attr"`
}

// AchievementRegisterQuestCompleteCountResetType 枚举类型定义
type AchievementRegisterQuestCompleteCountResetType string

const (
	AchievementRegisterQuestCompleteCountResetType_NONE AchievementRegisterQuestCompleteCountResetType = "none"
	AchievementRegisterQuestCompleteCountResetType_DAILY AchievementRegisterQuestCompleteCountResetType = "daily"
	AchievementRegisterQuestCompleteCountResetType_WEEKLY AchievementRegisterQuestCompleteCountResetType = "weekly"
	AchievementRegisterQuestCompleteCountResetType_MONTHLY AchievementRegisterQuestCompleteCountResetType = "monthly"
)

func (t *AchievementRegisterQuestCompleteCountResetType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterQuestCompleteCountResetType(string(text))
	return nil
}


// AchievementRegisterQuestCompleteCountResetByAcquireTime 枚举类型定义
type AchievementRegisterQuestCompleteCountResetByAcquireTime string

const (
	AchievementRegisterQuestCompleteCountResetByAcquireTime_NONE AchievementRegisterQuestCompleteCountResetByAcquireTime = "none"
	AchievementRegisterQuestCompleteCountResetByAcquireTime_DAILY AchievementRegisterQuestCompleteCountResetByAcquireTime = "daily"
	AchievementRegisterQuestCompleteCountResetByAcquireTime_WEEKLY AchievementRegisterQuestCompleteCountResetByAcquireTime = "weekly"
)

func (t *AchievementRegisterQuestCompleteCountResetByAcquireTime) UnmarshalText(text []byte) error {
	*t = AchievementRegisterQuestCompleteCountResetByAcquireTime(string(text))
	return nil
}


// AchievementRegisterTendencyQuestCompleteCount 子结构
type AchievementRegisterTendencyQuestCompleteCount struct {
	RequiredAttraction  string `bns:"required-attraction;required:true;max:0" json:"required-attraction" xml:"required-attraction,attr"`
	TendencyId          int8 `bns:"tendency-id;required:true;max:3" json:"tendency-id" xml:"tendency-id,attr"`
}

// AchievementRegisterDuelWinCount 子结构
type AchievementRegisterDuelWinCount struct {
	DuelType  AchievementRegisterDuelWinCountDuelType `bns:"duel-type;max:0;default:none" json:"duel-type" xml:"duel-type,attr"`
}

// AchievementRegisterDuelWinCountDuelType 枚举类型定义
type AchievementRegisterDuelWinCountDuelType string

const (
	AchievementRegisterDuelWinCountDuelType_NONE AchievementRegisterDuelWinCountDuelType = "none"
	AchievementRegisterDuelWinCountDuelType_SOLO AchievementRegisterDuelWinCountDuelType = "solo"
	AchievementRegisterDuelWinCountDuelType_TEAM AchievementRegisterDuelWinCountDuelType = "team"
)

func (t *AchievementRegisterDuelWinCountDuelType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterDuelWinCountDuelType(string(text))
	return nil
}


// AchievementRegisterDuelGrade 子结构
type AchievementRegisterDuelGrade struct {
	DuelType  AchievementRegisterDuelGradeDuelType `bns:"duel-type;max:0;default:none" json:"duel-type" xml:"duel-type,attr"`
}

// AchievementRegisterDuelGradeDuelType 枚举类型定义
type AchievementRegisterDuelGradeDuelType string

const (
	AchievementRegisterDuelGradeDuelType_NONE AchievementRegisterDuelGradeDuelType = "none"
	AchievementRegisterDuelGradeDuelType_SOLO AchievementRegisterDuelGradeDuelType = "solo"
	AchievementRegisterDuelGradeDuelType_TEAM AchievementRegisterDuelGradeDuelType = "team"
)

func (t *AchievementRegisterDuelGradeDuelType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterDuelGradeDuelType(string(text))
	return nil
}


// AchievementRegisterManipulateEnv 子结构
type AchievementRegisterManipulateEnv struct {
	Env2       []string `bns:"env2;repeat:8;max:0" json:"env2" xml:"env2,attr"`
	Env2State  AchievementRegisterManipulateEnvEnv2State `bns:"env2-state;repeat:8;max:0;default:none" json:"env2-state" xml:"env2-state,attr"`
}

// AchievementRegisterManipulateEnvEnv2State 枚举类型定义
type AchievementRegisterManipulateEnvEnv2State string

const (
	AchievementRegisterManipulateEnvEnv2State_NONE AchievementRegisterManipulateEnvEnv2State = "none"
	AchievementRegisterManipulateEnvEnv2State_OPEN AchievementRegisterManipulateEnvEnv2State = "open"
	AchievementRegisterManipulateEnvEnv2State_CLOSE AchievementRegisterManipulateEnvEnv2State = "close"
	AchievementRegisterManipulateEnvEnv2State_EMPTY AchievementRegisterManipulateEnvEnv2State = "empty"
	AchievementRegisterManipulateEnvEnv2State_STEP_1 AchievementRegisterManipulateEnvEnv2State = "step-1"
	AchievementRegisterManipulateEnvEnv2State_STEP_2 AchievementRegisterManipulateEnvEnv2State = "step-2"
	AchievementRegisterManipulateEnvEnv2State_STEP_3 AchievementRegisterManipulateEnvEnv2State = "step-3"
	AchievementRegisterManipulateEnvEnv2State_STEP_4 AchievementRegisterManipulateEnvEnv2State = "step-4"
	AchievementRegisterManipulateEnvEnv2State_STEP_5 AchievementRegisterManipulateEnvEnv2State = "step-5"
	AchievementRegisterManipulateEnvEnv2State_STEP_6 AchievementRegisterManipulateEnvEnv2State = "step-6"
	AchievementRegisterManipulateEnvEnv2State_STEP_7 AchievementRegisterManipulateEnvEnv2State = "step-7"
)

func (t *AchievementRegisterManipulateEnvEnv2State) UnmarshalText(text []byte) error {
	*t = AchievementRegisterManipulateEnvEnv2State(string(text))
	return nil
}


// AchievementRegisterExchangeFactionScoreCount 子结构
type AchievementRegisterExchangeFactionScoreCount struct {
	Npc               string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
	MinExchangeScore  int8 `bns:"min-exchange-score;min:-128;max:127;default:0" json:"min-exchange-score" xml:"min-exchange-score,attr"`
}

// AchievementRegisterTeleportCount 子结构
type AchievementRegisterTeleportCount struct {
	Teleport  string `bns:"teleport;max:0" json:"teleport" xml:"teleport,attr"`
}

// AchievementRegisterHelpRestoration 子结构
type AchievementRegisterHelpRestoration struct {
}

// AchievementRegisterHelpResurrect 子结构
type AchievementRegisterHelpResurrect struct {
}

// AchievementRegisterGetContributionCount 子结构
type AchievementRegisterGetContributionCount struct {
	Npc  []string `bns:"npc;repeat:8;max:0" json:"npc" xml:"npc,attr"`
}

// AchievementRegisterGetContributionScore 子结构
type AchievementRegisterGetContributionScore struct {
	Npc  []string `bns:"npc;repeat:8;max:0" json:"npc" xml:"npc,attr"`
}

// AchievementRegisterGiveFactionScoreToRefiner 子结构
type AchievementRegisterGiveFactionScoreToRefiner struct {
}

// AchievementRegisterDuelBotChallengeFinishedFloor 子结构
type AchievementRegisterDuelBotChallengeFinishedFloor struct {
}

// AchievementRegisterAccumulateFieldPlayPointBySimpleTendencyQuest 子结构
type AchievementRegisterAccumulateFieldPlayPointBySimpleTendencyQuest struct {
}

// AchievementRegisterAccumulateFactionScore 子结构
type AchievementRegisterAccumulateFactionScore struct {
}

// AchievementRegisterGrowthItem 子结构
type AchievementRegisterGrowthItem struct {
	SeedItemBrand        string `bns:"seed-item-brand;max:0" json:"seed-item-brand" xml:"seed-item-brand,attr"`
	FeedItemBrand        string `bns:"feed-item-brand;max:0" json:"feed-item-brand" xml:"feed-item-brand,attr"`
	SeedItemBeforeLevel  int8 `bns:"seed-item-before-level;min:-128;max:127;default:0" json:"seed-item-before-level" xml:"seed-item-before-level,attr"`
	SeedItemGrowthLevel  int8 `bns:"seed-item-growth-level;min:-128;max:127;default:0" json:"seed-item-growth-level" xml:"seed-item-growth-level,attr"`
	FeedItemLevel        int8 `bns:"feed-item-level;min:-128;max:127;default:0" json:"feed-item-level" xml:"feed-item-level,attr"`
}

// AchievementRegisterAttachEquipGemPiece 子结构
type AchievementRegisterAttachEquipGemPiece struct {
	PrimaryItemBrand    string `bns:"primary-item-brand;max:0" json:"primary-item-brand" xml:"primary-item-brand,attr"`
	SecondaryItemBrand  string `bns:"secondary-item-brand;max:0" json:"secondary-item-brand" xml:"secondary-item-brand,attr"`
	PrimaryItemGrade    int8 `bns:"primary-item-grade;min:-128;max:127;default:0" json:"primary-item-grade" xml:"primary-item-grade,attr"`
	SecondaryItemGrade  int8 `bns:"secondary-item-grade;min:-128;max:127;default:0" json:"secondary-item-grade" xml:"secondary-item-grade,attr"`
}

// AchievementRegisterDecomposeItem 子结构
type AchievementRegisterDecomposeItem struct {
	ItemBrand       string `bns:"item-brand;max:0" json:"item-brand" xml:"item-brand,attr"`
	ItemGrade       int8 `bns:"item-grade;min:-128;max:127;default:0" json:"item-grade" xml:"item-grade,attr"`
	ItemLevel       int8 `bns:"item-level;min:-128;max:127;default:0" json:"item-level" xml:"item-level,attr"`
	EquipType       AchievementRegisterDecomposeItemEquipType `bns:"equip-type;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
	EquipGemOnly    bool `bns:"equip-gem-only;max:0;default:n" json:"equip-gem-only" xml:"equip-gem-only,attr"`
	WeaponGemLevel  int8 `bns:"weapon-gem-level;min:-128;max:127;default:0" json:"weapon-gem-level" xml:"weapon-gem-level,attr"`
}

// AchievementRegisterDecomposeItemEquipType 枚举类型定义
type AchievementRegisterDecomposeItemEquipType string

const (
	AchievementRegisterDecomposeItemEquipType_NONE AchievementRegisterDecomposeItemEquipType = "none"
	AchievementRegisterDecomposeItemEquipType_WEAPON AchievementRegisterDecomposeItemEquipType = "weapon"
	AchievementRegisterDecomposeItemEquipType_COSTUME AchievementRegisterDecomposeItemEquipType = "costume"
	AchievementRegisterDecomposeItemEquipType_EARRING AchievementRegisterDecomposeItemEquipType = "earring"
	AchievementRegisterDecomposeItemEquipType_EYEGLASS AchievementRegisterDecomposeItemEquipType = "eyeglass"
	AchievementRegisterDecomposeItemEquipType_HAT AchievementRegisterDecomposeItemEquipType = "hat"
	AchievementRegisterDecomposeItemEquipType_RING AchievementRegisterDecomposeItemEquipType = "ring"
	AchievementRegisterDecomposeItemEquipType_NECKLACE AchievementRegisterDecomposeItemEquipType = "necklace"
	AchievementRegisterDecomposeItemEquipType_GEM_1 AchievementRegisterDecomposeItemEquipType = "gem-1"
	AchievementRegisterDecomposeItemEquipType_GEM_2 AchievementRegisterDecomposeItemEquipType = "gem-2"
	AchievementRegisterDecomposeItemEquipType_GEM_3 AchievementRegisterDecomposeItemEquipType = "gem-3"
	AchievementRegisterDecomposeItemEquipType_GEM_4 AchievementRegisterDecomposeItemEquipType = "gem-4"
	AchievementRegisterDecomposeItemEquipType_GEM_5 AchievementRegisterDecomposeItemEquipType = "gem-5"
	AchievementRegisterDecomposeItemEquipType_GEM_6 AchievementRegisterDecomposeItemEquipType = "gem-6"
	AchievementRegisterDecomposeItemEquipType_GEM_7 AchievementRegisterDecomposeItemEquipType = "gem-7"
	AchievementRegisterDecomposeItemEquipType_GEM_8 AchievementRegisterDecomposeItemEquipType = "gem-8"
	AchievementRegisterDecomposeItemEquipType_ATTACH AchievementRegisterDecomposeItemEquipType = "attach"
	AchievementRegisterDecomposeItemEquipType_BELT AchievementRegisterDecomposeItemEquipType = "belt"
	AchievementRegisterDecomposeItemEquipType_BRACELET AchievementRegisterDecomposeItemEquipType = "bracelet"
	AchievementRegisterDecomposeItemEquipType_SOUL AchievementRegisterDecomposeItemEquipType = "soul"
	AchievementRegisterDecomposeItemEquipType_SOUL_2 AchievementRegisterDecomposeItemEquipType = "soul-2"
	AchievementRegisterDecomposeItemEquipType_GLOVES AchievementRegisterDecomposeItemEquipType = "gloves"
	AchievementRegisterDecomposeItemEquipType_PET_1 AchievementRegisterDecomposeItemEquipType = "pet-1"
	AchievementRegisterDecomposeItemEquipType_PET_2 AchievementRegisterDecomposeItemEquipType = "pet-2"
	AchievementRegisterDecomposeItemEquipType_RUNE_1 AchievementRegisterDecomposeItemEquipType = "rune-1"
	AchievementRegisterDecomposeItemEquipType_RUNE_2 AchievementRegisterDecomposeItemEquipType = "rune-2"
	AchievementRegisterDecomposeItemEquipType_NOVA AchievementRegisterDecomposeItemEquipType = "nova"
	AchievementRegisterDecomposeItemEquipType_BADGE_1_PREMIUM AchievementRegisterDecomposeItemEquipType = "badge-1-premium"
	AchievementRegisterDecomposeItemEquipType_BADGE_2_PREMIUM AchievementRegisterDecomposeItemEquipType = "badge-2-premium"
	AchievementRegisterDecomposeItemEquipType_BADGE_3_PREMIUM AchievementRegisterDecomposeItemEquipType = "badge-3-premium"
	AchievementRegisterDecomposeItemEquipType_BADGE_1_NORMAL AchievementRegisterDecomposeItemEquipType = "badge-1-normal"
	AchievementRegisterDecomposeItemEquipType_BADGE_2_NORMAL AchievementRegisterDecomposeItemEquipType = "badge-2-normal"
	AchievementRegisterDecomposeItemEquipType_BADGE_3_NORMAL AchievementRegisterDecomposeItemEquipType = "badge-3-normal"
	AchievementRegisterDecomposeItemEquipType_BADGE_APPEARANCE AchievementRegisterDecomposeItemEquipType = "badge-appearance"
	AchievementRegisterDecomposeItemEquipType_VEHICLE AchievementRegisterDecomposeItemEquipType = "vehicle"
	AchievementRegisterDecomposeItemEquipType_NORMAL_STATE_APPEARANCE AchievementRegisterDecomposeItemEquipType = "normal-state-appearance"
	AchievementRegisterDecomposeItemEquipType_IDLE_STATE_APPEARANCE AchievementRegisterDecomposeItemEquipType = "idle-state-appearance"
	AchievementRegisterDecomposeItemEquipType_CHATTING_SYMBOL AchievementRegisterDecomposeItemEquipType = "chatting-symbol"
	AchievementRegisterDecomposeItemEquipType_PORTRAIT_APPEARANCE AchievementRegisterDecomposeItemEquipType = "portrait-appearance"
	AchievementRegisterDecomposeItemEquipType_HYPERMOVE_APPEARANCE AchievementRegisterDecomposeItemEquipType = "hypermove-appearance"
	AchievementRegisterDecomposeItemEquipType_NAME_PLATE_APPEARANCE AchievementRegisterDecomposeItemEquipType = "name-plate-appearance"
	AchievementRegisterDecomposeItemEquipType_SPEECH_BUBBLE_APPEARANCE AchievementRegisterDecomposeItemEquipType = "speech-bubble-appearance"
	AchievementRegisterDecomposeItemEquipType_TALK_SOCIAL AchievementRegisterDecomposeItemEquipType = "talk-social"
	AchievementRegisterDecomposeItemEquipType_ARMLET_1 AchievementRegisterDecomposeItemEquipType = "armlet-1"
	AchievementRegisterDecomposeItemEquipType_ARMLET_2 AchievementRegisterDecomposeItemEquipType = "armlet-2"
)

func (t *AchievementRegisterDecomposeItemEquipType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterDecomposeItemEquipType(string(text))
	return nil
}


// AchievementRegisterDecomposeItemN 子结构
type AchievementRegisterDecomposeItemN struct {
	Item      []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	SlotName  []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterDecomposeItemEquipTypeN 子结构
type AchievementRegisterDecomposeItemEquipTypeN struct {
	ItemBrand  string `bns:"item-brand;max:0" json:"item-brand" xml:"item-brand,attr"`
	ItemGrade  int8 `bns:"item-grade;min:-128;max:127;default:0" json:"item-grade" xml:"item-grade,attr"`
	ItemLevel  int8 `bns:"item-level;min:-128;max:127;default:0" json:"item-level" xml:"item-level,attr"`
	EquipType  AchievementRegisterDecomposeItemEquipTypeNEquipType `bns:"equip-type;repeat:8;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
	SlotName   []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterDecomposeItemEquipTypeNEquipType 枚举类型定义
type AchievementRegisterDecomposeItemEquipTypeNEquipType string

const (
	AchievementRegisterDecomposeItemEquipTypeNEquipType_NONE AchievementRegisterDecomposeItemEquipTypeNEquipType = "none"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_WEAPON AchievementRegisterDecomposeItemEquipTypeNEquipType = "weapon"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_COSTUME AchievementRegisterDecomposeItemEquipTypeNEquipType = "costume"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_EARRING AchievementRegisterDecomposeItemEquipTypeNEquipType = "earring"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_EYEGLASS AchievementRegisterDecomposeItemEquipTypeNEquipType = "eyeglass"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_HAT AchievementRegisterDecomposeItemEquipTypeNEquipType = "hat"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_RING AchievementRegisterDecomposeItemEquipTypeNEquipType = "ring"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_NECKLACE AchievementRegisterDecomposeItemEquipTypeNEquipType = "necklace"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_1 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-1"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_2 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-2"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_3 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-3"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_4 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-4"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_5 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-5"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_6 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-6"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_7 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-7"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GEM_8 AchievementRegisterDecomposeItemEquipTypeNEquipType = "gem-8"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_ATTACH AchievementRegisterDecomposeItemEquipTypeNEquipType = "attach"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BELT AchievementRegisterDecomposeItemEquipTypeNEquipType = "belt"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BRACELET AchievementRegisterDecomposeItemEquipTypeNEquipType = "bracelet"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_SOUL AchievementRegisterDecomposeItemEquipTypeNEquipType = "soul"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_SOUL_2 AchievementRegisterDecomposeItemEquipTypeNEquipType = "soul-2"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_GLOVES AchievementRegisterDecomposeItemEquipTypeNEquipType = "gloves"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_PET_1 AchievementRegisterDecomposeItemEquipTypeNEquipType = "pet-1"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_PET_2 AchievementRegisterDecomposeItemEquipTypeNEquipType = "pet-2"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_RUNE_1 AchievementRegisterDecomposeItemEquipTypeNEquipType = "rune-1"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_RUNE_2 AchievementRegisterDecomposeItemEquipTypeNEquipType = "rune-2"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_NOVA AchievementRegisterDecomposeItemEquipTypeNEquipType = "nova"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_1_PREMIUM AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-1-premium"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_2_PREMIUM AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-2-premium"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_3_PREMIUM AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-3-premium"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_1_NORMAL AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-1-normal"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_2_NORMAL AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-2-normal"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_3_NORMAL AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-3-normal"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_BADGE_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "badge-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_VEHICLE AchievementRegisterDecomposeItemEquipTypeNEquipType = "vehicle"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_NORMAL_STATE_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "normal-state-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_IDLE_STATE_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "idle-state-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_CHATTING_SYMBOL AchievementRegisterDecomposeItemEquipTypeNEquipType = "chatting-symbol"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_PORTRAIT_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "portrait-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_HYPERMOVE_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "hypermove-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_NAME_PLATE_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "name-plate-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_SPEECH_BUBBLE_APPEARANCE AchievementRegisterDecomposeItemEquipTypeNEquipType = "speech-bubble-appearance"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_TALK_SOCIAL AchievementRegisterDecomposeItemEquipTypeNEquipType = "talk-social"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_ARMLET_1 AchievementRegisterDecomposeItemEquipTypeNEquipType = "armlet-1"
	AchievementRegisterDecomposeItemEquipTypeNEquipType_ARMLET_2 AchievementRegisterDecomposeItemEquipTypeNEquipType = "armlet-2"
)

func (t *AchievementRegisterDecomposeItemEquipTypeNEquipType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterDecomposeItemEquipTypeNEquipType(string(text))
	return nil
}


// AchievementRegisterDecomposeItemWeaponGemLevelN 子结构
type AchievementRegisterDecomposeItemWeaponGemLevelN struct {
	WeaponGemBrand  string `bns:"weapon-gem-brand;max:0" json:"weapon-gem-brand" xml:"weapon-gem-brand,attr"`
	WeaponGemGrade  int8 `bns:"weapon-gem-grade;min:-128;max:127;default:0" json:"weapon-gem-grade" xml:"weapon-gem-grade,attr"`
	WeaponGemLevel  []int8 `bns:"weapon-gem-level;repeat:8;min:-128;max:127;default:0" json:"weapon-gem-level" xml:"weapon-gem-level,attr"`
	SlotName        []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterAttachGemToWeapon 子结构
type AchievementRegisterAttachGemToWeapon struct {
	WeaponBrand     string `bns:"weapon-brand;max:0" json:"weapon-brand" xml:"weapon-brand,attr"`
	WeaponGrade     int8 `bns:"weapon-grade;min:-128;max:127;default:0" json:"weapon-grade" xml:"weapon-grade,attr"`
	WeaponGemBrand  string `bns:"weapon-gem-brand;max:0" json:"weapon-gem-brand" xml:"weapon-gem-brand,attr"`
	WeaponGemGrade  int8 `bns:"weapon-gem-grade;min:-128;max:127;default:0" json:"weapon-gem-grade" xml:"weapon-gem-grade,attr"`
	WeaponGemLevel  int8 `bns:"weapon-gem-level;min:-128;max:127;default:0" json:"weapon-gem-level" xml:"weapon-gem-level,attr"`
}

// AchievementRegisterAttachGemToWeaponN 子结构
type AchievementRegisterAttachGemToWeaponN struct {
	WeaponBrand  string `bns:"weapon-brand;max:0" json:"weapon-brand" xml:"weapon-brand,attr"`
	WeaponGrade  int8 `bns:"weapon-grade;min:-128;max:127;default:0" json:"weapon-grade" xml:"weapon-grade,attr"`
	WeaponGem    []string `bns:"weapon-gem;repeat:8;max:0" json:"weapon-gem" xml:"weapon-gem,attr"`
	SlotName     []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterAwakeningItem 子结构
type AchievementRegisterAwakeningItem struct {
	ItemBrand  string `bns:"item-brand;max:0" json:"item-brand" xml:"item-brand,attr"`
	EquipType  AchievementRegisterAwakeningItemEquipType `bns:"equip-type;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
}

// AchievementRegisterAwakeningItemEquipType 枚举类型定义
type AchievementRegisterAwakeningItemEquipType string

const (
	AchievementRegisterAwakeningItemEquipType_NONE AchievementRegisterAwakeningItemEquipType = "none"
	AchievementRegisterAwakeningItemEquipType_WEAPON AchievementRegisterAwakeningItemEquipType = "weapon"
	AchievementRegisterAwakeningItemEquipType_COSTUME AchievementRegisterAwakeningItemEquipType = "costume"
	AchievementRegisterAwakeningItemEquipType_EARRING AchievementRegisterAwakeningItemEquipType = "earring"
	AchievementRegisterAwakeningItemEquipType_EYEGLASS AchievementRegisterAwakeningItemEquipType = "eyeglass"
	AchievementRegisterAwakeningItemEquipType_HAT AchievementRegisterAwakeningItemEquipType = "hat"
	AchievementRegisterAwakeningItemEquipType_RING AchievementRegisterAwakeningItemEquipType = "ring"
	AchievementRegisterAwakeningItemEquipType_NECKLACE AchievementRegisterAwakeningItemEquipType = "necklace"
	AchievementRegisterAwakeningItemEquipType_GEM_1 AchievementRegisterAwakeningItemEquipType = "gem-1"
	AchievementRegisterAwakeningItemEquipType_GEM_2 AchievementRegisterAwakeningItemEquipType = "gem-2"
	AchievementRegisterAwakeningItemEquipType_GEM_3 AchievementRegisterAwakeningItemEquipType = "gem-3"
	AchievementRegisterAwakeningItemEquipType_GEM_4 AchievementRegisterAwakeningItemEquipType = "gem-4"
	AchievementRegisterAwakeningItemEquipType_GEM_5 AchievementRegisterAwakeningItemEquipType = "gem-5"
	AchievementRegisterAwakeningItemEquipType_GEM_6 AchievementRegisterAwakeningItemEquipType = "gem-6"
	AchievementRegisterAwakeningItemEquipType_GEM_7 AchievementRegisterAwakeningItemEquipType = "gem-7"
	AchievementRegisterAwakeningItemEquipType_GEM_8 AchievementRegisterAwakeningItemEquipType = "gem-8"
	AchievementRegisterAwakeningItemEquipType_ATTACH AchievementRegisterAwakeningItemEquipType = "attach"
	AchievementRegisterAwakeningItemEquipType_BELT AchievementRegisterAwakeningItemEquipType = "belt"
	AchievementRegisterAwakeningItemEquipType_BRACELET AchievementRegisterAwakeningItemEquipType = "bracelet"
	AchievementRegisterAwakeningItemEquipType_SOUL AchievementRegisterAwakeningItemEquipType = "soul"
	AchievementRegisterAwakeningItemEquipType_SOUL_2 AchievementRegisterAwakeningItemEquipType = "soul-2"
	AchievementRegisterAwakeningItemEquipType_GLOVES AchievementRegisterAwakeningItemEquipType = "gloves"
	AchievementRegisterAwakeningItemEquipType_PET_1 AchievementRegisterAwakeningItemEquipType = "pet-1"
	AchievementRegisterAwakeningItemEquipType_PET_2 AchievementRegisterAwakeningItemEquipType = "pet-2"
	AchievementRegisterAwakeningItemEquipType_RUNE_1 AchievementRegisterAwakeningItemEquipType = "rune-1"
	AchievementRegisterAwakeningItemEquipType_RUNE_2 AchievementRegisterAwakeningItemEquipType = "rune-2"
	AchievementRegisterAwakeningItemEquipType_NOVA AchievementRegisterAwakeningItemEquipType = "nova"
	AchievementRegisterAwakeningItemEquipType_BADGE_1_PREMIUM AchievementRegisterAwakeningItemEquipType = "badge-1-premium"
	AchievementRegisterAwakeningItemEquipType_BADGE_2_PREMIUM AchievementRegisterAwakeningItemEquipType = "badge-2-premium"
	AchievementRegisterAwakeningItemEquipType_BADGE_3_PREMIUM AchievementRegisterAwakeningItemEquipType = "badge-3-premium"
	AchievementRegisterAwakeningItemEquipType_BADGE_1_NORMAL AchievementRegisterAwakeningItemEquipType = "badge-1-normal"
	AchievementRegisterAwakeningItemEquipType_BADGE_2_NORMAL AchievementRegisterAwakeningItemEquipType = "badge-2-normal"
	AchievementRegisterAwakeningItemEquipType_BADGE_3_NORMAL AchievementRegisterAwakeningItemEquipType = "badge-3-normal"
	AchievementRegisterAwakeningItemEquipType_BADGE_APPEARANCE AchievementRegisterAwakeningItemEquipType = "badge-appearance"
	AchievementRegisterAwakeningItemEquipType_VEHICLE AchievementRegisterAwakeningItemEquipType = "vehicle"
	AchievementRegisterAwakeningItemEquipType_NORMAL_STATE_APPEARANCE AchievementRegisterAwakeningItemEquipType = "normal-state-appearance"
	AchievementRegisterAwakeningItemEquipType_IDLE_STATE_APPEARANCE AchievementRegisterAwakeningItemEquipType = "idle-state-appearance"
	AchievementRegisterAwakeningItemEquipType_CHATTING_SYMBOL AchievementRegisterAwakeningItemEquipType = "chatting-symbol"
	AchievementRegisterAwakeningItemEquipType_PORTRAIT_APPEARANCE AchievementRegisterAwakeningItemEquipType = "portrait-appearance"
	AchievementRegisterAwakeningItemEquipType_HYPERMOVE_APPEARANCE AchievementRegisterAwakeningItemEquipType = "hypermove-appearance"
	AchievementRegisterAwakeningItemEquipType_NAME_PLATE_APPEARANCE AchievementRegisterAwakeningItemEquipType = "name-plate-appearance"
	AchievementRegisterAwakeningItemEquipType_SPEECH_BUBBLE_APPEARANCE AchievementRegisterAwakeningItemEquipType = "speech-bubble-appearance"
	AchievementRegisterAwakeningItemEquipType_TALK_SOCIAL AchievementRegisterAwakeningItemEquipType = "talk-social"
	AchievementRegisterAwakeningItemEquipType_ARMLET_1 AchievementRegisterAwakeningItemEquipType = "armlet-1"
	AchievementRegisterAwakeningItemEquipType_ARMLET_2 AchievementRegisterAwakeningItemEquipType = "armlet-2"
)

func (t *AchievementRegisterAwakeningItemEquipType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterAwakeningItemEquipType(string(text))
	return nil
}


// AchievementRegisterTransformItemBrand 子结构
type AchievementRegisterTransformItemBrand struct {
	ItemBrand  string `bns:"item-brand;max:0" json:"item-brand" xml:"item-brand,attr"`
	ItemGrade  int8 `bns:"item-grade;min:-128;max:127;default:0" json:"item-grade" xml:"item-grade,attr"`
	EquipType  AchievementRegisterTransformItemBrandEquipType `bns:"equip-type;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
	Result     AchievementRegisterTransformItemBrandResult `bns:"result;max:0;default:none" json:"result" xml:"result,attr"`
}

// AchievementRegisterTransformItemBrandEquipType 枚举类型定义
type AchievementRegisterTransformItemBrandEquipType string

const (
	AchievementRegisterTransformItemBrandEquipType_NONE AchievementRegisterTransformItemBrandEquipType = "none"
	AchievementRegisterTransformItemBrandEquipType_WEAPON AchievementRegisterTransformItemBrandEquipType = "weapon"
	AchievementRegisterTransformItemBrandEquipType_COSTUME AchievementRegisterTransformItemBrandEquipType = "costume"
	AchievementRegisterTransformItemBrandEquipType_EARRING AchievementRegisterTransformItemBrandEquipType = "earring"
	AchievementRegisterTransformItemBrandEquipType_EYEGLASS AchievementRegisterTransformItemBrandEquipType = "eyeglass"
	AchievementRegisterTransformItemBrandEquipType_HAT AchievementRegisterTransformItemBrandEquipType = "hat"
	AchievementRegisterTransformItemBrandEquipType_RING AchievementRegisterTransformItemBrandEquipType = "ring"
	AchievementRegisterTransformItemBrandEquipType_NECKLACE AchievementRegisterTransformItemBrandEquipType = "necklace"
	AchievementRegisterTransformItemBrandEquipType_GEM_1 AchievementRegisterTransformItemBrandEquipType = "gem-1"
	AchievementRegisterTransformItemBrandEquipType_GEM_2 AchievementRegisterTransformItemBrandEquipType = "gem-2"
	AchievementRegisterTransformItemBrandEquipType_GEM_3 AchievementRegisterTransformItemBrandEquipType = "gem-3"
	AchievementRegisterTransformItemBrandEquipType_GEM_4 AchievementRegisterTransformItemBrandEquipType = "gem-4"
	AchievementRegisterTransformItemBrandEquipType_GEM_5 AchievementRegisterTransformItemBrandEquipType = "gem-5"
	AchievementRegisterTransformItemBrandEquipType_GEM_6 AchievementRegisterTransformItemBrandEquipType = "gem-6"
	AchievementRegisterTransformItemBrandEquipType_GEM_7 AchievementRegisterTransformItemBrandEquipType = "gem-7"
	AchievementRegisterTransformItemBrandEquipType_GEM_8 AchievementRegisterTransformItemBrandEquipType = "gem-8"
	AchievementRegisterTransformItemBrandEquipType_ATTACH AchievementRegisterTransformItemBrandEquipType = "attach"
	AchievementRegisterTransformItemBrandEquipType_BELT AchievementRegisterTransformItemBrandEquipType = "belt"
	AchievementRegisterTransformItemBrandEquipType_BRACELET AchievementRegisterTransformItemBrandEquipType = "bracelet"
	AchievementRegisterTransformItemBrandEquipType_SOUL AchievementRegisterTransformItemBrandEquipType = "soul"
	AchievementRegisterTransformItemBrandEquipType_SOUL_2 AchievementRegisterTransformItemBrandEquipType = "soul-2"
	AchievementRegisterTransformItemBrandEquipType_GLOVES AchievementRegisterTransformItemBrandEquipType = "gloves"
	AchievementRegisterTransformItemBrandEquipType_PET_1 AchievementRegisterTransformItemBrandEquipType = "pet-1"
	AchievementRegisterTransformItemBrandEquipType_PET_2 AchievementRegisterTransformItemBrandEquipType = "pet-2"
	AchievementRegisterTransformItemBrandEquipType_RUNE_1 AchievementRegisterTransformItemBrandEquipType = "rune-1"
	AchievementRegisterTransformItemBrandEquipType_RUNE_2 AchievementRegisterTransformItemBrandEquipType = "rune-2"
	AchievementRegisterTransformItemBrandEquipType_NOVA AchievementRegisterTransformItemBrandEquipType = "nova"
	AchievementRegisterTransformItemBrandEquipType_BADGE_1_PREMIUM AchievementRegisterTransformItemBrandEquipType = "badge-1-premium"
	AchievementRegisterTransformItemBrandEquipType_BADGE_2_PREMIUM AchievementRegisterTransformItemBrandEquipType = "badge-2-premium"
	AchievementRegisterTransformItemBrandEquipType_BADGE_3_PREMIUM AchievementRegisterTransformItemBrandEquipType = "badge-3-premium"
	AchievementRegisterTransformItemBrandEquipType_BADGE_1_NORMAL AchievementRegisterTransformItemBrandEquipType = "badge-1-normal"
	AchievementRegisterTransformItemBrandEquipType_BADGE_2_NORMAL AchievementRegisterTransformItemBrandEquipType = "badge-2-normal"
	AchievementRegisterTransformItemBrandEquipType_BADGE_3_NORMAL AchievementRegisterTransformItemBrandEquipType = "badge-3-normal"
	AchievementRegisterTransformItemBrandEquipType_BADGE_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "badge-appearance"
	AchievementRegisterTransformItemBrandEquipType_VEHICLE AchievementRegisterTransformItemBrandEquipType = "vehicle"
	AchievementRegisterTransformItemBrandEquipType_NORMAL_STATE_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "normal-state-appearance"
	AchievementRegisterTransformItemBrandEquipType_IDLE_STATE_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "idle-state-appearance"
	AchievementRegisterTransformItemBrandEquipType_CHATTING_SYMBOL AchievementRegisterTransformItemBrandEquipType = "chatting-symbol"
	AchievementRegisterTransformItemBrandEquipType_PORTRAIT_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "portrait-appearance"
	AchievementRegisterTransformItemBrandEquipType_HYPERMOVE_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "hypermove-appearance"
	AchievementRegisterTransformItemBrandEquipType_NAME_PLATE_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "name-plate-appearance"
	AchievementRegisterTransformItemBrandEquipType_SPEECH_BUBBLE_APPEARANCE AchievementRegisterTransformItemBrandEquipType = "speech-bubble-appearance"
	AchievementRegisterTransformItemBrandEquipType_TALK_SOCIAL AchievementRegisterTransformItemBrandEquipType = "talk-social"
	AchievementRegisterTransformItemBrandEquipType_ARMLET_1 AchievementRegisterTransformItemBrandEquipType = "armlet-1"
	AchievementRegisterTransformItemBrandEquipType_ARMLET_2 AchievementRegisterTransformItemBrandEquipType = "armlet-2"
)

func (t *AchievementRegisterTransformItemBrandEquipType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterTransformItemBrandEquipType(string(text))
	return nil
}


// AchievementRegisterTransformItemBrandResult 枚举类型定义
type AchievementRegisterTransformItemBrandResult string

const (
	AchievementRegisterTransformItemBrandResult_NONE AchievementRegisterTransformItemBrandResult = "none"
	AchievementRegisterTransformItemBrandResult_BLANK AchievementRegisterTransformItemBrandResult = "blank"
	AchievementRegisterTransformItemBrandResult_NORMAL AchievementRegisterTransformItemBrandResult = "normal"
	AchievementRegisterTransformItemBrandResult_RARE AchievementRegisterTransformItemBrandResult = "rare"
	AchievementRegisterTransformItemBrandResult_PREMIUM AchievementRegisterTransformItemBrandResult = "premium"
)

func (t *AchievementRegisterTransformItemBrandResult) UnmarshalText(text []byte) error {
	*t = AchievementRegisterTransformItemBrandResult(string(text))
	return nil
}


// AchievementRegisterTransformItem 子结构
type AchievementRegisterTransformItem struct {
	Item    string `bns:"item;max:0" json:"item" xml:"item,attr"`
	Result  AchievementRegisterTransformItemResult `bns:"result;max:0;default:none" json:"result" xml:"result,attr"`
}

// AchievementRegisterTransformItemResult 枚举类型定义
type AchievementRegisterTransformItemResult string

const (
	AchievementRegisterTransformItemResult_NONE AchievementRegisterTransformItemResult = "none"
	AchievementRegisterTransformItemResult_BLANK AchievementRegisterTransformItemResult = "blank"
	AchievementRegisterTransformItemResult_NORMAL AchievementRegisterTransformItemResult = "normal"
	AchievementRegisterTransformItemResult_RARE AchievementRegisterTransformItemResult = "rare"
	AchievementRegisterTransformItemResult_PREMIUM AchievementRegisterTransformItemResult = "premium"
)

func (t *AchievementRegisterTransformItemResult) UnmarshalText(text []byte) error {
	*t = AchievementRegisterTransformItemResult(string(text))
	return nil
}


// AchievementRegisterZeroDurability 子结构
type AchievementRegisterZeroDurability struct {
	ItemBrand  string `bns:"item-brand;max:0" json:"item-brand" xml:"item-brand,attr"`
	ItemGrade  int8 `bns:"item-grade;min:-128;max:127;default:0" json:"item-grade" xml:"item-grade,attr"`
}

// AchievementRegisterRepairItem 子结构
type AchievementRegisterRepairItem struct {
	ItemBrand  string `bns:"item-brand;max:0" json:"item-brand" xml:"item-brand,attr"`
	ItemGrade  int8 `bns:"item-grade;min:-128;max:127;default:0" json:"item-grade" xml:"item-grade,attr"`
}

// AchievementRegisterCheckCombinationCount 子结构
type AchievementRegisterCheckCombinationCount struct {
}

// AchievementRegisterCompleteStarWords 子结构
type AchievementRegisterCompleteStarWords struct {
}

// AchievementRegisterDetachPostAttachmentCount 子结构
type AchievementRegisterDetachPostAttachmentCount struct {
}

// AchievementRegisterDetachPostAttachmentMoney 子结构
type AchievementRegisterDetachPostAttachmentMoney struct {
}

// AchievementRegisterDetachPostAttachmentItem 子结构
type AchievementRegisterDetachPostAttachmentItem struct {
	Item  string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
}

// AchievementRegisterDetachPostAttachmentItemN 子结构
type AchievementRegisterDetachPostAttachmentItemN struct {
	Item      []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	SlotName  []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterTakeCraftCount 子结构
type AchievementRegisterTakeCraftCount struct {
}

// AchievementRegisterTakeCraftItem 子结构
type AchievementRegisterTakeCraftItem struct {
	Item  string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
}

// AchievementRegisterTakeCraftItemN 子结构
type AchievementRegisterTakeCraftItemN struct {
	Item      []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	SlotName  []string `bns:"slot-name;repeat:8;max:0" json:"slot-name" xml:"slot-name,attr"`
}

// AchievementRegisterInventorySize 子结构
type AchievementRegisterInventorySize struct {
}

// AchievementRegisterWardrobeSize 子结构
type AchievementRegisterWardrobeSize struct {
}

// AchievementRegisterDepotSize 子结构
type AchievementRegisterDepotSize struct {
}

// AchievementRegisterDepository2Size 子结构
type AchievementRegisterDepository2Size struct {
}

// AchievementRegisterPcLevel 子结构
type AchievementRegisterPcLevel struct {
}

// AchievementRegisterPcMasteryLevel 子结构
type AchievementRegisterPcMasteryLevel struct {
}

// AchievementRegisterClientOnly 子结构
type AchievementRegisterClientOnly struct {
}

// AchievementRegisterPartyBattleWinCount 子结构
type AchievementRegisterPartyBattleWinCount struct {
	PartyBattleType  AchievementRegisterPartyBattleWinCountPartyBattleType `bns:"party-battle-type;max:0;default:none" json:"party-battle-type" xml:"party-battle-type,attr"`
}

// AchievementRegisterPartyBattleWinCountPartyBattleType 枚举类型定义
type AchievementRegisterPartyBattleWinCountPartyBattleType string

const (
	AchievementRegisterPartyBattleWinCountPartyBattleType_NONE AchievementRegisterPartyBattleWinCountPartyBattleType = "none"
	AchievementRegisterPartyBattleWinCountPartyBattleType_OCCUPATION_WAR AchievementRegisterPartyBattleWinCountPartyBattleType = "occupation-war"
	AchievementRegisterPartyBattleWinCountPartyBattleType_CAPTURE_THE_FLAG AchievementRegisterPartyBattleWinCountPartyBattleType = "capture-the-flag"
	AchievementRegisterPartyBattleWinCountPartyBattleType_LEAD_THE_BALL AchievementRegisterPartyBattleWinCountPartyBattleType = "lead-the-ball"
)

func (t *AchievementRegisterPartyBattleWinCountPartyBattleType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterPartyBattleWinCountPartyBattleType(string(text))
	return nil
}


// AchievementRegisterPartyBattleChallengeCount 子结构
type AchievementRegisterPartyBattleChallengeCount struct {
	PartyBattleType  AchievementRegisterPartyBattleChallengeCountPartyBattleType `bns:"party-battle-type;max:0;default:none" json:"party-battle-type" xml:"party-battle-type,attr"`
}

// AchievementRegisterPartyBattleChallengeCountPartyBattleType 枚举类型定义
type AchievementRegisterPartyBattleChallengeCountPartyBattleType string

const (
	AchievementRegisterPartyBattleChallengeCountPartyBattleType_NONE AchievementRegisterPartyBattleChallengeCountPartyBattleType = "none"
	AchievementRegisterPartyBattleChallengeCountPartyBattleType_OCCUPATION_WAR AchievementRegisterPartyBattleChallengeCountPartyBattleType = "occupation-war"
	AchievementRegisterPartyBattleChallengeCountPartyBattleType_CAPTURE_THE_FLAG AchievementRegisterPartyBattleChallengeCountPartyBattleType = "capture-the-flag"
	AchievementRegisterPartyBattleChallengeCountPartyBattleType_LEAD_THE_BALL AchievementRegisterPartyBattleChallengeCountPartyBattleType = "lead-the-ball"
)

func (t *AchievementRegisterPartyBattleChallengeCountPartyBattleType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterPartyBattleChallengeCountPartyBattleType(string(text))
	return nil
}


// AchievementRegisterPartyBattleGrade 子结构
type AchievementRegisterPartyBattleGrade struct {
	PartyBattleType  AchievementRegisterPartyBattleGradePartyBattleType `bns:"party-battle-type;max:0;default:none" json:"party-battle-type" xml:"party-battle-type,attr"`
}

// AchievementRegisterPartyBattleGradePartyBattleType 枚举类型定义
type AchievementRegisterPartyBattleGradePartyBattleType string

const (
	AchievementRegisterPartyBattleGradePartyBattleType_NONE AchievementRegisterPartyBattleGradePartyBattleType = "none"
	AchievementRegisterPartyBattleGradePartyBattleType_OCCUPATION_WAR AchievementRegisterPartyBattleGradePartyBattleType = "occupation-war"
	AchievementRegisterPartyBattleGradePartyBattleType_CAPTURE_THE_FLAG AchievementRegisterPartyBattleGradePartyBattleType = "capture-the-flag"
	AchievementRegisterPartyBattleGradePartyBattleType_LEAD_THE_BALL AchievementRegisterPartyBattleGradePartyBattleType = "lead-the-ball"
)

func (t *AchievementRegisterPartyBattleGradePartyBattleType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterPartyBattleGradePartyBattleType(string(text))
	return nil
}


// AchievementRegisterLeadTheBallGoalInCount 子结构
type AchievementRegisterLeadTheBallGoalInCount struct {
}

// AchievementRegisterSkillTrainingSubjectComplete 子结构
type AchievementRegisterSkillTrainingSubjectComplete struct {
	SkillTrainingRoomGroup  string `bns:"skill-training-room-group;max:0" json:"skill-training-room-group" xml:"skill-training-room-group,attr"`
}

// AchievementRegisterDisposeItemBuyPriceRequiredPoint 子结构
type AchievementRegisterDisposeItemBuyPriceRequiredPoint struct {
}

// AchievementRegisterAccumulatePartyBattlePointByPartyBattleField 子结构
type AchievementRegisterAccumulatePartyBattlePointByPartyBattleField struct {
}

// AchievementRegisterAcquireFishCount 子结构
type AchievementRegisterAcquireFishCount struct {
}

// AchievementRegisterAcquireSpecificFishCount 子结构
type AchievementRegisterAcquireSpecificFishCount struct {
	Fish  string `bns:"fish;required:true;max:0" json:"fish" xml:"fish,attr"`
}

// AchievementRegisterAcquireFishSizeCount 子结构
type AchievementRegisterAcquireFishSizeCount struct {
	FishSize  int32 `bns:"fish-size;required:true;min:1;max:100000" json:"fish-size" xml:"fish-size,attr"`
}

// AchievementRegisterAcquireFishGradeCount 子结构
type AchievementRegisterAcquireFishGradeCount struct {
	FishGrade  int8 `bns:"fish-grade;required:true;min:-128;max:127" json:"fish-grade" xml:"fish-grade,attr"`
}

// AchievementRegisterAcquireFishSizeGradeCount 子结构
type AchievementRegisterAcquireFishSizeGradeCount struct {
	FishSizeGrade  AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade `bns:"fish-size-grade;required:true;max:0" json:"fish-size-grade" xml:"fish-size-grade,attr"`
}

// AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade 枚举类型定义
type AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade string

const (
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_1 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-1"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_2 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-2"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_3 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-3"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_4 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-4"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_5 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-5"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_6 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-6"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_7 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-7"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_8 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-8"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_9 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-9"
	AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade_FISH_GRADE_10 AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade = "fish-grade-10"
)

func (t *AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade) UnmarshalText(text []byte) error {
	*t = AchievementRegisterAcquireFishSizeGradeCountFishSizeGrade(string(text))
	return nil
}


// AchievementRegisterAccumulateLifeContentsPointByFishing 子结构
type AchievementRegisterAccumulateLifeContentsPointByFishing struct {
}

// AchievementRegisterHyperRacingGameParticipation 子结构
type AchievementRegisterHyperRacingGameParticipation struct {
}

// AchievementRegisterHyperRacingGameFinish 子结构
type AchievementRegisterHyperRacingGameFinish struct {
}

// AchievementRegisterHyperRacingGameRecord 子结构
type AchievementRegisterHyperRacingGameRecord struct {
}

// AchievementRegisterFinishFeedback 子结构
type AchievementRegisterFinishFeedback struct {
}

// AchievementRegisterDuelNpcChallengeFinishedFloor 子结构
type AchievementRegisterDuelNpcChallengeFinishedFloor struct {
}

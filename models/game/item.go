package game

import (
	"bnszs-data/models"
)

// Item 模型
type Item struct {
	models.Record
	Id                                             int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Level                                          int8 `bns:"level;key:true;required:true;min:1;max:26" json:"level" xml:"level,attr"`
	Alias                                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemCombat                                     []string `bns:"item-combat;repeat:10;max:0" json:"item-combat" xml:"item-combat,attr"`
	Brand                                          string `bns:"brand;max:0" json:"brand" xml:"brand,attr"`
	Price                                          int32 `bns:"price;max:100000000;default:0" json:"price" xml:"price,attr"`
	PriceNeoGold                                   int32 `bns:"price-neo-gold;max:100000000;default:0" json:"price-neo-gold" xml:"price-neo-gold,attr"`
	BaseFee                                        int32 `bns:"base-fee;max:100000000;default:0" json:"base-fee" xml:"base-fee,attr"`
	GameCategory1                                  ItemGameCategory1 `bns:"game-category-1;required:true;max:0" json:"game-category-1" xml:"game-category-1,attr"`
	GameCategory2                                  ItemGameCategory2 `bns:"game-category-2;required:true;max:0" json:"game-category-2" xml:"game-category-2,attr"`
	GameCategory3                                  ItemGameCategory3 `bns:"game-category-3;required:true;max:0" json:"game-category-3" xml:"game-category-3,attr"`
	MarketCategory1                                ItemMarketCategory1 `bns:"market-category-1;required:true;max:0" json:"market-category-1" xml:"market-category-1,attr"`
	MarketCategory2                                ItemMarketCategory2 `bns:"market-category-2;required:true;max:0" json:"market-category-2" xml:"market-category-2,attr"`
	MarketCategory3                                ItemMarketCategory3 `bns:"market-category-3;required:true;max:1000" json:"market-category-3" xml:"market-category-3,attr"`
	CannotDispose                                  bool `bns:"cannot-dispose;max:0;default:n" json:"cannot-dispose" xml:"cannot-dispose,attr"`
	CannotSell                                     bool `bns:"cannot-sell;max:0;default:n" json:"cannot-sell" xml:"cannot-sell,attr"`
	CannotTrade                                    bool `bns:"cannot-trade;max:0;default:n" json:"cannot-trade" xml:"cannot-trade,attr"`
	CannotDepot                                    bool `bns:"cannot-depot;max:0;default:n" json:"cannot-depot" xml:"cannot-depot,attr"`
	ConsumeDurability                              bool `bns:"consume-durability;max:0;default:y" json:"consume-durability" xml:"consume-durability,attr"`
	Auctionable                                    bool `bns:"auctionable;max:0;default:n" json:"auctionable" xml:"auctionable,attr"`
	WorldBossAuctionable                           bool `bns:"world-boss-auctionable;max:0;default:n" json:"world-boss-auctionable" xml:"world-boss-auctionable,attr"`
	SealRenewalAuctionable                         bool `bns:"seal-renewal-auctionable;max:0;default:n" json:"seal-renewal-auctionable" xml:"seal-renewal-auctionable,attr"`
	PartyAuctionExclusion                          bool `bns:"party-auction-exclusion;max:0;default:n" json:"party-auction-exclusion" xml:"party-auction-exclusion,attr"`
	AcquireUsed                                    bool `bns:"acquire-used;max:0;default:n" json:"acquire-used" xml:"acquire-used,attr"`
	EquipUsed                                      bool `bns:"equip-used;max:0;default:n" json:"equip-used" xml:"equip-used,attr"`
	AccountUsed                                    bool `bns:"account-used;max:0;default:n" json:"account-used" xml:"account-used,attr"`
	FilterEquip                                    []string `bns:"filter-equip;repeat:4;max:0" json:"filter-equip" xml:"filter-equip,attr"`
	EffectEquip                                    []string `bns:"effect-equip;repeat:4;max:0" json:"effect-equip" xml:"effect-equip,attr"`
	GearScore                                      int32 `bns:"gear-score;min:-2147483647;default:0" json:"gear-score" xml:"gear-score,attr"`
	EquipLevel                                     int8 `bns:"equip-level;min:1;max:100;default:1" json:"equip-level" xml:"equip-level,attr"`
	EquipLevelMax                                  int8 `bns:"equip-level-max;max:100;default:0" json:"equip-level-max" xml:"equip-level-max,attr"`
	EquipMasteryLevel                              int8 `bns:"equip-mastery-level;max:100;default:0" json:"equip-mastery-level" xml:"equip-mastery-level,attr"`
	EquipJobCheck                                  models.JobSeq `bns:"equip-job-check;repeat:5;max:0;default:job-none" json:"equip-job-check" xml:"equip-job-check,attr"`
	EquipSex                                       ItemEquipSex `bns:"equip-sex;max:0;default:all" json:"equip-sex" xml:"equip-sex,attr"`
	EquipRace                                      ItemEquipRace `bns:"equip-race;max:0;default:all" json:"equip-race" xml:"equip-race,attr"`
	JobSpecialization                              models.JobSeq `bns:"job-specialization;repeat:3;max:0;default:job-specialization-none" json:"job-specialization" xml:"job-specialization,attr"`
	EquipType                                      ItemEquipType `bns:"equip-type;max:0;default:none" json:"equip-type" xml:"equip-type,attr"`
	EquipSoloDuelGrade                             int8 `bns:"equip-solo-duel-grade;min:-128;max:127;default:0" json:"equip-solo-duel-grade" xml:"equip-solo-duel-grade,attr"`
	EquipTeamDuelGrade                             int8 `bns:"equip-team-duel-grade;min:-128;max:127;default:0" json:"equip-team-duel-grade" xml:"equip-team-duel-grade,attr"`
	ItemGrade                                      int8 `bns:"item-grade;min:1;max:9;default:1" json:"item-grade" xml:"item-grade,attr"`
	LegendGradeBackgroundParticleType              ItemLegendGradeBackgroundParticleType `bns:"legend-grade-background-particle-type;max:0;default:none" json:"legend-grade-background-particle-type" xml:"legend-grade-background-particle-type,attr"`
	InitDurability                                 int16 `bns:"init-durability;max:30000;default:0" json:"init-durability" xml:"init-durability,attr"`
	MaxDurability                                  int16 `bns:"max-durability;max:30000;default:0" json:"max-durability" xml:"max-durability,attr"`
	RepairMoneyCost                                int32 `bns:"repair-money-cost;min:-2147483647;default:0" json:"repair-money-cost" xml:"repair-money-cost,attr"`
	UseGlobalRecycleGroup                          int8 `bns:"use-global-recycle-group;max:6;default:0" json:"use-global-recycle-group" xml:"use-global-recycle-group,attr"`
	UseGlobalRecycleGroupDuration                  string `bns:"use-global-recycle-group-duration;max:6000000;default:0" json:"use-global-recycle-group-duration" xml:"use-global-recycle-group-duration,attr"`
	UseRecycleGroup                                ItemUseRecycleGroup `bns:"use-recycle-group;max:0;default:none" json:"use-recycle-group" xml:"use-recycle-group,attr"`
	UseRecycleGroupId                              int8 `bns:"use-recycle-group-id;max:65;default:0" json:"use-recycle-group-id" xml:"use-recycle-group-id,attr"`
	UseRecycleGroupDuration                        string `bns:"use-recycle-group-duration;max:86400000;default:0" json:"use-recycle-group-duration" xml:"use-recycle-group-duration,attr"`
	DecomposeRewardByConsumeIndex                  bool `bns:"decompose-reward-by-consume-index;max:0;default:n" json:"decompose-reward-by-consume-index" xml:"decompose-reward-by-consume-index,attr"`
	DecomposeReward                                []string `bns:"decompose-reward;repeat:7;max:0" json:"decompose-reward" xml:"decompose-reward,attr"`
	DecomposeRewardTotalCount                      int8 `bns:"decompose-reward-total-count;min:-128;max:127;default:0" json:"decompose-reward-total-count" xml:"decompose-reward-total-count,attr"`
	DecomposeEventReward                           string `bns:"decompose-event-reward;max:0" json:"decompose-event-reward" xml:"decompose-event-reward,attr"`
	DecomposeJobRewardBladeMaster                  string `bns:"decompose-job-reward-blade-master;max:0" json:"decompose-job-reward-blade-master" xml:"decompose-job-reward-blade-master,attr"`
	DecomposeJobRewardKungFuFighter                string `bns:"decompose-job-reward-kung-fu-fighter;max:0" json:"decompose-job-reward-kung-fu-fighter" xml:"decompose-job-reward-kung-fu-fighter,attr"`
	DecomposeJobRewardForceMaster                  string `bns:"decompose-job-reward-force-master;max:0" json:"decompose-job-reward-force-master" xml:"decompose-job-reward-force-master,attr"`
	DecomposeJobRewardDestroyer                    string `bns:"decompose-job-reward-destroyer;max:0" json:"decompose-job-reward-destroyer" xml:"decompose-job-reward-destroyer,attr"`
	DecomposeJobRewardSummoner                     string `bns:"decompose-job-reward-summoner;max:0" json:"decompose-job-reward-summoner" xml:"decompose-job-reward-summoner,attr"`
	DecomposeJobRewardAssassin                     string `bns:"decompose-job-reward-assassin;max:0" json:"decompose-job-reward-assassin" xml:"decompose-job-reward-assassin,attr"`
	DecomposeJobRewardSwordMaster                  string `bns:"decompose-job-reward-sword-master;max:0" json:"decompose-job-reward-sword-master" xml:"decompose-job-reward-sword-master,attr"`
	DecomposeJobRewardWarlock                      string `bns:"decompose-job-reward-warlock;max:0" json:"decompose-job-reward-warlock" xml:"decompose-job-reward-warlock,attr"`
	DecomposeJobRewardSoulFighter                  string `bns:"decompose-job-reward-soul-fighter;max:0" json:"decompose-job-reward-soul-fighter" xml:"decompose-job-reward-soul-fighter,attr"`
	DecomposeJobRewardShooter                      string `bns:"decompose-job-reward-shooter;max:0" json:"decompose-job-reward-shooter" xml:"decompose-job-reward-shooter,attr"`
	DecomposeJobRewardWarrior                      string `bns:"decompose-job-reward-warrior;max:0" json:"decompose-job-reward-warrior" xml:"decompose-job-reward-warrior,attr"`
	DecomposeJobRewardArcher                       string `bns:"decompose-job-reward-archer;max:0" json:"decompose-job-reward-archer" xml:"decompose-job-reward-archer,attr"`
	DecomposeJobRewardSpearMaster                  string `bns:"decompose-job-reward-spear-master;max:0" json:"decompose-job-reward-spear-master" xml:"decompose-job-reward-spear-master,attr"`
	DecomposeJobRewardThunderer                    string `bns:"decompose-job-reward-thunderer;max:0" json:"decompose-job-reward-thunderer" xml:"decompose-job-reward-thunderer,attr"`
	DecomposeJobRewardDualBlader                   string `bns:"decompose-job-reward-dual-blader;max:0" json:"decompose-job-reward-dual-blader" xml:"decompose-job-reward-dual-blader,attr"`
	DecomposeJobRewardBard                         string `bns:"decompose-job-reward-bard;max:0" json:"decompose-job-reward-bard" xml:"decompose-job-reward-bard,attr"`
	DecomposeMax                                   int8 `bns:"decompose-max;min:1;max:100;default:1" json:"decompose-max" xml:"decompose-max,attr"`
	DecomposeMoneyCost                             int32 `bns:"decompose-money-cost;max:2000000000;default:0" json:"decompose-money-cost" xml:"decompose-money-cost,attr"`
	DecomposeByItem2                               []string `bns:"decompose-by-item2;repeat:7;max:0" json:"decompose-by-item2" xml:"decompose-by-item2,attr"`
	DecomposeByItem2StackCount                     []int16 `bns:"decompose-by-item2-stack-count;repeat:7;max:1000;default:0" json:"decompose-by-item2-stack-count" xml:"decompose-by-item2-stack-count,attr"`
	DecomposeByItem2TotalCount                     int8 `bns:"decompose-by-item2-total-count;min:-128;max:127;default:0" json:"decompose-by-item2-total-count" xml:"decompose-by-item2-total-count,attr"`
	JobDecomposeByItem2                            []string `bns:"job-decompose-by-item2;repeat:7;max:0" json:"job-decompose-by-item2" xml:"job-decompose-by-item2,attr"`
	JobDecomposeByItem2StackCount                  []int16 `bns:"job-decompose-by-item2-stack-count;repeat:7;max:1000;default:1" json:"job-decompose-by-item2-stack-count" xml:"job-decompose-by-item2-stack-count,attr"`
	JobDecomposeByItem2TotalCount                  int8 `bns:"job-decompose-by-item2-total-count;min:-128;max:127;default:0" json:"job-decompose-by-item2-total-count" xml:"job-decompose-by-item2-total-count,attr"`
	SetItem                                        string `bns:"set-item;max:0" json:"set-item" xml:"set-item,attr"`
	Faction                                        string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	EquipFaction                                   string `bns:"equip-faction;max:0" json:"equip-faction" xml:"equip-faction,attr"`
	EquipFactionLevel                              int16 `bns:"equip-faction-level;min:-32768;max:32767;default:0" json:"equip-faction-level" xml:"equip-faction-level,attr"`
	NewProduct                                     bool `bns:"new-product;max:0;default:n" json:"new-product" xml:"new-product,attr"`
	HotProduct                                     bool `bns:"hot-product;max:0;default:n" json:"hot-product" xml:"hot-product,attr"`
	PouchAppearancePriority                        int16 `bns:"pouch-appearance-priority;min:1;max:2000;default:1" json:"pouch-appearance-priority" xml:"pouch-appearance-priority,attr"`
	PouchAppearance                                ItemPouchAppearance `bns:"pouch-appearance;required:true;max:0" json:"pouch-appearance" xml:"pouch-appearance,attr"`
	SealConsumeItem                                []string `bns:"seal-consume-item;repeat:2;max:0" json:"seal-consume-item" xml:"seal-consume-item,attr"`
	SealConsumeItemCount                           []int16 `bns:"seal-consume-item-count;repeat:2;max:1000;default:0" json:"seal-consume-item-count" xml:"seal-consume-item-count,attr"`
	SealAcquireItem                                string `bns:"seal-acquire-item;max:0" json:"seal-acquire-item" xml:"seal-acquire-item,attr"`
	SealKeepLevel                                  bool `bns:"seal-keep-level;max:0;default:n" json:"seal-keep-level" xml:"seal-keep-level,attr"`
	SealEnableCount                                int8 `bns:"seal-enable-count;max:127;default:0" json:"seal-enable-count" xml:"seal-enable-count,attr"`
	ForwardingTypes                                ItemForwardingTypes `bns:"forwarding-types;repeat:64;max:0" json:"forwarding-types" xml:"forwarding-types,attr"`
	Quests                                         []string `bns:"quests;repeat:64;max:0" json:"quests" xml:"quests,attr"`
	Missions                                       []int8 `bns:"missions;repeat:64;min:-128;max:127" json:"missions" xml:"missions,attr"`
	Cases                                          []int8 `bns:"cases;repeat:64;min:-128;max:127" json:"cases" xml:"cases,attr"`
	CaseSubtypes                                   []int16 `bns:"case-subtypes;repeat:64;min:-32768;max:32767" json:"case-subtypes" xml:"case-subtypes,attr"`
	AttackPowerEquipMin                            int32 `bns:"attack-power-equip-min;max:1000000;default:0" json:"attack-power-equip-min" xml:"attack-power-equip-min,attr"`
	AttackPowerEquipMax                            int32 `bns:"attack-power-equip-max;max:1000000;default:0" json:"attack-power-equip-max" xml:"attack-power-equip-max,attr"`
	DefendPowerEquipValue                          int16 `bns:"defend-power-equip-value;max:30000;default:0" json:"defend-power-equip-value" xml:"defend-power-equip-value,attr"`
	DefendResistPowerEquipValue                    int16 `bns:"defend-resist-power-equip-value;max:30000;default:0" json:"defend-resist-power-equip-value" xml:"defend-resist-power-equip-value,attr"`
	AttackHitBasePercent                           int16 `bns:"attack-hit-base-percent;min:-1000;max:1000;default:0" json:"attack-hit-base-percent" xml:"attack-hit-base-percent,attr"`
	AttackHitValue                                 int16 `bns:"attack-hit-value;min:-30000;max:30000;default:0" json:"attack-hit-value" xml:"attack-hit-value,attr"`
	AttackHitValueEquip                            int16 `bns:"attack-hit-value-equip;min:-30000;max:30000;default:0" json:"attack-hit-value-equip" xml:"attack-hit-value-equip,attr"`
	AttackPierceBasePercent                        int16 `bns:"attack-pierce-base-percent;max:1000;default:0" json:"attack-pierce-base-percent" xml:"attack-pierce-base-percent,attr"`
	AttackParryPiercePercent                       int16 `bns:"attack-parry-pierce-percent;max:1000;default:0" json:"attack-parry-pierce-percent" xml:"attack-parry-pierce-percent,attr"`
	AttackPierceValue                              int16 `bns:"attack-pierce-value;max:30000;default:0" json:"attack-pierce-value" xml:"attack-pierce-value,attr"`
	AttackPierceValueEquip                         int16 `bns:"attack-pierce-value-equip;max:30000;default:0" json:"attack-pierce-value-equip" xml:"attack-pierce-value-equip,attr"`
	AttackCriticalBasePercent                      int16 `bns:"attack-critical-base-percent;max:1000;default:0" json:"attack-critical-base-percent" xml:"attack-critical-base-percent,attr"`
	AttackCriticalDamagePercent                    int16 `bns:"attack-critical-damage-percent;max:30000;default:0" json:"attack-critical-damage-percent" xml:"attack-critical-damage-percent,attr"`
	AttackCriticalValue                            int16 `bns:"attack-critical-value;max:30000;default:0" json:"attack-critical-value" xml:"attack-critical-value,attr"`
	AttackCriticalValueEquip                       int16 `bns:"attack-critical-value-equip;max:30000;default:0" json:"attack-critical-value-equip" xml:"attack-critical-value-equip,attr"`
	AttackCriticalDamageValue                      int16 `bns:"attack-critical-damage-value;max:30000;default:0" json:"attack-critical-damage-value" xml:"attack-critical-damage-value,attr"`
	AttackCriticalDamageValueEquip                 int16 `bns:"attack-critical-damage-value-equip;max:30000;default:0" json:"attack-critical-damage-value-equip" xml:"attack-critical-damage-value-equip,attr"`
	DefendCriticalBasePercent                      int16 `bns:"defend-critical-base-percent;max:1000;default:0" json:"defend-critical-base-percent" xml:"defend-critical-base-percent,attr"`
	DefendCriticalDamagePercent                    int16 `bns:"defend-critical-damage-percent;max:10000;default:0" json:"defend-critical-damage-percent" xml:"defend-critical-damage-percent,attr"`
	DefendCriticalValue                            int32 `bns:"defend-critical-value;max:300000;default:0" json:"defend-critical-value" xml:"defend-critical-value,attr"`
	DefendCriticalValueEquip                       int32 `bns:"defend-critical-value-equip;max:300000;default:0" json:"defend-critical-value-equip" xml:"defend-critical-value-equip,attr"`
	DefendDodgeBasePercent                         int16 `bns:"defend-dodge-base-percent;max:1000;default:0" json:"defend-dodge-base-percent" xml:"defend-dodge-base-percent,attr"`
	DefendDodgeValue                               int16 `bns:"defend-dodge-value;max:30000;default:0" json:"defend-dodge-value" xml:"defend-dodge-value,attr"`
	DefendDodgeValueEquip                          int16 `bns:"defend-dodge-value-equip;max:30000;default:0" json:"defend-dodge-value-equip" xml:"defend-dodge-value-equip,attr"`
	DefendParryBasePercent                         int16 `bns:"defend-parry-base-percent;max:1000;default:0" json:"defend-parry-base-percent" xml:"defend-parry-base-percent,attr"`
	DefendParryValue                               int16 `bns:"defend-parry-value;max:30000;default:0" json:"defend-parry-value" xml:"defend-parry-value,attr"`
	DefendParryValueEquip                          int16 `bns:"defend-parry-value-equip;max:30000;default:0" json:"defend-parry-value-equip" xml:"defend-parry-value-equip,attr"`
	AttackStiffDurationBasePercent                 int16 `bns:"attack-stiff-duration-base-percent;min:-1000;max:10000;default:0" json:"attack-stiff-duration-base-percent" xml:"attack-stiff-duration-base-percent,attr"`
	AttackStiffDurationValue                       int16 `bns:"attack-stiff-duration-value;max:30000;default:0" json:"attack-stiff-duration-value" xml:"attack-stiff-duration-value,attr"`
	DefendStiffDurationBasePercent                 int16 `bns:"defend-stiff-duration-base-percent;max:1000;default:0" json:"defend-stiff-duration-base-percent" xml:"defend-stiff-duration-base-percent,attr"`
	DefendStiffDurationValue                       int16 `bns:"defend-stiff-duration-value;max:30000;default:0" json:"defend-stiff-duration-value" xml:"defend-stiff-duration-value,attr"`
	CastDurationBasePercent                        int16 `bns:"cast-duration-base-percent;min:-10000;max:1000;default:0" json:"cast-duration-base-percent" xml:"cast-duration-base-percent,attr"`
	CastDurationValue                              int16 `bns:"cast-duration-value;max:30000;default:0" json:"cast-duration-value" xml:"cast-duration-value,attr"`
	DefendPhysicalDamageReducePercent              int16 `bns:"defend-physical-damage-reduce-percent;min:-10000;max:1000;default:0" json:"defend-physical-damage-reduce-percent" xml:"defend-physical-damage-reduce-percent,attr"`
	DefendForceDamageReducePercent                 int16 `bns:"defend-force-damage-reduce-percent;min:-10000;max:1000;default:0" json:"defend-force-damage-reduce-percent" xml:"defend-force-damage-reduce-percent,attr"`
	AttackDamageModifyPercent                      int16 `bns:"attack-damage-modify-percent;min:-3000;max:10000;default:0" json:"attack-damage-modify-percent" xml:"attack-damage-modify-percent,attr"`
	AttackDamageModifyDiff                         int16 `bns:"attack-damage-modify-diff;min:-30000;max:30000;default:0" json:"attack-damage-modify-diff" xml:"attack-damage-modify-diff,attr"`
	DefendDamageModifyPercent                      int16 `bns:"defend-damage-modify-percent;min:-10000;max:3000;default:0" json:"defend-damage-modify-percent" xml:"defend-damage-modify-percent,attr"`
	DefendDamageModifyDiff                         int16 `bns:"defend-damage-modify-diff;min:-30000;max:30000;default:0" json:"defend-damage-modify-diff" xml:"defend-damage-modify-diff,attr"`
	MaxHp                                          int32 `bns:"max-hp;max:2000000000;default:0" json:"max-hp" xml:"max-hp,attr"`
	MaxHpEquip                                     int32 `bns:"max-hp-equip;max:2000000000;default:0" json:"max-hp-equip" xml:"max-hp-equip,attr"`
	HpRegen                                        int32 `bns:"hp-regen;max:2000000000;default:0" json:"hp-regen" xml:"hp-regen,attr"`
	HpRegenEquip                                   int32 `bns:"hp-regen-equip;max:2000000000;default:0" json:"hp-regen-equip" xml:"hp-regen-equip,attr"`
	HpRegenCombat                                  int32 `bns:"hp-regen-combat;max:2000000000;default:0" json:"hp-regen-combat" xml:"hp-regen-combat,attr"`
	HpRegenCombatEquip                             int32 `bns:"hp-regen-combat-equip;max:2000000000;default:0" json:"hp-regen-combat-equip" xml:"hp-regen-combat-equip,attr"`
	MaxGuardGauge                                  int32 `bns:"max-guard-gauge;max:2000000000;default:0" json:"max-guard-gauge" xml:"max-guard-gauge,attr"`
	MaxGuardGaugeEquip                             int32 `bns:"max-guard-gauge-equip;max:2000000000;default:0" json:"max-guard-gauge-equip" xml:"max-guard-gauge-equip,attr"`
	AttackConcentrateValue                         int16 `bns:"attack-concentrate-value;max:10000;default:0" json:"attack-concentrate-value" xml:"attack-concentrate-value,attr"`
	AttackConcentrateValueEquip                    int16 `bns:"attack-concentrate-value-equip;max:10000;default:0" json:"attack-concentrate-value-equip" xml:"attack-concentrate-value-equip,attr"`
	DefendPerfectParryReducePercent                int16 `bns:"defend-perfect-parry-reduce-percent;max:10000;default:0" json:"defend-perfect-parry-reduce-percent" xml:"defend-perfect-parry-reduce-percent,attr"`
	DefendCounterReducePercent                     int16 `bns:"defend-counter-reduce-percent;max:10000;default:0" json:"defend-counter-reduce-percent" xml:"defend-counter-reduce-percent,attr"`
	AttackAttributeValue                           int16 `bns:"attack-attribute-value;max:30000;default:0" json:"attack-attribute-value" xml:"attack-attribute-value,attr"`
	AttackAttributeValueEquip                      int16 `bns:"attack-attribute-value-equip;max:30000;default:0" json:"attack-attribute-value-equip" xml:"attack-attribute-value-equip,attr"`
	AttackAttributeBasePercent                     int16 `bns:"attack-attribute-base-percent;max:10000;default:0" json:"attack-attribute-base-percent" xml:"attack-attribute-base-percent,attr"`
	PveBossLevelNpcAttackPowerEquipMin             int32 `bns:"pve-boss-level-npc-attack-power-equip-min;max:1000000;default:0" json:"pve-boss-level-npc-attack-power-equip-min" xml:"pve-boss-level-npc-attack-power-equip-min,attr"`
	PveBossLevelNpcAttackPowerEquipMax             int32 `bns:"pve-boss-level-npc-attack-power-equip-max;max:1000000;default:0" json:"pve-boss-level-npc-attack-power-equip-max" xml:"pve-boss-level-npc-attack-power-equip-max,attr"`
	PveBossLevelNpcDefendPowerEquipValue           int16 `bns:"pve-boss-level-npc-defend-power-equip-value;max:30000;default:0" json:"pve-boss-level-npc-defend-power-equip-value" xml:"pve-boss-level-npc-defend-power-equip-value,attr"`
	PvpAttackPowerEquipMin                         int32 `bns:"pvp-attack-power-equip-min;max:1000000;default:0" json:"pvp-attack-power-equip-min" xml:"pvp-attack-power-equip-min,attr"`
	PvpAttackPowerEquipMax                         int32 `bns:"pvp-attack-power-equip-max;max:1000000;default:0" json:"pvp-attack-power-equip-max" xml:"pvp-attack-power-equip-max,attr"`
	PvpDefendPowerEquipValue                       int16 `bns:"pvp-defend-power-equip-value;max:30000;default:0" json:"pvp-defend-power-equip-value" xml:"pvp-defend-power-equip-value,attr"`
	RAttackStiffDurationEquipValue                 int16 `bns:"r-attack-stiff-duration-equip-value;max:30000;default:0" json:"r-attack-stiff-duration-equip-value" xml:"r-attack-stiff-duration-equip-value,attr"`
	RDefendStiffDurationEquipValue                 int16 `bns:"r-defend-stiff-duration-equip-value;max:30000;default:0" json:"r-defend-stiff-duration-equip-value" xml:"r-defend-stiff-duration-equip-value,attr"`
	RAoeDefendPowerValueEquip                      int16 `bns:"r-aoe-defend-power-value-equip;max:30000;default:0" json:"r-aoe-defend-power-value-equip" xml:"r-aoe-defend-power-value-equip,attr"`
	RHealPowerEquipValue                           int16 `bns:"r-heal-power-equip-value;max:30000;default:0" json:"r-heal-power-equip-value" xml:"r-heal-power-equip-value,attr"`
	RDefendStrengthEquipValue                      int32 `bns:"r-defend-strength-equip-value;max:300000;default:0" json:"r-defend-strength-equip-value" xml:"r-defend-strength-equip-value,attr"`
	RAttackPreciseEquipValue                       int32 `bns:"r-attack-precise-equip-value;max:300000;default:0" json:"r-attack-precise-equip-value" xml:"r-attack-precise-equip-value,attr"`
	RAttackAoePierceValueEquip                     int16 `bns:"r-attack-aoe-pierce-value-equip;max:30000;default:0" json:"r-attack-aoe-pierce-value-equip" xml:"r-attack-aoe-pierce-value-equip,attr"`
	RSupportPowerEquipValue                        int16 `bns:"r-support-power-equip-value;max:30000;default:0" json:"r-support-power-equip-value" xml:"r-support-power-equip-value,attr"`
	RHypermovePowerEquipValue                      int16 `bns:"r-hypermove-power-equip-value;max:30000;default:0" json:"r-hypermove-power-equip-value" xml:"r-hypermove-power-equip-value,attr"`
	DefendDifficultyTypeDamageReducePercent        int16 `bns:"defend-difficulty-type-damage-reduce-percent;max:1000;default:0" json:"defend-difficulty-type-damage-reduce-percent" xml:"defend-difficulty-type-damage-reduce-percent,attr"`
	RaceType1AttackDamageModifyPercent             int16 `bns:"race-type-1-attack-damage-modify-percent;max:10000;default:0" json:"race-type-1-attack-damage-modify-percent" xml:"race-type-1-attack-damage-modify-percent,attr"`
	RaceType2AttackDamageModifyPercent             int16 `bns:"race-type-2-attack-damage-modify-percent;max:10000;default:0" json:"race-type-2-attack-damage-modify-percent" xml:"race-type-2-attack-damage-modify-percent,attr"`
	RaceType3AttackDamageModifyPercent             int16 `bns:"race-type-3-attack-damage-modify-percent;max:10000;default:0" json:"race-type-3-attack-damage-modify-percent" xml:"race-type-3-attack-damage-modify-percent,attr"`
	RaceType4AttackDamageModifyPercent             int16 `bns:"race-type-4-attack-damage-modify-percent;max:10000;default:0" json:"race-type-4-attack-damage-modify-percent" xml:"race-type-4-attack-damage-modify-percent,attr"`
	RaceType5AttackDamageModifyPercent             int16 `bns:"race-type-5-attack-damage-modify-percent;max:10000;default:0" json:"race-type-5-attack-damage-modify-percent" xml:"race-type-5-attack-damage-modify-percent,attr"`
	RaceType6AttackDamageModifyPercent             int16 `bns:"race-type-6-attack-damage-modify-percent;max:10000;default:0" json:"race-type-6-attack-damage-modify-percent" xml:"race-type-6-attack-damage-modify-percent,attr"`
	RaceType7AttackDamageModifyPercent             int16 `bns:"race-type-7-attack-damage-modify-percent;max:10000;default:0" json:"race-type-7-attack-damage-modify-percent" xml:"race-type-7-attack-damage-modify-percent,attr"`
	RaceType1DefendDamageModifyPercent             int16 `bns:"race-type-1-defend-damage-modify-percent;max:10000;default:0" json:"race-type-1-defend-damage-modify-percent" xml:"race-type-1-defend-damage-modify-percent,attr"`
	RaceType2DefendDamageModifyPercent             int16 `bns:"race-type-2-defend-damage-modify-percent;max:10000;default:0" json:"race-type-2-defend-damage-modify-percent" xml:"race-type-2-defend-damage-modify-percent,attr"`
	RaceType3DefendDamageModifyPercent             int16 `bns:"race-type-3-defend-damage-modify-percent;max:10000;default:0" json:"race-type-3-defend-damage-modify-percent" xml:"race-type-3-defend-damage-modify-percent,attr"`
	RaceType4DefendDamageModifyPercent             int16 `bns:"race-type-4-defend-damage-modify-percent;max:10000;default:0" json:"race-type-4-defend-damage-modify-percent" xml:"race-type-4-defend-damage-modify-percent,attr"`
	RaceType5DefendDamageModifyPercent             int16 `bns:"race-type-5-defend-damage-modify-percent;max:10000;default:0" json:"race-type-5-defend-damage-modify-percent" xml:"race-type-5-defend-damage-modify-percent,attr"`
	RaceType6DefendDamageModifyPercent             int16 `bns:"race-type-6-defend-damage-modify-percent;max:10000;default:0" json:"race-type-6-defend-damage-modify-percent" xml:"race-type-6-defend-damage-modify-percent,attr"`
	RaceType7DefendDamageModifyPercent             int16 `bns:"race-type-7-defend-damage-modify-percent;max:10000;default:0" json:"race-type-7-defend-damage-modify-percent" xml:"race-type-7-defend-damage-modify-percent,attr"`
	AttributeType1AttackDamageModifyPercent        int16 `bns:"attribute-type-1-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-1-attack-damage-modify-percent" xml:"attribute-type-1-attack-damage-modify-percent,attr"`
	AttributeType2AttackDamageModifyPercent        int16 `bns:"attribute-type-2-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-2-attack-damage-modify-percent" xml:"attribute-type-2-attack-damage-modify-percent,attr"`
	AttributeType3AttackDamageModifyPercent        int16 `bns:"attribute-type-3-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-3-attack-damage-modify-percent" xml:"attribute-type-3-attack-damage-modify-percent,attr"`
	AttributeType4AttackDamageModifyPercent        int16 `bns:"attribute-type-4-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-4-attack-damage-modify-percent" xml:"attribute-type-4-attack-damage-modify-percent,attr"`
	AttributeType5AttackDamageModifyPercent        int16 `bns:"attribute-type-5-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-5-attack-damage-modify-percent" xml:"attribute-type-5-attack-damage-modify-percent,attr"`
	AttributeType6AttackDamageModifyPercent        int16 `bns:"attribute-type-6-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-6-attack-damage-modify-percent" xml:"attribute-type-6-attack-damage-modify-percent,attr"`
	AttributeType7AttackDamageModifyPercent        int16 `bns:"attribute-type-7-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-7-attack-damage-modify-percent" xml:"attribute-type-7-attack-damage-modify-percent,attr"`
	AttributeType8AttackDamageModifyPercent        int16 `bns:"attribute-type-8-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-8-attack-damage-modify-percent" xml:"attribute-type-8-attack-damage-modify-percent,attr"`
	AttributeType9AttackDamageModifyPercent        int16 `bns:"attribute-type-9-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-9-attack-damage-modify-percent" xml:"attribute-type-9-attack-damage-modify-percent,attr"`
	AttributeType10AttackDamageModifyPercent       int16 `bns:"attribute-type-10-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-10-attack-damage-modify-percent" xml:"attribute-type-10-attack-damage-modify-percent,attr"`
	AttributeType11AttackDamageModifyPercent       int16 `bns:"attribute-type-11-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-11-attack-damage-modify-percent" xml:"attribute-type-11-attack-damage-modify-percent,attr"`
	AttributeType12AttackDamageModifyPercent       int16 `bns:"attribute-type-12-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-12-attack-damage-modify-percent" xml:"attribute-type-12-attack-damage-modify-percent,attr"`
	AttributeType1DefendDamageModifyPercent        int16 `bns:"attribute-type-1-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-1-defend-damage-modify-percent" xml:"attribute-type-1-defend-damage-modify-percent,attr"`
	AttributeType2DefendDamageModifyPercent        int16 `bns:"attribute-type-2-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-2-defend-damage-modify-percent" xml:"attribute-type-2-defend-damage-modify-percent,attr"`
	AttributeType3DefendDamageModifyPercent        int16 `bns:"attribute-type-3-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-3-defend-damage-modify-percent" xml:"attribute-type-3-defend-damage-modify-percent,attr"`
	AttributeType4DefendDamageModifyPercent        int16 `bns:"attribute-type-4-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-4-defend-damage-modify-percent" xml:"attribute-type-4-defend-damage-modify-percent,attr"`
	AttributeType5DefendDamageModifyPercent        int16 `bns:"attribute-type-5-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-5-defend-damage-modify-percent" xml:"attribute-type-5-defend-damage-modify-percent,attr"`
	AttributeType6DefendDamageModifyPercent        int16 `bns:"attribute-type-6-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-6-defend-damage-modify-percent" xml:"attribute-type-6-defend-damage-modify-percent,attr"`
	AttributeType7DefendDamageModifyPercent        int16 `bns:"attribute-type-7-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-7-defend-damage-modify-percent" xml:"attribute-type-7-defend-damage-modify-percent,attr"`
	AttributeType8DefendDamageModifyPercent        int16 `bns:"attribute-type-8-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-8-defend-damage-modify-percent" xml:"attribute-type-8-defend-damage-modify-percent,attr"`
	AttributeType9DefendDamageModifyPercent        int16 `bns:"attribute-type-9-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-9-defend-damage-modify-percent" xml:"attribute-type-9-defend-damage-modify-percent,attr"`
	AttributeType10DefendDamageModifyPercent       int16 `bns:"attribute-type-10-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-10-defend-damage-modify-percent" xml:"attribute-type-10-defend-damage-modify-percent,attr"`
	AttributeType11DefendDamageModifyPercent       int16 `bns:"attribute-type-11-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-11-defend-damage-modify-percent" xml:"attribute-type-11-defend-damage-modify-percent,attr"`
	AttributeType12DefendDamageModifyPercent       int16 `bns:"attribute-type-12-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-12-defend-damage-modify-percent" xml:"attribute-type-12-defend-damage-modify-percent,attr"`
	DefendCriticalDamageValue                      int16 `bns:"defend-critical-damage-value;max:30000;default:0" json:"defend-critical-damage-value" xml:"defend-critical-damage-value,attr"`
	DefendCriticalDamageValueEquip                 int16 `bns:"defend-critical-damage-value-equip;max:30000;default:0" json:"defend-critical-damage-value-equip" xml:"defend-critical-damage-value-equip,attr"`
	JobAbility1                                    int32 `bns:"job-ability-1;max:100000;default:0" json:"job-ability-1" xml:"job-ability-1,attr"`
	JobAbility2                                    int16 `bns:"job-ability-2;max:30000;default:0" json:"job-ability-2" xml:"job-ability-2,attr"`
	HealPowerBasePercent                           int16 `bns:"heal-power-base-percent;max:10000;default:0" json:"heal-power-base-percent" xml:"heal-power-base-percent,attr"`
	HealPowerValue                                 int16 `bns:"heal-power-value;max:30000;default:0" json:"heal-power-value" xml:"heal-power-value,attr"`
	HealPowerDiff                                  int32 `bns:"heal-power-diff;max:2000000000;default:0" json:"heal-power-diff" xml:"heal-power-diff,attr"`
	AoeDefendBasePercent                           int16 `bns:"aoe-defend-base-percent;max:10000;default:0" json:"aoe-defend-base-percent" xml:"aoe-defend-base-percent,attr"`
	AoeDefendPowerValue                            int16 `bns:"aoe-defend-power-value;max:30000;default:0" json:"aoe-defend-power-value" xml:"aoe-defend-power-value,attr"`
	AbnormalAttackBasePercent                      int16 `bns:"abnormal-attack-base-percent;max:10000;default:0" json:"abnormal-attack-base-percent" xml:"abnormal-attack-base-percent,attr"`
	AbnormalAttackPowerValue                       int16 `bns:"abnormal-attack-power-value;max:30000;default:0" json:"abnormal-attack-power-value" xml:"abnormal-attack-power-value,attr"`
	AbnormalAttackPowerValueEquip                  int16 `bns:"abnormal-attack-power-value-equip;max:30000;default:0" json:"abnormal-attack-power-value-equip" xml:"abnormal-attack-power-value-equip,attr"`
	AbnormalDefendBasePercent                      int16 `bns:"abnormal-defend-base-percent;max:10000;default:0" json:"abnormal-defend-base-percent" xml:"abnormal-defend-base-percent,attr"`
	AbnormalDefendPowerValue                       int16 `bns:"abnormal-defend-power-value;max:30000;default:0" json:"abnormal-defend-power-value" xml:"abnormal-defend-power-value,attr"`
	HatePowerEquipValue                            int16 `bns:"hate-power-equip-value;max:30000;default:0" json:"hate-power-equip-value" xml:"hate-power-equip-value,attr"`
	AdditionalExpDiffByKill                        int16 `bns:"additional-exp-diff-by-kill;max:30000;default:0" json:"additional-exp-diff-by-kill" xml:"additional-exp-diff-by-kill,attr"`
	AdditionalExpPercentByKill                     int16 `bns:"additional-exp-percent-by-kill;max:1000;default:0" json:"additional-exp-percent-by-kill" xml:"additional-exp-percent-by-kill,attr"`
	AttackAbnormalHitEquipValue                    int32 `bns:"attack-abnormal-hit-equip-value;min:-30000;max:30000;default:0" json:"attack-abnormal-hit-equip-value" xml:"attack-abnormal-hit-equip-value,attr"`
	DefendAbnormalResistanceEquipValue             int32 `bns:"defend-abnormal-resistance-equip-value;min:-30000;max:30000;default:0" json:"defend-abnormal-resistance-equip-value" xml:"defend-abnormal-resistance-equip-value,attr"`
	PotentialAttackPowerEquipMin                   int16 `bns:"potential-attack-power-equip-min;max:30000;default:0" json:"potential-attack-power-equip-min" xml:"potential-attack-power-equip-min,attr"`
	PotentialAttackPowerEquipMax                   int16 `bns:"potential-attack-power-equip-max;max:30000;default:0" json:"potential-attack-power-equip-max" xml:"potential-attack-power-equip-max,attr"`
	PotentialDefendPowerEquipValue                 int16 `bns:"potential-defend-power-equip-value;max:30000;default:0" json:"potential-defend-power-equip-value" xml:"potential-defend-power-equip-value,attr"`
	PotentialDefendResistPowerEquipValue           int16 `bns:"potential-defend-resist-power-equip-value;max:30000;default:0" json:"potential-defend-resist-power-equip-value" xml:"potential-defend-resist-power-equip-value,attr"`
	PotentialAttackHitBasePercent                  int16 `bns:"potential-attack-hit-base-percent;min:-1000;max:1000;default:0" json:"potential-attack-hit-base-percent" xml:"potential-attack-hit-base-percent,attr"`
	PotentialAttackHitValue                        int16 `bns:"potential-attack-hit-value;min:-30000;max:30000;default:0" json:"potential-attack-hit-value" xml:"potential-attack-hit-value,attr"`
	PotentialAttackPierceValue                     int16 `bns:"potential-attack-pierce-value;max:30000;default:0" json:"potential-attack-pierce-value" xml:"potential-attack-pierce-value,attr"`
	PotentialAttackCriticalBasePercent             int16 `bns:"potential-attack-critical-base-percent;max:1000;default:0" json:"potential-attack-critical-base-percent" xml:"potential-attack-critical-base-percent,attr"`
	PotentialAttackCriticalDamagePercent           int16 `bns:"potential-attack-critical-damage-percent;max:10000;default:0" json:"potential-attack-critical-damage-percent" xml:"potential-attack-critical-damage-percent,attr"`
	PotentialAttackCriticalValue                   int16 `bns:"potential-attack-critical-value;max:30000;default:0" json:"potential-attack-critical-value" xml:"potential-attack-critical-value,attr"`
	PotentialDefendCriticalBasePercent             int16 `bns:"potential-defend-critical-base-percent;max:1000;default:0" json:"potential-defend-critical-base-percent" xml:"potential-defend-critical-base-percent,attr"`
	PotentialDefendCriticalValue                   int16 `bns:"potential-defend-critical-value;max:30000;default:0" json:"potential-defend-critical-value" xml:"potential-defend-critical-value,attr"`
	PotentialDefendDodgeBasePercent                int16 `bns:"potential-defend-dodge-base-percent;max:1000;default:0" json:"potential-defend-dodge-base-percent" xml:"potential-defend-dodge-base-percent,attr"`
	PotentialDefendDodgeValue                      int16 `bns:"potential-defend-dodge-value;max:30000;default:0" json:"potential-defend-dodge-value" xml:"potential-defend-dodge-value,attr"`
	PotentialDefendParryBasePercent                int16 `bns:"potential-defend-parry-base-percent;max:1000;default:0" json:"potential-defend-parry-base-percent" xml:"potential-defend-parry-base-percent,attr"`
	PotentialDefendParryValue                      int16 `bns:"potential-defend-parry-value;max:30000;default:0" json:"potential-defend-parry-value" xml:"potential-defend-parry-value,attr"`
	PotentialAttackStiffDurationBasePercent        int16 `bns:"potential-attack-stiff-duration-base-percent;min:-1000;max:10000;default:0" json:"potential-attack-stiff-duration-base-percent" xml:"potential-attack-stiff-duration-base-percent,attr"`
	PotentialAttackStiffDurationValue              int16 `bns:"potential-attack-stiff-duration-value;max:30000;default:0" json:"potential-attack-stiff-duration-value" xml:"potential-attack-stiff-duration-value,attr"`
	PotentialDefendStiffDurationBasePercent        int16 `bns:"potential-defend-stiff-duration-base-percent;max:1000;default:0" json:"potential-defend-stiff-duration-base-percent" xml:"potential-defend-stiff-duration-base-percent,attr"`
	PotentialDefendStiffDurationValue              int16 `bns:"potential-defend-stiff-duration-value;max:30000;default:0" json:"potential-defend-stiff-duration-value" xml:"potential-defend-stiff-duration-value,attr"`
	PotentialCastDurationBasePercent               int16 `bns:"potential-cast-duration-base-percent;min:-10000;max:1000;default:0" json:"potential-cast-duration-base-percent" xml:"potential-cast-duration-base-percent,attr"`
	PotentialCastDurationValue                     int16 `bns:"potential-cast-duration-value;max:30000;default:0" json:"potential-cast-duration-value" xml:"potential-cast-duration-value,attr"`
	PotentialDefendPhysicalDamageReducePercent     int16 `bns:"potential-defend-physical-damage-reduce-percent;min:-10000;max:1000;default:0" json:"potential-defend-physical-damage-reduce-percent" xml:"potential-defend-physical-damage-reduce-percent,attr"`
	PotentialDefendForceDamageReducePercent        int16 `bns:"potential-defend-force-damage-reduce-percent;min:-10000;max:1000;default:0" json:"potential-defend-force-damage-reduce-percent" xml:"potential-defend-force-damage-reduce-percent,attr"`
	PotentialAttackDamageModifyPercent             int16 `bns:"potential-attack-damage-modify-percent;min:-1000;max:10000;default:0" json:"potential-attack-damage-modify-percent" xml:"potential-attack-damage-modify-percent,attr"`
	PotentialAttackDamageModifyDiff                int16 `bns:"potential-attack-damage-modify-diff;min:-30000;max:30000;default:0" json:"potential-attack-damage-modify-diff" xml:"potential-attack-damage-modify-diff,attr"`
	PotentialDefendDamageModifyPercent             int16 `bns:"potential-defend-damage-modify-percent;min:-10000;max:1000;default:0" json:"potential-defend-damage-modify-percent" xml:"potential-defend-damage-modify-percent,attr"`
	PotentialDefendDamageModifyDiff                int16 `bns:"potential-defend-damage-modify-diff;min:-30000;max:30000;default:0" json:"potential-defend-damage-modify-diff" xml:"potential-defend-damage-modify-diff,attr"`
	PotentialAttackConcentrateValue                int16 `bns:"potential-attack-concentrate-value;max:10000;default:0" json:"potential-attack-concentrate-value" xml:"potential-attack-concentrate-value,attr"`
	PotentialDefendPerfectParryReducePercent       int16 `bns:"potential-defend-perfect-parry-reduce-percent;max:10000;default:0" json:"potential-defend-perfect-parry-reduce-percent" xml:"potential-defend-perfect-parry-reduce-percent,attr"`
	PotentialDefendCounterReducePercent            int16 `bns:"potential-defend-counter-reduce-percent;max:10000;default:0" json:"potential-defend-counter-reduce-percent" xml:"potential-defend-counter-reduce-percent,attr"`
	PotentialMaxHp                                 int32 `bns:"potential-max-hp;max:2000000000;default:0" json:"potential-max-hp" xml:"potential-max-hp,attr"`
	PotentialHpRegen                               int32 `bns:"potential-hp-regen;max:2000000000;default:0" json:"potential-hp-regen" xml:"potential-hp-regen,attr"`
	PotentialHpRegenCombat                         int32 `bns:"potential-hp-regen-combat;max:2000000000;default:0" json:"potential-hp-regen-combat" xml:"potential-hp-regen-combat,attr"`
	PotentialMaxGuardGauge                         int32 `bns:"potential-max-guard-gauge;max:2000000000;default:0" json:"potential-max-guard-gauge" xml:"potential-max-guard-gauge,attr"`
	PotentialPveBossLevelNpcAttackPowerEquipMin    int16 `bns:"potential-pve-boss-level-npc-attack-power-equip-min;max:30000;default:0" json:"potential-pve-boss-level-npc-attack-power-equip-min" xml:"potential-pve-boss-level-npc-attack-power-equip-min,attr"`
	PotentialPveBossLevelNpcAttackPowerEquipMax    int16 `bns:"potential-pve-boss-level-npc-attack-power-equip-max;max:30000;default:0" json:"potential-pve-boss-level-npc-attack-power-equip-max" xml:"potential-pve-boss-level-npc-attack-power-equip-max,attr"`
	PotentialPveBossLevelNpcDefendPowerEquipValue  int16 `bns:"potential-pve-boss-level-npc-defend-power-equip-value;max:30000;default:0" json:"potential-pve-boss-level-npc-defend-power-equip-value" xml:"potential-pve-boss-level-npc-defend-power-equip-value,attr"`
	PotentialPvpAttackPowerEquipMin                int16 `bns:"potential-pvp-attack-power-equip-min;max:30000;default:0" json:"potential-pvp-attack-power-equip-min" xml:"potential-pvp-attack-power-equip-min,attr"`
	PotentialPvpAttackPowerEquipMax                int16 `bns:"potential-pvp-attack-power-equip-max;max:30000;default:0" json:"potential-pvp-attack-power-equip-max" xml:"potential-pvp-attack-power-equip-max,attr"`
	PotentialPvpDefendPowerEquipValue              int16 `bns:"potential-pvp-defend-power-equip-value;max:30000;default:0" json:"potential-pvp-defend-power-equip-value" xml:"potential-pvp-defend-power-equip-value,attr"`
	PotentialAttackAttributeValueEquip             int16 `bns:"potential-attack-attribute-value-equip;max:30000;default:0" json:"potential-attack-attribute-value-equip" xml:"potential-attack-attribute-value-equip,attr"`
	PotentialAbnormalAttackPowerValueEquip         int16 `bns:"potential-abnormal-attack-power-value-equip;max:30000;default:0" json:"potential-abnormal-attack-power-value-equip" xml:"potential-abnormal-attack-power-value-equip,attr"`
	PotentialAbnormalDefendPowerValue              int16 `bns:"potential-abnormal-defend-power-value;max:30000;default:0" json:"potential-abnormal-defend-power-value" xml:"potential-abnormal-defend-power-value,attr"`
	PotentialHealPowerValue                        int16 `bns:"potential-heal-power-value;max:30000;default:0" json:"potential-heal-power-value" xml:"potential-heal-power-value,attr"`
	PotentialAttackCriticalDamageValueEquip        int16 `bns:"potential-attack-critical-damage-value-equip;max:30000;default:0" json:"potential-attack-critical-damage-value-equip" xml:"potential-attack-critical-damage-value-equip,attr"`
	ItemSoundMove                                  string `bns:"item-sound-move;max:256" json:"item-sound-move" xml:"item-sound-move,attr"`
	ItemSoundDragstart                             string `bns:"item-sound-dragstart;max:256" json:"item-sound-dragstart" xml:"item-sound-dragstart,attr"`
	ItemSoundItemdrop                              string `bns:"item-sound-itemdrop;max:256" json:"item-sound-itemdrop" xml:"item-sound-itemdrop,attr"`
	MainAbility                                    ItemMainAbility `bns:"main-ability;repeat:2;max:0;default:none" json:"main-ability" xml:"main-ability,attr"`
	PccafeNcsoftKoreaOnly                          bool `bns:"pccafe-ncsoft-korea-only;max:0;default:n" json:"pccafe-ncsoft-korea-only" xml:"pccafe-ncsoft-korea-only,attr"`
	GrowthId                                       int32 `bns:"growth-id;min:-2147483647;default:0" json:"growth-id" xml:"growth-id,attr"`
	GrowthLevelMax                                 int8 `bns:"growth-level-max;min:-128;max:127;default:1" json:"growth-level-max" xml:"growth-level-max,attr"`
	GrowthStep                                     int8 `bns:"growth-step;max:3;default:0" json:"growth-step" xml:"growth-step,attr"`
	GrowthEfficientLevel                           int8 `bns:"growth-efficient-level;min:1;max:100;default:1" json:"growth-efficient-level" xml:"growth-efficient-level,attr"`
	GrowthExpScale                                 int16 `bns:"growth-exp-scale;min:-32768;max:32767;default:1000" json:"growth-exp-scale" xml:"growth-exp-scale,attr"`
	RandomOptionGroupId                            int32 `bns:"random-option-group-id;min:-2147483647;default:0" json:"random-option-group-id" xml:"random-option-group-id,attr"`
	HasRandomOptionGroupDataFlag                   int32 `bns:"has-random-option-group-data-flag;min:-2147483647;default:0" json:"has-random-option-group-data-flag" xml:"has-random-option-group-data-flag,attr"`
	GrowthRecipeExpMin                             int32 `bns:"growth-recipe-exp-min;min:-2147483647;default:0" json:"growth-recipe-exp-min" xml:"growth-recipe-exp-min,attr"`
	GrowthRecipeExpMax                             int32 `bns:"growth-recipe-exp-max;min:-2147483647;default:0" json:"growth-recipe-exp-max" xml:"growth-recipe-exp-max,attr"`
	GrowthRecipeExp                                []int32 `bns:"growth-recipe-exp;repeat:4;min:-2147483647;default:0" json:"growth-recipe-exp" xml:"growth-recipe-exp,attr"`
	GrowthRecipeCost                               int32 `bns:"growth-recipe-cost;min:-2147483647;default:0" json:"growth-recipe-cost" xml:"growth-recipe-cost,attr"`
	GrowthRecipeMaterial                           []string `bns:"growth-recipe-material;repeat:6;max:0" json:"growth-recipe-material" xml:"growth-recipe-material,attr"`
	GrowthRecipeMaterialCount                      []int16 `bns:"growth-recipe-material-count;repeat:6;min:-32768;max:32767;default:0" json:"growth-recipe-material-count" xml:"growth-recipe-material-count,attr"`
	GrowthFailProbability                          int8 `bns:"growth-fail-probability;max:100;default:0" json:"growth-fail-probability" xml:"growth-fail-probability,attr"`
	AwakeningRecipeCost                            int32 `bns:"awakening-recipe-cost;min:-2147483647;default:0" json:"awakening-recipe-cost" xml:"awakening-recipe-cost,attr"`
	AwakeningRecipeMaterial                        []string `bns:"awakening-recipe-material;repeat:6;max:0" json:"awakening-recipe-material" xml:"awakening-recipe-material,attr"`
	AwakeningRecipeMaterialCount                   []int16 `bns:"awakening-recipe-material-count;repeat:6;min:-32768;max:32767;default:0" json:"awakening-recipe-material-count" xml:"awakening-recipe-material-count,attr"`
	DisposeAwakeningFeedItem                       bool `bns:"dispose-awakening-feed-item;max:0;default:n" json:"dispose-awakening-feed-item" xml:"dispose-awakening-feed-item,attr"`
	DisposeAwakeningMaterial                       bool `bns:"dispose-awakening-material;max:0;default:y" json:"dispose-awakening-material" xml:"dispose-awakening-material,attr"`
	RequiredFeedItemBrandForGrowth                 string `bns:"required-feed-item-brand-for-growth;max:0" json:"required-feed-item-brand-for-growth" xml:"required-feed-item-brand-for-growth,attr"`
	RequiredFeedItemForGrowth                      string `bns:"required-feed-item-for-growth;max:0" json:"required-feed-item-for-growth" xml:"required-feed-item-for-growth,attr"`
	RequiredSeedItemGrowthCourse                   ItemRequiredSeedItemGrowthCourse `bns:"required-seed-item-growth-course;max:0;default:none" json:"required-seed-item-growth-course" xml:"required-seed-item-growth-course,attr"`
	RequiredSeedItemConditionType                  ItemRequiredSeedItemConditionType `bns:"required-seed-item-condition-type;max:0;default:all" json:"required-seed-item-condition-type" xml:"required-seed-item-condition-type,attr"`
	RequiredSeedItemEquipLevelMin                  int8 `bns:"required-seed-item-equip-level-min;min:-128;max:127;default:0" json:"required-seed-item-equip-level-min" xml:"required-seed-item-equip-level-min,attr"`
	RequiredSeedItemEquipLevelMax                  int8 `bns:"required-seed-item-equip-level-max;min:-128;max:127;default:0" json:"required-seed-item-equip-level-max" xml:"required-seed-item-equip-level-max,attr"`
	RequiredFeedItemBrandForAwakening              string `bns:"required-feed-item-brand-for-awakening;max:0" json:"required-feed-item-brand-for-awakening" xml:"required-feed-item-brand-for-awakening,attr"`
	RequiredFeedItemConditionType                  ItemRequiredFeedItemConditionType `bns:"required-feed-item-condition-type;max:0;default:all" json:"required-feed-item-condition-type" xml:"required-feed-item-condition-type,attr"`
	RequiredFeedItemLevelMin                       int8 `bns:"required-feed-item-level-min;min:-128;max:127;default:0" json:"required-feed-item-level-min" xml:"required-feed-item-level-min,attr"`
	AwakeningTargetItem                            []string `bns:"awakening-target-item;repeat:5;max:0" json:"awakening-target-item" xml:"awakening-target-item,attr"`
	RequiredAwakeningBmItemCount                   int16 `bns:"required-awakening-bm-item-count;max:1000;default:0" json:"required-awakening-bm-item-count" xml:"required-awakening-bm-item-count,attr"`
	AwakeningProbability                           int8 `bns:"awakening-probability;min:1;max:100;default:100" json:"awakening-probability" xml:"awakening-probability,attr"`
	AwakeningFailEffect                            string `bns:"awakening-fail-effect;max:0" json:"awakening-fail-effect" xml:"awakening-fail-effect,attr"`
	LockEnable                                     bool `bns:"lock-enable;max:0;default:n" json:"lock-enable" xml:"lock-enable,attr"`
	TimeLimitType                                  ItemTimeLimitType `bns:"time-limit-type;max:0;default:none" json:"time-limit-type" xml:"time-limit-type,attr"`
	UsableDuration                                 int32 `bns:"usable-duration;default:0" json:"usable-duration" xml:"usable-duration,attr"`
	FixedExpirationTime                            string `bns:"fixed-expiration-time;max:0" json:"fixed-expiration-time" xml:"fixed-expiration-time,attr"`
	DeleteExpirationType                           ItemDeleteExpirationType `bns:"delete-expiration-type;max:0;default:none" json:"delete-expiration-type" xml:"delete-expiration-type,attr"`
	EventInfo                                      string `bns:"event-info;max:0" json:"event-info" xml:"event-info,attr"`
	ShowRewardPreview                              bool `bns:"show-reward-preview;max:0;default:n" json:"show-reward-preview" xml:"show-reward-preview,attr"`
	AccountPostCharge                              string `bns:"account-post-charge;max:0" json:"account-post-charge" xml:"account-post-charge,attr"`
	FusionCategory1                                ItemFusionCategory1 `bns:"fusion-category-1;max:0;default:none" json:"fusion-category-1" xml:"fusion-category-1,attr"`
	FusionCategory2                                ItemFusionCategory2 `bns:"fusion-category-2;max:0;default:none" json:"fusion-category-2" xml:"fusion-category-2,attr"`
	FusionScore                                    int32 `bns:"fusion-score;min:-2147483647;default:0" json:"fusion-score" xml:"fusion-score,attr"`
	BoastEventType                                 ItemBoastEventType `bns:"boast-event-type;max:0;default:none" json:"boast-event-type" xml:"boast-event-type,attr"`
	ImproveId                                      int32 `bns:"improve-id;default:0" json:"improve-id" xml:"improve-id,attr"`
	ImproveLevel                                   int8 `bns:"improve-level;max:127;default:0" json:"improve-level" xml:"improve-level,attr"`
	ImproveNextItem                                string `bns:"improve-next-item;max:0" json:"improve-next-item" xml:"improve-next-item,attr"`
	ImprovePrevItem                                string `bns:"improve-prev-item;max:0" json:"improve-prev-item" xml:"improve-prev-item,attr"`
	JobChangeItemExchangeGroup                     string `bns:"job-change-item-exchange-group;max:0" json:"job-change-item-exchange-group" xml:"job-change-item-exchange-group,attr"`
	ItemGeneration                                 int32 `bns:"item-generation;default:0" json:"item-generation" xml:"item-generation,attr"`
	ManipulateZoneEnv2List                         []string `bns:"manipulate-zone-env2-list;repeat:10;max:0" json:"manipulate-zone-env2-list" xml:"manipulate-zone-env2-list,attr"`
	Name2                                          string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Nickname                                       string `bns:"nickname;max:0" json:"nickname" xml:"nickname,attr"`
	StageNumber                                    int8 `bns:"stage-number;max:100;default:0" json:"stage-number" xml:"stage-number,attr"`
	TagIcon                                        models.Icon `bns:"tag-icon;max:32767" json:"tag-icon" xml:"tag-icon,attr"`
	TagIconGrade                                   models.Icon `bns:"tag-icon-grade;max:32767" json:"tag-icon-grade" xml:"tag-icon-grade,attr"`
	Icon                                           models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	KunMesh                                        string `bns:"kun-mesh;max:256" json:"kun-mesh" xml:"kun-mesh,attr"`
	GonMaleMesh                                    string `bns:"gon-male-mesh;max:256" json:"gon-male-mesh" xml:"gon-male-mesh,attr"`
	GonFemaleMesh                                  string `bns:"gon-female-mesh;max:256" json:"gon-female-mesh" xml:"gon-female-mesh,attr"`
	LynMaleMesh                                    string `bns:"lyn-male-mesh;max:256" json:"lyn-male-mesh" xml:"lyn-male-mesh,attr"`
	LynFemaleMesh                                  string `bns:"lyn-female-mesh;max:256" json:"lyn-female-mesh" xml:"lyn-female-mesh,attr"`
	JinMaleMesh                                    string `bns:"jin-male-mesh;max:256" json:"jin-male-mesh" xml:"jin-male-mesh,attr"`
	JinFemaleMesh                                  string `bns:"jin-female-mesh;max:256" json:"jin-female-mesh" xml:"jin-female-mesh,attr"`
	CatMesh                                        string `bns:"cat-mesh;max:256" json:"cat-mesh" xml:"cat-mesh,attr"`
	KunMeshCol                                     []string `bns:"kun-mesh-col;repeat:3;max:256" json:"kun-mesh-col" xml:"kun-mesh-col,attr"`
	GonMaleMeshCol                                 []string `bns:"gon-male-mesh-col;repeat:3;max:256" json:"gon-male-mesh-col" xml:"gon-male-mesh-col,attr"`
	GonFemaleMeshCol                               []string `bns:"gon-female-mesh-col;repeat:3;max:256" json:"gon-female-mesh-col" xml:"gon-female-mesh-col,attr"`
	LynMaleMeshCol                                 []string `bns:"lyn-male-mesh-col;repeat:3;max:256" json:"lyn-male-mesh-col" xml:"lyn-male-mesh-col,attr"`
	LynFemaleMeshCol                               []string `bns:"lyn-female-mesh-col;repeat:3;max:256" json:"lyn-female-mesh-col" xml:"lyn-female-mesh-col,attr"`
	JinMaleMeshCol                                 []string `bns:"jin-male-mesh-col;repeat:3;max:256" json:"jin-male-mesh-col" xml:"jin-male-mesh-col,attr"`
	JinFemaleMeshCol                               []string `bns:"jin-female-mesh-col;repeat:3;max:256" json:"jin-female-mesh-col" xml:"jin-female-mesh-col,attr"`
	CatMeshCol                                     []string `bns:"cat-mesh-col;repeat:3;max:256" json:"cat-mesh-col" xml:"cat-mesh-col,attr"`
	MeshId                                         string `bns:"mesh-id;max:256" json:"mesh-id" xml:"mesh-id,attr"`
	MeshId2                                        string `bns:"mesh-id-2;max:256" json:"mesh-id-2" xml:"mesh-id-2,attr"`
	TalkMesh                                       string `bns:"talk-mesh;max:256" json:"talk-mesh" xml:"talk-mesh,attr"`
	TalkAnimset                                    string `bns:"talk-animset;max:256" json:"talk-animset" xml:"talk-animset,attr"`
	MeshCol                                        []string `bns:"mesh-col;repeat:3;max:256" json:"mesh-col" xml:"mesh-col,attr"`
	MeshAnimset                                    string `bns:"mesh-animset;max:256" json:"mesh-animset" xml:"mesh-animset,attr"`
	MeshAnimtree                                   string `bns:"mesh-animtree;max:256" json:"mesh-animtree" xml:"mesh-animtree,attr"`
	MeshAttach                                     bool `bns:"mesh-attach;max:0;default:n" json:"mesh-attach" xml:"mesh-attach,attr"`
	HideBeard                                      bool `bns:"hide-beard;max:0;default:n" json:"hide-beard" xml:"hide-beard,attr"`
	HideName                                       bool `bns:"hide-name;max:0;default:n" json:"hide-name" xml:"hide-name,attr"`
	GuildItem                                      bool `bns:"guild-item;max:0;default:n" json:"guild-item" xml:"guild-item,attr"`
	Description2                                   string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	Description4Title                              string `bns:"description4-title;max:0" json:"description4-title" xml:"description4-title,attr"`
	Description5Title                              string `bns:"description5-title;max:0" json:"description5-title" xml:"description5-title,attr"`
	Description6Title                              string `bns:"description6-title;max:0" json:"description6-title" xml:"description6-title,attr"`
	Description4                                   string `bns:"description4;max:0" json:"description4" xml:"description4,attr"`
	Description5                                   string `bns:"description5;max:0" json:"description5" xml:"description5,attr"`
	Description6                                   string `bns:"description6;max:0" json:"description6" xml:"description6,attr"`
	Description7                                   string `bns:"description7;max:0" json:"description7" xml:"description7,attr"`
	MainInfo                                       string `bns:"main-info;max:0" json:"main-info" xml:"main-info,attr"`
	SubInfo                                        string `bns:"sub-info;max:0" json:"sub-info" xml:"sub-info,attr"`
	IdentifyMainInfo                               string `bns:"identify-main-info;max:0" json:"identify-main-info" xml:"identify-main-info,attr"`
	IdentifySubInfo                                string `bns:"identify-sub-info;max:0" json:"identify-sub-info" xml:"identify-sub-info,attr"`
	IdentifyDescription                            string `bns:"identify-description;max:0" json:"identify-description" xml:"identify-description,attr"`
	LegendTransformTitleName                       string `bns:"legend-transform-title-name;max:0" json:"legend-transform-title-name" xml:"legend-transform-title-name,attr"`
	UiIconState                                    ItemUiIconState `bns:"ui-icon-state;max:0;default:none" json:"ui-icon-state" xml:"ui-icon-state,attr"`
	Message                                        []string `bns:"message;repeat:9;max:0" json:"message" xml:"message,attr"`
	InvokeFxMsg                                    bool `bns:"invoke-fx-msg;max:0;default:n" json:"invoke-fx-msg" xml:"invoke-fx-msg,attr"`
	TooltipInfo                                    string `bns:"tooltip_info;max:100" json:"tooltip_info" xml:"tooltip_info,attr"`
	ItemScore                                      int32 `bns:"item-score;min:-2147483647;default:0" json:"item-score" xml:"item-score,attr"`
	ItemStyle                                      ItemItemStyle `bns:"item-style;max:0;default:none" json:"item-style" xml:"item-style,attr"`
	ReleaseContentsGroup                           int16 `bns:"release-contents-group;max:32767;default:0" json:"release-contents-group" xml:"release-contents-group,attr"`
	RandomoptionResetCostGroup                     string `bns:"randomoption-reset-cost-group;max:0" json:"randomoption-reset-cost-group" xml:"randomoption-reset-cost-group,attr"`
	RecommendInItemGrowth                          bool `bns:"recommend-in-item-growth;max:0;default:n" json:"recommend-in-item-growth" xml:"recommend-in-item-growth,attr"`
	ItemWeapon                                     ItemWeapon `bns:"weapon" json:"weapon" xml:"weapon"`
	ItemCostume                                    ItemCostume `bns:"costume" json:"costume" xml:"costume"`
	ItemGrocery                                    ItemGrocery `bns:"grocery" json:"grocery" xml:"grocery"`
	ItemGem                                        ItemGem `bns:"gem" json:"gem" xml:"gem"`
	ItemAccessory                                  ItemAccessory `bns:"accessory" json:"accessory" xml:"accessory"`
	ItemEnchant                                    ItemEnchant `bns:"enchant" json:"enchant" xml:"enchant"`
}

// 指定表名
func (Item) TableName() string {
	return "ItemData.xml"
}

// 指定版本
func (Item) TableVersion() string {
	return "66.0"
}


// ItemGameCategory1 枚举类型定义
type ItemGameCategory1 string

const (
	ItemGameCategory1_NONE ItemGameCategory1 = "none"
	ItemGameCategory1_EQUIP ItemGameCategory1 = "equip"
	ItemGameCategory1_ENCHANT ItemGameCategory1 = "enchant"
	ItemGameCategory1_CONSUMABLE ItemGameCategory1 = "consumable"
	ItemGameCategory1_PRODUCTION ItemGameCategory1 = "production"
	ItemGameCategory1_EXCHANGE ItemGameCategory1 = "exchange"
	ItemGameCategory1_BOX ItemGameCategory1 = "box"
)

func (t *ItemGameCategory1) UnmarshalText(text []byte) error {
	*t = ItemGameCategory1(string(text))
	return nil
}


// ItemGameCategory2 枚举类型定义
type ItemGameCategory2 string

const (
	ItemGameCategory2_NONE ItemGameCategory2 = "none"
	ItemGameCategory2_WEAPON ItemGameCategory2 = "weapon"
	ItemGameCategory2_ACCESSORY ItemGameCategory2 = "accessory"
	ItemGameCategory2_DRESS ItemGameCategory2 = "dress"
	ItemGameCategory2_EQUIP_GEM ItemGameCategory2 = "equip-gem"
	ItemGameCategory2_WEAPON_GEM ItemGameCategory2 = "weapon-gem"
	ItemGameCategory2_BUILD_UP_STONE ItemGameCategory2 = "build-up-stone"
	ItemGameCategory2_BADGE ItemGameCategory2 = "badge"
	ItemGameCategory2_RELIC ItemGameCategory2 = "relic"
	ItemGameCategory2_SKILL_TRAIN_BY_ITEM_EXTRACT ItemGameCategory2 = "skill-train-by-item-extract"
	ItemGameCategory2_MEDICINE ItemGameCategory2 = "medicine"
	ItemGameCategory2_FOOD ItemGameCategory2 = "food"
	ItemGameCategory2_TOOL ItemGameCategory2 = "tool"
	ItemGameCategory2_TALISMAN ItemGameCategory2 = "talisman"
	ItemGameCategory2_EQUIP_MATERIAL ItemGameCategory2 = "equip-material"
	ItemGameCategory2_UNION_MATERIAL ItemGameCategory2 = "union-material"
	ItemGameCategory2_DRESS_MATERIAL ItemGameCategory2 = "dress-material"
	ItemGameCategory2_ETC_MATERIAL ItemGameCategory2 = "etc-material"
	ItemGameCategory2_COIN ItemGameCategory2 = "coin"
	ItemGameCategory2_DEED ItemGameCategory2 = "deed"
	ItemGameCategory2_QUEST ItemGameCategory2 = "quest"
	ItemGameCategory2_ETC_CHANGE ItemGameCategory2 = "etc-change"
	ItemGameCategory2_WEAPON_BOX ItemGameCategory2 = "weapon-box"
	ItemGameCategory2_ACCESSORY_BOX ItemGameCategory2 = "accessory-box"
	ItemGameCategory2_DRESS_BOX ItemGameCategory2 = "dress-box"
	ItemGameCategory2_EQUIP_GEM_BOX ItemGameCategory2 = "equip-gem-box"
	ItemGameCategory2_WEAPON_GEM_BOX ItemGameCategory2 = "weapon-gem-box"
	ItemGameCategory2_MATERIAL_BOX ItemGameCategory2 = "material-box"
	ItemGameCategory2_BOOTY_BOX ItemGameCategory2 = "booty-box"
	ItemGameCategory2_ETC_BOX ItemGameCategory2 = "etc-box"
)

func (t *ItemGameCategory2) UnmarshalText(text []byte) error {
	*t = ItemGameCategory2(string(text))
	return nil
}


// ItemGameCategory3 枚举类型定义
type ItemGameCategory3 string

const (
	ItemGameCategory3_NONE ItemGameCategory3 = "none"
	ItemGameCategory3_SWORD ItemGameCategory3 = "sword"
	ItemGameCategory3_GAUNTLET ItemGameCategory3 = "gauntlet"
	ItemGameCategory3_AURA_BANGLE ItemGameCategory3 = "aura-bangle"
	ItemGameCategory3_AXE ItemGameCategory3 = "axe"
	ItemGameCategory3_DAGGER ItemGameCategory3 = "dagger"
	ItemGameCategory3_STAFF ItemGameCategory3 = "staff"
	ItemGameCategory3_LYN_SWORD ItemGameCategory3 = "lyn-sword"
	ItemGameCategory3_WARLOCK_DAGGER ItemGameCategory3 = "warlock-dagger"
	ItemGameCategory3_SOUL_FIGHTER_GAUNTLET ItemGameCategory3 = "soul-fighter-gauntlet"
	ItemGameCategory3_GUN ItemGameCategory3 = "gun"
	ItemGameCategory3_GREAT_SWORD ItemGameCategory3 = "great-sword"
	ItemGameCategory3_LONG_BOW ItemGameCategory3 = "long-bow"
	ItemGameCategory3_SPEAR ItemGameCategory3 = "spear"
	ItemGameCategory3_ORB ItemGameCategory3 = "orb"
	ItemGameCategory3_DUAL_BLADE ItemGameCategory3 = "dual-blade"
	ItemGameCategory3_INSTRUMENT ItemGameCategory3 = "instrument"
	ItemGameCategory3_NECKLACE ItemGameCategory3 = "necklace"
	ItemGameCategory3_RING ItemGameCategory3 = "ring"
	ItemGameCategory3_EARRING ItemGameCategory3 = "earring"
	ItemGameCategory3_BRACELET ItemGameCategory3 = "bracelet"
	ItemGameCategory3_BELT ItemGameCategory3 = "belt"
	ItemGameCategory3_GLOVES ItemGameCategory3 = "gloves"
	ItemGameCategory3_SOUL ItemGameCategory3 = "soul"
	ItemGameCategory3_SOUL_2 ItemGameCategory3 = "soul-2"
	ItemGameCategory3_RUNE_1 ItemGameCategory3 = "rune-1"
	ItemGameCategory3_RUNE_2 ItemGameCategory3 = "rune-2"
	ItemGameCategory3_PET ItemGameCategory3 = "pet"
	ItemGameCategory3_NOVA ItemGameCategory3 = "nova"
	ItemGameCategory3_VEHICLE ItemGameCategory3 = "vehicle"
	ItemGameCategory3_NORMAL_STATE_APPEARANCE ItemGameCategory3 = "normal-state-appearance"
	ItemGameCategory3_IDLE_STATE_APPEARANCE ItemGameCategory3 = "idle-state-appearance"
	ItemGameCategory3_CHATTING_SYMBOL ItemGameCategory3 = "chatting-symbol"
	ItemGameCategory3_PORTRAIT_APPEARANCE ItemGameCategory3 = "portrait-appearance"
	ItemGameCategory3_HYPERMOVE_APPEARANCE ItemGameCategory3 = "hypermove-appearance"
	ItemGameCategory3_NAME_PLATE_APPEARANCE ItemGameCategory3 = "name-plate-appearance"
	ItemGameCategory3_SPEECH_BUBBLE_APPEARANCE ItemGameCategory3 = "speech-bubble-appearance"
	ItemGameCategory3_TALK_SOCIAL ItemGameCategory3 = "talk-social"
	ItemGameCategory3_ARMLET_1 ItemGameCategory3 = "armlet-1"
	ItemGameCategory3_ARMLET_2 ItemGameCategory3 = "armlet-2"
	ItemGameCategory3_COSTUME ItemGameCategory3 = "costume"
	ItemGameCategory3_HEAD_ATTACH ItemGameCategory3 = "head-attach"
	ItemGameCategory3_FACE_ATTACH ItemGameCategory3 = "face-attach"
	ItemGameCategory3_COSTUME_ATTACH ItemGameCategory3 = "costume-attach"
	ItemGameCategory3_SUMMONED_PET_COSTUME ItemGameCategory3 = "summoned-pet-costume"
	ItemGameCategory3_SUMMONED_PET_HAT ItemGameCategory3 = "summoned-pet-hat"
	ItemGameCategory3_SUMMONED_PET_ATTACH ItemGameCategory3 = "summoned-pet-attach"
	ItemGameCategory3_GAM1 ItemGameCategory3 = "gam1"
	ItemGameCategory3_GAN2 ItemGameCategory3 = "gan2"
	ItemGameCategory3_JIN3 ItemGameCategory3 = "jin3"
	ItemGameCategory3_SON4 ItemGameCategory3 = "son4"
	ItemGameCategory3_RI5 ItemGameCategory3 = "ri5"
	ItemGameCategory3_GON6 ItemGameCategory3 = "gon6"
	ItemGameCategory3_TAE7 ItemGameCategory3 = "tae7"
	ItemGameCategory3_GEON8 ItemGameCategory3 = "geon8"
	ItemGameCategory3_SYNTHESIS_GEM ItemGameCategory3 = "synthesis-gem"
	ItemGameCategory3_FEED_GEM ItemGameCategory3 = "feed-gem"
	ItemGameCategory3_DIAMOND ItemGameCategory3 = "diamond"
	ItemGameCategory3_RUBY ItemGameCategory3 = "ruby"
	ItemGameCategory3_TOPAZ ItemGameCategory3 = "topaz"
	ItemGameCategory3_SAPPHIRE ItemGameCategory3 = "sapphire"
	ItemGameCategory3_JADE ItemGameCategory3 = "jade"
	ItemGameCategory3_EMERALD ItemGameCategory3 = "emerald"
	ItemGameCategory3_AMETHYST ItemGameCategory3 = "amethyst"
	ItemGameCategory3_AQUAMARINE ItemGameCategory3 = "aquamarine"
	ItemGameCategory3_AMBER ItemGameCategory3 = "amber"
	ItemGameCategory3_OBSIDIAN ItemGameCategory3 = "obsidian"
	ItemGameCategory3_GARNET ItemGameCategory3 = "garnet"
	ItemGameCategory3_RUBY_TOPAZ ItemGameCategory3 = "ruby-topaz"
	ItemGameCategory3_RUBY_SAPPHIRE ItemGameCategory3 = "ruby-sapphire"
	ItemGameCategory3_RUBY_JADE ItemGameCategory3 = "ruby-jade"
	ItemGameCategory3_RUBY_AMETHYST ItemGameCategory3 = "ruby-amethyst"
	ItemGameCategory3_RUBY_EMERALD ItemGameCategory3 = "ruby-emerald"
	ItemGameCategory3_RUBY_DIAMOND ItemGameCategory3 = "ruby-diamond"
	ItemGameCategory3_TOPAZ_SAPPHIRE ItemGameCategory3 = "topaz-sapphire"
	ItemGameCategory3_TOPAZ_JADE ItemGameCategory3 = "topaz-jade"
	ItemGameCategory3_TOPAZ_AMETHYST ItemGameCategory3 = "topaz-amethyst"
	ItemGameCategory3_TOPAZ_EMERALD ItemGameCategory3 = "topaz-emerald"
	ItemGameCategory3_TOPAZ_DIAMOND ItemGameCategory3 = "topaz-diamond"
	ItemGameCategory3_SAPPHIRE_JADE ItemGameCategory3 = "sapphire-jade"
	ItemGameCategory3_SAPPHIRE_AMETHYST ItemGameCategory3 = "sapphire-amethyst"
	ItemGameCategory3_SAPPHIRE_EMERALD ItemGameCategory3 = "sapphire-emerald"
	ItemGameCategory3_SAPPHIRE_DIAMOND ItemGameCategory3 = "sapphire-diamond"
	ItemGameCategory3_JADE_AMETHYST ItemGameCategory3 = "jade-amethyst"
	ItemGameCategory3_JADE_EMERALD ItemGameCategory3 = "jade-emerald"
	ItemGameCategory3_JADE_DIAMOND ItemGameCategory3 = "jade-diamond"
	ItemGameCategory3_AMETHYST_EMERALD ItemGameCategory3 = "amethyst-emerald"
	ItemGameCategory3_AMETHYST_DIAMOND ItemGameCategory3 = "amethyst-diamond"
	ItemGameCategory3_EMERALD_DIAMOND ItemGameCategory3 = "emerald-diamond"
	ItemGameCategory3_AQUAMARINE_DIAMOND ItemGameCategory3 = "aquamarine-diamond"
	ItemGameCategory3_AMBER_DIAMOND ItemGameCategory3 = "amber-diamond"
	ItemGameCategory3_OBSIDIAN_GARNET ItemGameCategory3 = "obsidian-garnet"
	ItemGameCategory3_CORUNDUM_WHITE ItemGameCategory3 = "corundum-white"
	ItemGameCategory3_CORUNDUM_BLACK ItemGameCategory3 = "corundum-black"
	ItemGameCategory3_CORUNDUM_PINK ItemGameCategory3 = "corundum-pink"
	ItemGameCategory3_CORUNDUM_YELLOW ItemGameCategory3 = "corundum-yellow"
	ItemGameCategory3_CORUNDUM_BLUEGREEN ItemGameCategory3 = "corundum-bluegreen"
	ItemGameCategory3_CORUNDUM_BLUE ItemGameCategory3 = "corundum-blue"
	ItemGameCategory3_CORUNDUM_AQUAMARINE ItemGameCategory3 = "corundum-aquamarine"
	ItemGameCategory3_CORUNDUM_AMBER ItemGameCategory3 = "corundum-amber"
	ItemGameCategory3_CORUNDUM_RUBY ItemGameCategory3 = "corundum-ruby"
	ItemGameCategory3_CORUNDUM_AMETHYST ItemGameCategory3 = "corundum-amethyst"
	ItemGameCategory3_CORUNDUM_JADE ItemGameCategory3 = "corundum-jade"
	ItemGameCategory3_SKILL_STONE ItemGameCategory3 = "skill-stone"
	ItemGameCategory3_SKILL_STONE_1 ItemGameCategory3 = "skill-stone-1"
	ItemGameCategory3_SKILL_STONE_2 ItemGameCategory3 = "skill-stone-2"
	ItemGameCategory3_ACCESSORY_STONE ItemGameCategory3 = "accessory-stone"
	ItemGameCategory3_WEAPON_SOUL_GEM ItemGameCategory3 = "weapon-soul-gem"
	ItemGameCategory3_REGENERATE_POTION ItemGameCategory3 = "regenerate-potion"
	ItemGameCategory3_HEAL_POTION ItemGameCategory3 = "heal-potion"
	ItemGameCategory3_SECRET_POTION ItemGameCategory3 = "secret-potion"
	ItemGameCategory3_DETOX_POTION ItemGameCategory3 = "detox-potion"
	ItemGameCategory3_MAGIC_POTION ItemGameCategory3 = "magic-potion"
	ItemGameCategory3_HWAN_DAN ItemGameCategory3 = "hwan-dan"
	ItemGameCategory3_COOK ItemGameCategory3 = "cook"
	ItemGameCategory3_EXP_COOK ItemGameCategory3 = "exp-cook"
	ItemGameCategory3_ALCOHOL ItemGameCategory3 = "alcohol"
	ItemGameCategory3_NORMAL_REPAIR_TOOL ItemGameCategory3 = "normal-repair-tool"
	ItemGameCategory3_URGENCY_REPAIR_TOOL ItemGameCategory3 = "urgency-repair-tool"
	ItemGameCategory3_KEY ItemGameCategory3 = "key"
	ItemGameCategory3_WEAPON_GEM_MAKE ItemGameCategory3 = "weapon-gem-make"
	ItemGameCategory3_FESTIVAL_TOOL ItemGameCategory3 = "festival-tool"
	ItemGameCategory3_FISHING_GOODS ItemGameCategory3 = "fishing-goods"
	ItemGameCategory3_VOUCHER ItemGameCategory3 = "voucher"
	ItemGameCategory3_RESET_TALISMAN ItemGameCategory3 = "reset-talisman"
	ItemGameCategory3_REVIVE_TALISMAN ItemGameCategory3 = "revive-talisman"
	ItemGameCategory3_PARTY_REVIVE_TALISMAN ItemGameCategory3 = "party-revive-talisman"
	ItemGameCategory3_GROWTH_TALISMAN ItemGameCategory3 = "growth-talisman"
	ItemGameCategory3_UNSEAL_TALISMAN ItemGameCategory3 = "unseal-talisman"
	ItemGameCategory3_SEAL_TALISMAN ItemGameCategory3 = "seal-talisman"
	ItemGameCategory3_ESCAPE_TALISMAN ItemGameCategory3 = "escape-talisman"
	ItemGameCategory3_BUILD_UP_TALISMAN ItemGameCategory3 = "build-up-talisman"
	ItemGameCategory3_VALUABLES ItemGameCategory3 = "valuables"
	ItemGameCategory3_WEALTH ItemGameCategory3 = "wealth"
	ItemGameCategory3_HOLY_MATERIAL ItemGameCategory3 = "holy-material"
	ItemGameCategory3_WEAPON_MATERIAL ItemGameCategory3 = "weapon-material"
	ItemGameCategory3_PARTY_BATTLE_MATERIAL ItemGameCategory3 = "party-battle-material"
	ItemGameCategory3_RAID_MATERIAL ItemGameCategory3 = "raid-material"
	ItemGameCategory3_WEAPON_SEED_MATERIAL ItemGameCategory3 = "weapon-seed-material"
	ItemGameCategory3_ACCESSORY_MATERIAL ItemGameCategory3 = "accessory-material"
	ItemGameCategory3_SYNTHETIC_MATERIAL ItemGameCategory3 = "synthetic-material"
	ItemGameCategory3_WEAPON_EXP ItemGameCategory3 = "weapon-exp"
	ItemGameCategory3_ACCESSORY_EXP ItemGameCategory3 = "accessory-exp"
	ItemGameCategory3_WEAPON_MAKER ItemGameCategory3 = "weapon-maker"
	ItemGameCategory3_TALIS_MAKER ItemGameCategory3 = "talis-maker"
	ItemGameCategory3_EQUIP_GEM_MAKER ItemGameCategory3 = "equip-gem-maker"
	ItemGameCategory3_ACCESSORY_MAKER ItemGameCategory3 = "accessory-maker"
	ItemGameCategory3_MEDICINE_MAKER ItemGameCategory3 = "medicine-maker"
	ItemGameCategory3_FOOD_MAKER ItemGameCategory3 = "food-maker"
	ItemGameCategory3_COMMON_MAKER ItemGameCategory3 = "common-maker"
	ItemGameCategory3_HYPERMOVE_MATERIAL ItemGameCategory3 = "hypermove-material"
	ItemGameCategory3_PRODUCTION_MATERIAL ItemGameCategory3 = "production-material"
	ItemGameCategory3_CLOTH ItemGameCategory3 = "cloth"
	ItemGameCategory3_DRESS_DESIGN ItemGameCategory3 = "dress-design"
	ItemGameCategory3_COLOR_MATERIAL ItemGameCategory3 = "color-material"
	ItemGameCategory3_PATTERN ItemGameCategory3 = "pattern"
	ItemGameCategory3_SPECIAL_MATERIAL ItemGameCategory3 = "special-material"
	ItemGameCategory3_NORMAL_MATERIAL ItemGameCategory3 = "normal-material"
	ItemGameCategory3_WEAPON_COIN ItemGameCategory3 = "weapon-coin"
	ItemGameCategory3_TOKEN ItemGameCategory3 = "token"
	ItemGameCategory3_NARYU_COIN ItemGameCategory3 = "naryu-coin"
	ItemGameCategory3_PVP_COIN ItemGameCategory3 = "pvp-coin"
	ItemGameCategory3_RVR_COIN ItemGameCategory3 = "rvr-coin"
	ItemGameCategory3_FESTIVAL_COIN ItemGameCategory3 = "festival-coin"
	ItemGameCategory3_HERO_COIN ItemGameCategory3 = "hero-coin"
	ItemGameCategory3_SPIRIT_COIN ItemGameCategory3 = "spirit-coin"
	ItemGameCategory3_NORMAL_COIN ItemGameCategory3 = "normal-coin"
	ItemGameCategory3_SKILL_DEED ItemGameCategory3 = "skill-deed"
	ItemGameCategory3_SKILL_TAKE_DEED ItemGameCategory3 = "skill-take-deed"
	ItemGameCategory3_TICKET ItemGameCategory3 = "ticket"
	ItemGameCategory3_RESET_DEED ItemGameCategory3 = "reset-deed"
	ItemGameCategory3_EXTEND_DEED ItemGameCategory3 = "extend-deed"
	ItemGameCategory3_EXCHANGE_DEED ItemGameCategory3 = "exchange-deed"
	ItemGameCategory3_SWITCH_DEED ItemGameCategory3 = "switch-deed"
	ItemGameCategory3_NORMAL_DEED ItemGameCategory3 = "normal-deed"
	ItemGameCategory3_GUILD_DEED ItemGameCategory3 = "guild-deed"
	ItemGameCategory3_QUEST_START ItemGameCategory3 = "quest-start"
	ItemGameCategory3_QUEST_VIRTUAL ItemGameCategory3 = "quest-virtual"
	ItemGameCategory3_CHACK_ITEM ItemGameCategory3 = "chack-item"
	ItemGameCategory3_SUNDRY_ITEM ItemGameCategory3 = "sundry-item"
	ItemGameCategory3_NORMAL_WEAPON_BOX ItemGameCategory3 = "normal-weapon-box"
	ItemGameCategory3_SHAPE_WEAPON_BOX ItemGameCategory3 = "shape-weapon-box"
	ItemGameCategory3_NORMAL_ACCESSORY_BOX ItemGameCategory3 = "normal-accessory-box"
	ItemGameCategory3_NORMAL_DRESS_BOX ItemGameCategory3 = "normal-dress-box"
	ItemGameCategory3_NORMAL_EQUIP_GEM_BOX ItemGameCategory3 = "normal-equip-gem-box"
	ItemGameCategory3_NORMAL_WEAPON_GEM_BOX ItemGameCategory3 = "normal-weapon-gem-box"
	ItemGameCategory3_NORMAL_MATERIAL_BOX ItemGameCategory3 = "normal-material-box"
	ItemGameCategory3_NORMAL_BOOTY_BOX ItemGameCategory3 = "normal-booty-box"
	ItemGameCategory3_NORMAL_ETC_BOX ItemGameCategory3 = "normal-etc-box"
	ItemGameCategory3_BADGE_1_PREMIUM ItemGameCategory3 = "badge-1-premium"
	ItemGameCategory3_BADGE_2_PREMIUM ItemGameCategory3 = "badge-2-premium"
	ItemGameCategory3_BADGE_3_PREMIUM ItemGameCategory3 = "badge-3-premium"
	ItemGameCategory3_BADGE_1_NORMAL ItemGameCategory3 = "badge-1-normal"
	ItemGameCategory3_BADGE_2_NORMAL ItemGameCategory3 = "badge-2-normal"
	ItemGameCategory3_BADGE_3_NORMAL ItemGameCategory3 = "badge-3-normal"
	ItemGameCategory3_BADGE_APPEARANCE ItemGameCategory3 = "badge-appearance"
	ItemGameCategory3_FUSION_MATERIAL ItemGameCategory3 = "fusion-material"
	ItemGameCategory3_CARD ItemGameCategory3 = "card"
	ItemGameCategory3_AQUAMARINE_AMBER ItemGameCategory3 = "aquamarine-amber"
	ItemGameCategory3_RELIC_1 ItemGameCategory3 = "relic-1"
	ItemGameCategory3_STAR_STONE ItemGameCategory3 = "star-stone"
	ItemGameCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT ItemGameCategory3 = "skill-train-by-item-extract"
)

func (t *ItemGameCategory3) UnmarshalText(text []byte) error {
	*t = ItemGameCategory3(string(text))
	return nil
}


// ItemMarketCategory1 枚举类型定义
type ItemMarketCategory1 string

const (
	ItemMarketCategory1_NONE ItemMarketCategory1 = "none"
	ItemMarketCategory1_EQUIP ItemMarketCategory1 = "equip"
	ItemMarketCategory1_ENCHANT ItemMarketCategory1 = "enchant"
	ItemMarketCategory1_CONSUMABLE ItemMarketCategory1 = "consumable"
	ItemMarketCategory1_PRODUCTION ItemMarketCategory1 = "production"
	ItemMarketCategory1_EXCHANGE ItemMarketCategory1 = "exchange"
	ItemMarketCategory1_BOX ItemMarketCategory1 = "box"
)

func (t *ItemMarketCategory1) UnmarshalText(text []byte) error {
	*t = ItemMarketCategory1(string(text))
	return nil
}


// ItemMarketCategory2 枚举类型定义
type ItemMarketCategory2 string

const (
	ItemMarketCategory2_NONE ItemMarketCategory2 = "none"
	ItemMarketCategory2_WEAPON ItemMarketCategory2 = "weapon"
	ItemMarketCategory2_EQUIP_GEM ItemMarketCategory2 = "equip-gem"
	ItemMarketCategory2_ACCESSORY ItemMarketCategory2 = "accessory"
	ItemMarketCategory2_DRESS ItemMarketCategory2 = "dress"
	ItemMarketCategory2_WEAPON_GEM ItemMarketCategory2 = "weapon-gem"
	ItemMarketCategory2_MEDICINE ItemMarketCategory2 = "medicine"
	ItemMarketCategory2_FOOD ItemMarketCategory2 = "food"
	ItemMarketCategory2_BUILD_UP_STONE ItemMarketCategory2 = "build-up-stone"
	ItemMarketCategory2_TALISMAN ItemMarketCategory2 = "talisman"
	ItemMarketCategory2_TOOL ItemMarketCategory2 = "tool"
	ItemMarketCategory2_EQUIP_MATERIAL ItemMarketCategory2 = "equip-material"
	ItemMarketCategory2_UNION_MATERIAL ItemMarketCategory2 = "union-material"
	ItemMarketCategory2_DRESS_MATERIAL ItemMarketCategory2 = "dress-material"
	ItemMarketCategory2_ETC_MATERIAL ItemMarketCategory2 = "etc-material"
	ItemMarketCategory2_COIN ItemMarketCategory2 = "coin"
	ItemMarketCategory2_DEED ItemMarketCategory2 = "deed"
	ItemMarketCategory2_QUEST ItemMarketCategory2 = "quest"
	ItemMarketCategory2_ETC_CHANGE ItemMarketCategory2 = "etc-change"
	ItemMarketCategory2_ETC_BOX ItemMarketCategory2 = "etc-box"
	ItemMarketCategory2_BADGE ItemMarketCategory2 = "badge"
	ItemMarketCategory2_RELIC ItemMarketCategory2 = "relic"
	ItemMarketCategory2_SKILL_TRAIN_BY_ITEM_EXTRACT ItemMarketCategory2 = "skill-train-by-item-extract"
	ItemMarketCategory2_GOLD ItemMarketCategory2 = "gold"
	ItemMarketCategory2_SPIRIT ItemMarketCategory2 = "spirit"
)

func (t *ItemMarketCategory2) UnmarshalText(text []byte) error {
	*t = ItemMarketCategory2(string(text))
	return nil
}


// ItemMarketCategory3 枚举类型定义
type ItemMarketCategory3 string

const (
	ItemMarketCategory3_NONE ItemMarketCategory3 = "none"
	ItemMarketCategory3_SWORD ItemMarketCategory3 = "sword"
	ItemMarketCategory3_GAUNTLET ItemMarketCategory3 = "gauntlet"
	ItemMarketCategory3_AXE ItemMarketCategory3 = "axe"
	ItemMarketCategory3_STAFF ItemMarketCategory3 = "staff"
	ItemMarketCategory3_AURA_BANGLE ItemMarketCategory3 = "aura-bangle"
	ItemMarketCategory3_DAGGER ItemMarketCategory3 = "dagger"
	ItemMarketCategory3_GAM1 ItemMarketCategory3 = "gam1"
	ItemMarketCategory3_GAN2 ItemMarketCategory3 = "gan2"
	ItemMarketCategory3_JIN3 ItemMarketCategory3 = "jin3"
	ItemMarketCategory3_SON4 ItemMarketCategory3 = "son4"
	ItemMarketCategory3_RI5 ItemMarketCategory3 = "ri5"
	ItemMarketCategory3_GON6 ItemMarketCategory3 = "gon6"
	ItemMarketCategory3_TAE7 ItemMarketCategory3 = "tae7"
	ItemMarketCategory3_GEON8 ItemMarketCategory3 = "geon8"
	ItemMarketCategory3_GREAT_SWORD ItemMarketCategory3 = "great-sword"
	ItemMarketCategory3_RING ItemMarketCategory3 = "ring"
	ItemMarketCategory3_EARRING ItemMarketCategory3 = "earring"
	ItemMarketCategory3_NECKLACE ItemMarketCategory3 = "necklace"
	ItemMarketCategory3_COSTUME ItemMarketCategory3 = "costume"
	ItemMarketCategory3_HEAD_ATTACH ItemMarketCategory3 = "head-attach"
	ItemMarketCategory3_FACE_ATTACH ItemMarketCategory3 = "face-attach"
	ItemMarketCategory3_COSTUME_ATTACH ItemMarketCategory3 = "costume-attach"
	ItemMarketCategory3_SUMMONED_PET_COSTUME ItemMarketCategory3 = "summoned-pet-costume"
	ItemMarketCategory3_SUMMONED_PET_HAT ItemMarketCategory3 = "summoned-pet-hat"
	ItemMarketCategory3_SUMMONED_PET_ATTACH ItemMarketCategory3 = "summoned-pet-attach"
	ItemMarketCategory3_RUBY ItemMarketCategory3 = "ruby"
	ItemMarketCategory3_TOPAZ ItemMarketCategory3 = "topaz"
	ItemMarketCategory3_SAPPHIRE ItemMarketCategory3 = "sapphire"
	ItemMarketCategory3_JADE ItemMarketCategory3 = "jade"
	ItemMarketCategory3_AMETHYST ItemMarketCategory3 = "amethyst"
	ItemMarketCategory3_EMERALD ItemMarketCategory3 = "emerald"
	ItemMarketCategory3_DIAMOND ItemMarketCategory3 = "diamond"
	ItemMarketCategory3_REGENERATE_POTION ItemMarketCategory3 = "regenerate-potion"
	ItemMarketCategory3_HEAL_POTION ItemMarketCategory3 = "heal-potion"
	ItemMarketCategory3_SECRET_POTION ItemMarketCategory3 = "secret-potion"
	ItemMarketCategory3_DETOX_POTION ItemMarketCategory3 = "detox-potion"
	ItemMarketCategory3_LYN_SWORD ItemMarketCategory3 = "lyn-sword"
	ItemMarketCategory3_WARLOCK_DAGGER ItemMarketCategory3 = "warlock-dagger"
	ItemMarketCategory3_SOUL_FIGHTER_GAUNTLET ItemMarketCategory3 = "soul-fighter-gauntlet"
	ItemMarketCategory3_GUN ItemMarketCategory3 = "gun"
	ItemMarketCategory3_COOK ItemMarketCategory3 = "cook"
	ItemMarketCategory3_ALCOHOL ItemMarketCategory3 = "alcohol"
	ItemMarketCategory3_NORMAL_REPAIR_TOOL ItemMarketCategory3 = "normal-repair-tool"
	ItemMarketCategory3_URGENCY_REPAIR_TOOL ItemMarketCategory3 = "urgency-repair-tool"
	ItemMarketCategory3_UNSEAL_TALISMAN ItemMarketCategory3 = "unseal-talisman"
	ItemMarketCategory3_REVIVE_TALISMAN ItemMarketCategory3 = "revive-talisman"
	ItemMarketCategory3_ESCAPE_TALISMAN ItemMarketCategory3 = "escape-talisman"
	ItemMarketCategory3_FEED_GEM ItemMarketCategory3 = "feed-gem"
	ItemMarketCategory3_WEAPON_GEM_ETC ItemMarketCategory3 = "weapon-gem-etc"
	ItemMarketCategory3_LONG_BOW ItemMarketCategory3 = "long-bow"
	ItemMarketCategory3_MAGIC_POTION ItemMarketCategory3 = "magic-potion"
	ItemMarketCategory3_KEY ItemMarketCategory3 = "key"
	ItemMarketCategory3_HWAN_DAN ItemMarketCategory3 = "hwan-dan"
	ItemMarketCategory3_EXP_COOK ItemMarketCategory3 = "exp-cook"
	ItemMarketCategory3_WEAPON_GEM_MAKE ItemMarketCategory3 = "weapon-gem-make"
	ItemMarketCategory3_FESTIVAL_TOOL ItemMarketCategory3 = "festival-tool"
	ItemMarketCategory3_SUNDRY_ITEM ItemMarketCategory3 = "sundry-item"
	ItemMarketCategory3_RESET_TALISMAN ItemMarketCategory3 = "reset-talisman"
	ItemMarketCategory3_PARTY_REVIVE_TALISMAN ItemMarketCategory3 = "party-revive-talisman"
	ItemMarketCategory3_WEAPON_MAKER ItemMarketCategory3 = "weapon-maker"
	ItemMarketCategory3_TALIS_MAKER ItemMarketCategory3 = "talis-maker"
	ItemMarketCategory3_EQUIP_GEM_MAKER ItemMarketCategory3 = "equip-gem-maker"
	ItemMarketCategory3_ACCESSORY_MAKER ItemMarketCategory3 = "accessory-maker"
	ItemMarketCategory3_MEDICINE_MAKER ItemMarketCategory3 = "medicine-maker"
	ItemMarketCategory3_FOOD_MAKER ItemMarketCategory3 = "food-maker"
	ItemMarketCategory3_GROWTH_TALISMAN ItemMarketCategory3 = "growth-talisman"
	ItemMarketCategory3_BUILD_UP_TALISMAN ItemMarketCategory3 = "build-up-talisman"
	ItemMarketCategory3_VALUABLES ItemMarketCategory3 = "valuables"
	ItemMarketCategory3_WEALTH ItemMarketCategory3 = "wealth"
	ItemMarketCategory3_GROWTH_MATERIAL ItemMarketCategory3 = "growth-material"
	ItemMarketCategory3_HOLY_MATERIAL ItemMarketCategory3 = "holy-material"
	ItemMarketCategory3_COMMON_MAKER ItemMarketCategory3 = "common-maker"
	ItemMarketCategory3_SPECIAL_MATERIAL ItemMarketCategory3 = "special-material"
	ItemMarketCategory3_HYPERMOVE_MATERIAL ItemMarketCategory3 = "hypermove-material"
	ItemMarketCategory3_NORMAL_MATERIAL ItemMarketCategory3 = "normal-material"
	ItemMarketCategory3_PRODUCTION_MATERIAL ItemMarketCategory3 = "production-material"
	ItemMarketCategory3_CLOTH ItemMarketCategory3 = "cloth"
	ItemMarketCategory3_OBSIDIAN ItemMarketCategory3 = "obsidian"
	ItemMarketCategory3_AMBER ItemMarketCategory3 = "amber"
	ItemMarketCategory3_GARNET ItemMarketCategory3 = "garnet"
	ItemMarketCategory3_AQUAMARINE ItemMarketCategory3 = "aquamarine"
	ItemMarketCategory3_BELT ItemMarketCategory3 = "belt"
	ItemMarketCategory3_BRACELET ItemMarketCategory3 = "bracelet"
	ItemMarketCategory3_SEAL_TALISMAN ItemMarketCategory3 = "seal-talisman"
	ItemMarketCategory3_DRESS_DESIGN ItemMarketCategory3 = "dress-design"
	ItemMarketCategory3_FISHING_GOODS ItemMarketCategory3 = "fishing-goods"
	ItemMarketCategory3_BADGE_1 ItemMarketCategory3 = "badge-1"
	ItemMarketCategory3_WEAPON_GEM_GUARDIAN ItemMarketCategory3 = "weapon-gem-guardian"
	ItemMarketCategory3_SPEAR ItemMarketCategory3 = "spear"
	ItemMarketCategory3_ORB ItemMarketCategory3 = "orb"
	ItemMarketCategory3_RUBY_DIAMOND ItemMarketCategory3 = "ruby-diamond"
	ItemMarketCategory3_VEHICLE ItemMarketCategory3 = "vehicle"
	ItemMarketCategory3_CARD ItemMarketCategory3 = "card"
	ItemMarketCategory3_DUAL_BLADE ItemMarketCategory3 = "dual-blade"
	ItemMarketCategory3_GLYPH ItemMarketCategory3 = "glyph"
	ItemMarketCategory3_TOPAZ_DIAMOND ItemMarketCategory3 = "topaz-diamond"
	ItemMarketCategory3_NORMAL_STATE_APPEARANCE ItemMarketCategory3 = "normal-state-appearance"
	ItemMarketCategory3_IDLE_STATE_APPEARANCE ItemMarketCategory3 = "idle-state-appearance"
	ItemMarketCategory3_CHATTING_SYMBOL ItemMarketCategory3 = "chatting-symbol"
	ItemMarketCategory3_SAPPHIRE_DIAMOND ItemMarketCategory3 = "sapphire-diamond"
	ItemMarketCategory3_PORTRAIT_APPEARANCE ItemMarketCategory3 = "portrait-appearance"
	ItemMarketCategory3_HYPERMOVE_APPEARANCE ItemMarketCategory3 = "hypermove-appearance"
	ItemMarketCategory3_JADE_DIAMOND ItemMarketCategory3 = "jade-diamond"
	ItemMarketCategory3_ACCESSORY_STONE ItemMarketCategory3 = "accessory-stone"
	ItemMarketCategory3_AMETHYST_DIAMOND ItemMarketCategory3 = "amethyst-diamond"
	ItemMarketCategory3_EMERALD_DIAMOND ItemMarketCategory3 = "emerald-diamond"
	ItemMarketCategory3_SOUL ItemMarketCategory3 = "soul"
	ItemMarketCategory3_SOUL_2 ItemMarketCategory3 = "soul-2"
	ItemMarketCategory3_GLOVES ItemMarketCategory3 = "gloves"
	ItemMarketCategory3_PET_1 ItemMarketCategory3 = "pet-1"
	ItemMarketCategory3_NOVA ItemMarketCategory3 = "nova"
	ItemMarketCategory3_COLOR_MATERIAL ItemMarketCategory3 = "color-material"
	ItemMarketCategory3_RUNE_1 ItemMarketCategory3 = "rune-1"
	ItemMarketCategory3_RUNE_2 ItemMarketCategory3 = "rune-2"
	ItemMarketCategory3_AQUAMARINE_DIAMOND ItemMarketCategory3 = "aquamarine-diamond"
	ItemMarketCategory3_PATTERN ItemMarketCategory3 = "pattern"
	ItemMarketCategory3_NORMAL_COIN ItemMarketCategory3 = "normal-coin"
	ItemMarketCategory3_SKILL_TAKE_DEED ItemMarketCategory3 = "skill-take-deed"
	ItemMarketCategory3_NORMAL_DEED ItemMarketCategory3 = "normal-deed"
	ItemMarketCategory3_QUEST_START ItemMarketCategory3 = "quest-start"
	ItemMarketCategory3_CHACK_ITEM ItemMarketCategory3 = "chack-item"
	ItemMarketCategory3_NORMAL_ETC_BOX ItemMarketCategory3 = "normal-etc-box"
	ItemMarketCategory3_SKILL_STONE_1 ItemMarketCategory3 = "skill-stone-1"
	ItemMarketCategory3_SKILL_STONE_2 ItemMarketCategory3 = "skill-stone-2"
	ItemMarketCategory3_AMBER_DIAMOND ItemMarketCategory3 = "amber-diamond"
	ItemMarketCategory3_OBSIDIAN_GARNET ItemMarketCategory3 = "obsidian-garnet"
	ItemMarketCategory3_NAME_PLATE_APPEARANCE ItemMarketCategory3 = "name-plate-appearance"
	ItemMarketCategory3_SPEECH_BUBBLE_APPEARANCE ItemMarketCategory3 = "speech-bubble-appearance"
	ItemMarketCategory3_INSTRUMENT ItemMarketCategory3 = "instrument"
	ItemMarketCategory3_AQUAMARINE_AMBER ItemMarketCategory3 = "aquamarine-amber"
	ItemMarketCategory3_TALK_SOCIAL ItemMarketCategory3 = "talk-social"
	ItemMarketCategory3_RELIC_1 ItemMarketCategory3 = "relic-1"
	ItemMarketCategory3_STAR_STONE ItemMarketCategory3 = "star-stone"
	ItemMarketCategory3_WEAPON_SOUL_GEM ItemMarketCategory3 = "weapon-soul-gem"
	ItemMarketCategory3_VOUCHER ItemMarketCategory3 = "voucher"
	ItemMarketCategory3_ARMLET_1 ItemMarketCategory3 = "armlet-1"
	ItemMarketCategory3_ARMLET_2 ItemMarketCategory3 = "armlet-2"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT ItemMarketCategory3 = "skill-train-by-item-extract"
	ItemMarketCategory3_GOLD ItemMarketCategory3 = "gold"
	ItemMarketCategory3_SPIRIT ItemMarketCategory3 = "spirit"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_NECK ItemMarketCategory3 = "skill-train-by-item-extract-neck"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_FINGER ItemMarketCategory3 = "skill-train-by-item-extract-finger"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_EAR ItemMarketCategory3 = "skill-train-by-item-extract-ear"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_WRIST ItemMarketCategory3 = "skill-train-by-item-extract-wrist"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_WAIST ItemMarketCategory3 = "skill-train-by-item-extract-waist"
	ItemMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_GLOVES ItemMarketCategory3 = "skill-train-by-item-extract-gloves"
)

func (t *ItemMarketCategory3) UnmarshalText(text []byte) error {
	*t = ItemMarketCategory3(string(text))
	return nil
}


// ItemEquipSex 枚举类型定义
type ItemEquipSex string

const (
	ItemEquipSex_NONE ItemEquipSex = "none"
	ItemEquipSex_ALL ItemEquipSex = "all"
	ItemEquipSex_MALE ItemEquipSex = "male"
	ItemEquipSex_FEMALE ItemEquipSex = "female"
)

func (t *ItemEquipSex) UnmarshalText(text []byte) error {
	*t = ItemEquipSex(string(text))
	return nil
}


// ItemEquipRace 枚举类型定义
type ItemEquipRace string

const (
	ItemEquipRace_NONE ItemEquipRace = "none"
	ItemEquipRace_ALL ItemEquipRace = "all"
	ItemEquipRace_JIN ItemEquipRace = "jin"
	ItemEquipRace_GON ItemEquipRace = "gon"
	ItemEquipRace_LYN ItemEquipRace = "lyn"
	ItemEquipRace_KUN ItemEquipRace = "kun"
	ItemEquipRace_SUMMONED_ALL ItemEquipRace = "summoned-all"
	ItemEquipRace_SUMMONED_CAT ItemEquipRace = "summoned-cat"
)

func (t *ItemEquipRace) UnmarshalText(text []byte) error {
	*t = ItemEquipRace(string(text))
	return nil
}


// ItemEquipType 枚举类型定义
type ItemEquipType string

const (
	ItemEquipType_NONE ItemEquipType = "none"
	ItemEquipType_WEAPON ItemEquipType = "weapon"
	ItemEquipType_COSTUME ItemEquipType = "costume"
	ItemEquipType_EARRING ItemEquipType = "earring"
	ItemEquipType_EYEGLASS ItemEquipType = "eyeglass"
	ItemEquipType_HAT ItemEquipType = "hat"
	ItemEquipType_RING ItemEquipType = "ring"
	ItemEquipType_NECKLACE ItemEquipType = "necklace"
	ItemEquipType_GEM_1 ItemEquipType = "gem-1"
	ItemEquipType_GEM_2 ItemEquipType = "gem-2"
	ItemEquipType_GEM_3 ItemEquipType = "gem-3"
	ItemEquipType_GEM_4 ItemEquipType = "gem-4"
	ItemEquipType_GEM_5 ItemEquipType = "gem-5"
	ItemEquipType_GEM_6 ItemEquipType = "gem-6"
	ItemEquipType_GEM_7 ItemEquipType = "gem-7"
	ItemEquipType_GEM_8 ItemEquipType = "gem-8"
	ItemEquipType_ATTACH ItemEquipType = "attach"
	ItemEquipType_BELT ItemEquipType = "belt"
	ItemEquipType_BRACELET ItemEquipType = "bracelet"
	ItemEquipType_SOUL ItemEquipType = "soul"
	ItemEquipType_SOUL_2 ItemEquipType = "soul-2"
	ItemEquipType_GLOVES ItemEquipType = "gloves"
	ItemEquipType_PET_1 ItemEquipType = "pet-1"
	ItemEquipType_PET_2 ItemEquipType = "pet-2"
	ItemEquipType_RUNE_1 ItemEquipType = "rune-1"
	ItemEquipType_RUNE_2 ItemEquipType = "rune-2"
	ItemEquipType_NOVA ItemEquipType = "nova"
	ItemEquipType_BADGE_1_PREMIUM ItemEquipType = "badge-1-premium"
	ItemEquipType_BADGE_2_PREMIUM ItemEquipType = "badge-2-premium"
	ItemEquipType_BADGE_3_PREMIUM ItemEquipType = "badge-3-premium"
	ItemEquipType_BADGE_1_NORMAL ItemEquipType = "badge-1-normal"
	ItemEquipType_BADGE_2_NORMAL ItemEquipType = "badge-2-normal"
	ItemEquipType_BADGE_3_NORMAL ItemEquipType = "badge-3-normal"
	ItemEquipType_BADGE_APPEARANCE ItemEquipType = "badge-appearance"
	ItemEquipType_VEHICLE ItemEquipType = "vehicle"
	ItemEquipType_NORMAL_STATE_APPEARANCE ItemEquipType = "normal-state-appearance"
	ItemEquipType_IDLE_STATE_APPEARANCE ItemEquipType = "idle-state-appearance"
	ItemEquipType_CHATTING_SYMBOL ItemEquipType = "chatting-symbol"
	ItemEquipType_PORTRAIT_APPEARANCE ItemEquipType = "portrait-appearance"
	ItemEquipType_HYPERMOVE_APPEARANCE ItemEquipType = "hypermove-appearance"
	ItemEquipType_NAME_PLATE_APPEARANCE ItemEquipType = "name-plate-appearance"
	ItemEquipType_SPEECH_BUBBLE_APPEARANCE ItemEquipType = "speech-bubble-appearance"
	ItemEquipType_TALK_SOCIAL ItemEquipType = "talk-social"
	ItemEquipType_ARMLET_1 ItemEquipType = "armlet-1"
	ItemEquipType_ARMLET_2 ItemEquipType = "armlet-2"
)

func (t *ItemEquipType) UnmarshalText(text []byte) error {
	*t = ItemEquipType(string(text))
	return nil
}


// ItemLegendGradeBackgroundParticleType 枚举类型定义
type ItemLegendGradeBackgroundParticleType string

const (
	ItemLegendGradeBackgroundParticleType_NONE ItemLegendGradeBackgroundParticleType = "none"
	ItemLegendGradeBackgroundParticleType_TYPE_GOLD ItemLegendGradeBackgroundParticleType = "type-gold"
	ItemLegendGradeBackgroundParticleType_TYPE_REDUP ItemLegendGradeBackgroundParticleType = "type-redup"
	ItemLegendGradeBackgroundParticleType_TYPE_GOLDUP ItemLegendGradeBackgroundParticleType = "type-goldup"
	ItemLegendGradeBackgroundParticleType_TYPE_REDUPPER ItemLegendGradeBackgroundParticleType = "type-redupper"
)

func (t *ItemLegendGradeBackgroundParticleType) UnmarshalText(text []byte) error {
	*t = ItemLegendGradeBackgroundParticleType(string(text))
	return nil
}


// ItemUseRecycleGroup 枚举类型定义
type ItemUseRecycleGroup string

const (
	ItemUseRecycleGroup_NONE ItemUseRecycleGroup = "none"
	ItemUseRecycleGroup_CLASS ItemUseRecycleGroup = "class"
	ItemUseRecycleGroup_ITEM_1 ItemUseRecycleGroup = "item-1"
	ItemUseRecycleGroup_ITEM_2 ItemUseRecycleGroup = "item-2"
	ItemUseRecycleGroup_CLASS_2 ItemUseRecycleGroup = "class-2"
	ItemUseRecycleGroup_DB ItemUseRecycleGroup = "db"
	ItemUseRecycleGroup_GADGET ItemUseRecycleGroup = "gadget"
)

func (t *ItemUseRecycleGroup) UnmarshalText(text []byte) error {
	*t = ItemUseRecycleGroup(string(text))
	return nil
}


// ItemPouchAppearance 枚举类型定义
type ItemPouchAppearance string

const (
	ItemPouchAppearance_NONE ItemPouchAppearance = "none"
	ItemPouchAppearance_MONEY ItemPouchAppearance = "money"
	ItemPouchAppearance_EFFECT ItemPouchAppearance = "effect"
	ItemPouchAppearance_DISTRIBUTION_POUCH ItemPouchAppearance = "distribution-pouch"
	ItemPouchAppearance_NORMAL_POUCH_GRADE1 ItemPouchAppearance = "normal-pouch-grade1"
	ItemPouchAppearance_NORMAL_POUCH_GRADE2 ItemPouchAppearance = "normal-pouch-grade2"
	ItemPouchAppearance_NORMAL_POUCH_GRADE3 ItemPouchAppearance = "normal-pouch-grade3"
	ItemPouchAppearance_NORMAL_POUCH_GRADE4 ItemPouchAppearance = "normal-pouch-grade4"
	ItemPouchAppearance_NORMAL_POUCH_GRADE5 ItemPouchAppearance = "normal-pouch-grade5"
	ItemPouchAppearance_NORMAL_POUCH_GRADE6 ItemPouchAppearance = "normal-pouch-grade6"
	ItemPouchAppearance_NORMAL_POUCH_GRADE7 ItemPouchAppearance = "normal-pouch-grade7"
	ItemPouchAppearance_QUALITY_POUCH_GRADE1 ItemPouchAppearance = "quality-pouch-grade1"
	ItemPouchAppearance_QUALITY_POUCH_GRADE2 ItemPouchAppearance = "quality-pouch-grade2"
	ItemPouchAppearance_QUALITY_POUCH_GRADE3 ItemPouchAppearance = "quality-pouch-grade3"
	ItemPouchAppearance_QUALITY_POUCH_GRADE4 ItemPouchAppearance = "quality-pouch-grade4"
	ItemPouchAppearance_QUALITY_POUCH_GRADE5 ItemPouchAppearance = "quality-pouch-grade5"
	ItemPouchAppearance_QUALITY_POUCH_GRADE6 ItemPouchAppearance = "quality-pouch-grade6"
	ItemPouchAppearance_QUALITY_POUCH_GRADE7 ItemPouchAppearance = "quality-pouch-grade7"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE1 ItemPouchAppearance = "high-quality-pouch-grade1"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE2 ItemPouchAppearance = "high-quality-pouch-grade2"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE3 ItemPouchAppearance = "high-quality-pouch-grade3"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE4 ItemPouchAppearance = "high-quality-pouch-grade4"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE5 ItemPouchAppearance = "high-quality-pouch-grade5"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE6 ItemPouchAppearance = "high-quality-pouch-grade6"
	ItemPouchAppearance_HIGH_QUALITY_POUCH_GRADE7 ItemPouchAppearance = "high-quality-pouch-grade7"
	ItemPouchAppearance_NORMAL_BOX_GRADE1 ItemPouchAppearance = "normal-box-grade1"
	ItemPouchAppearance_NORMAL_BOX_GRADE2 ItemPouchAppearance = "normal-box-grade2"
	ItemPouchAppearance_NORMAL_BOX_GRADE3 ItemPouchAppearance = "normal-box-grade3"
	ItemPouchAppearance_NORMAL_BOX_GRADE4 ItemPouchAppearance = "normal-box-grade4"
	ItemPouchAppearance_NORMAL_BOX_GRADE5 ItemPouchAppearance = "normal-box-grade5"
	ItemPouchAppearance_NORMAL_BOX_GRADE6 ItemPouchAppearance = "normal-box-grade6"
	ItemPouchAppearance_NORMAL_BOX_GRADE7 ItemPouchAppearance = "normal-box-grade7"
	ItemPouchAppearance_QUALITY_BOX_GRADE1 ItemPouchAppearance = "quality-box-grade1"
	ItemPouchAppearance_QUALITY_BOX_GRADE2 ItemPouchAppearance = "quality-box-grade2"
	ItemPouchAppearance_QUALITY_BOX_GRADE3 ItemPouchAppearance = "quality-box-grade3"
	ItemPouchAppearance_QUALITY_BOX_GRADE4 ItemPouchAppearance = "quality-box-grade4"
	ItemPouchAppearance_QUALITY_BOX_GRADE5 ItemPouchAppearance = "quality-box-grade5"
	ItemPouchAppearance_QUALITY_BOX_GRADE6 ItemPouchAppearance = "quality-box-grade6"
	ItemPouchAppearance_QUALITY_BOX_GRADE7 ItemPouchAppearance = "quality-box-grade7"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE1 ItemPouchAppearance = "high-quality-box-grade1"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE2 ItemPouchAppearance = "high-quality-box-grade2"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE3 ItemPouchAppearance = "high-quality-box-grade3"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE4 ItemPouchAppearance = "high-quality-box-grade4"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE5 ItemPouchAppearance = "high-quality-box-grade5"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE6 ItemPouchAppearance = "high-quality-box-grade6"
	ItemPouchAppearance_HIGH_QUALITY_BOX_GRADE7 ItemPouchAppearance = "high-quality-box-grade7"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE1 ItemPouchAppearance = "normal-gembox-grade1"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE2 ItemPouchAppearance = "normal-gembox-grade2"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE3 ItemPouchAppearance = "normal-gembox-grade3"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE4 ItemPouchAppearance = "normal-gembox-grade4"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE5 ItemPouchAppearance = "normal-gembox-grade5"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE6 ItemPouchAppearance = "normal-gembox-grade6"
	ItemPouchAppearance_NORMAL_GEMBOX_GRADE7 ItemPouchAppearance = "normal-gembox-grade7"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE1 ItemPouchAppearance = "quality-gembox-grade1"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE2 ItemPouchAppearance = "quality-gembox-grade2"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE3 ItemPouchAppearance = "quality-gembox-grade3"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE4 ItemPouchAppearance = "quality-gembox-grade4"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE5 ItemPouchAppearance = "quality-gembox-grade5"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE6 ItemPouchAppearance = "quality-gembox-grade6"
	ItemPouchAppearance_QUALITY_GEMBOX_GRADE7 ItemPouchAppearance = "quality-gembox-grade7"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE1 ItemPouchAppearance = "high-quality-gembox-grade1"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE2 ItemPouchAppearance = "high-quality-gembox-grade2"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE3 ItemPouchAppearance = "high-quality-gembox-grade3"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE4 ItemPouchAppearance = "high-quality-gembox-grade4"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE5 ItemPouchAppearance = "high-quality-gembox-grade5"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE6 ItemPouchAppearance = "high-quality-gembox-grade6"
	ItemPouchAppearance_HIGH_QUALITY_GEMBOX_GRADE7 ItemPouchAppearance = "high-quality-gembox-grade7"
)

func (t *ItemPouchAppearance) UnmarshalText(text []byte) error {
	*t = ItemPouchAppearance(string(text))
	return nil
}


// ItemForwardingTypes 枚举类型定义
type ItemForwardingTypes string

const (
	ItemForwardingTypes_PROGRESS_MISSION ItemForwardingTypes = "progress-mission"
	ItemForwardingTypes_ACQUIRE_QUEST ItemForwardingTypes = "acquire-quest"
	ItemForwardingTypes_SKILL_TARGET ItemForwardingTypes = "skill-target"
	ItemForwardingTypes_MISSION_STEP_ROLLBACK ItemForwardingTypes = "mission-step-rollback"
)

func (t *ItemForwardingTypes) UnmarshalText(text []byte) error {
	*t = ItemForwardingTypes(string(text))
	return nil
}


// ItemMainAbility 枚举类型定义
type ItemMainAbility string

const (
	ItemMainAbility_NONE ItemMainAbility = "none"
	ItemMainAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemMainAbility = "attack-power-equip-min-and-max"
	ItemMainAbility_DEFEND_POWER_EQUIP_VALUE ItemMainAbility = "defend-power-equip-value"
	ItemMainAbility_DEFEND_RESIST_POWER_EQUIP_VALUE ItemMainAbility = "defend-resist-power-equip-value"
	ItemMainAbility_DEFEND_CRITICAL_BASE_PERCENT ItemMainAbility = "defend-critical-base-percent"
	ItemMainAbility_DEFEND_CRITICAL_VALUE ItemMainAbility = "defend-critical-value"
	ItemMainAbility_DEFEND_DODGE_BASE_PERCENT ItemMainAbility = "defend-dodge-base-percent"
	ItemMainAbility_DEFEND_DODGE_VALUE ItemMainAbility = "defend-dodge-value"
	ItemMainAbility_DEFEND_PARRY_BASE_PERCENT ItemMainAbility = "defend-parry-base-percent"
	ItemMainAbility_DEFEND_PARRY_VALUE ItemMainAbility = "defend-parry-value"
	ItemMainAbility_DEFEND_STIFF_DURATION_BASE_PERCENT ItemMainAbility = "defend-stiff-duration-base-percent"
	ItemMainAbility_DEFEND_STIFF_DURATION_VALUE ItemMainAbility = "defend-stiff-duration-value"
	ItemMainAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT ItemMainAbility = "defend-physical-damage-reduce-percent"
	ItemMainAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT ItemMainAbility = "defend-force-damage-reduce-percent"
	ItemMainAbility_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "defend-damage-modify-percent"
	ItemMainAbility_DEFEND_DAMAGE_MODIFY_DIFF ItemMainAbility = "defend-damage-modify-diff"
	ItemMainAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT ItemMainAbility = "defend-perfect-parry-reduce-percent"
	ItemMainAbility_DEFEND_COUNTER_REDUCE_PERCENT ItemMainAbility = "defend-counter-reduce-percent"
	ItemMainAbility_ATTACK_HIT_BASE_PERCENT ItemMainAbility = "attack-hit-base-percent"
	ItemMainAbility_ATTACK_HIT_VALUE ItemMainAbility = "attack-hit-value"
	ItemMainAbility_ATTACK_CRITICAL_BASE_PERCENT ItemMainAbility = "attack-critical-base-percent"
	ItemMainAbility_ATTACK_CRITICAL_DAMAGE_PERCENT ItemMainAbility = "attack-critical-damage-percent"
	ItemMainAbility_ATTACK_CRITICAL_VALUE ItemMainAbility = "attack-critical-value"
	ItemMainAbility_ATTACK_STIFF_DURATION_BASE_PERCENT ItemMainAbility = "attack-stiff-duration-base-percent"
	ItemMainAbility_ATTACK_STIFF_DURATION_VALUE ItemMainAbility = "attack-stiff-duration-value"
	ItemMainAbility_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attack-damage-modify-percent"
	ItemMainAbility_ATTACK_DAMAGE_MODIFY_DIFF ItemMainAbility = "attack-damage-modify-diff"
	ItemMainAbility_ATTACK_PIERCE_VALUE ItemMainAbility = "attack-pierce-value"
	ItemMainAbility_ATTACK_CONCENTRATE_VALUE ItemMainAbility = "attack-concentrate-value"
	ItemMainAbility_MAX_HP ItemMainAbility = "max-hp"
	ItemMainAbility_HP_REGEN ItemMainAbility = "hp-regen"
	ItemMainAbility_HP_REGEN_COMBAT ItemMainAbility = "hp-regen-combat"
	ItemMainAbility_CAST_DURATION_BASE_PERCENT ItemMainAbility = "cast-duration-base-percent"
	ItemMainAbility_CAST_DURATION_VALUE ItemMainAbility = "cast-duration-value"
	ItemMainAbility_HATE_POWER_VALUE ItemMainAbility = "hate-power-value"
	ItemMainAbility_HEAL_POWER_VALUE ItemMainAbility = "heal-power-value"
	ItemMainAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemMainAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	ItemMainAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE ItemMainAbility = "pve-boss-level-npc-defend-power-equip-value"
	ItemMainAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemMainAbility = "pvp-attack-power-equip-min-and-max"
	ItemMainAbility_PVP_DEFEND_POWER_EQUIP_VALUE ItemMainAbility = "pvp-defend-power-equip-value"
	ItemMainAbility_ABNORMAL_DEFEND_BASE_PERCENT ItemMainAbility = "abnormal-defend-base-percent"
	ItemMainAbility_ABNORMAL_DEFEND_POWER_VALUE ItemMainAbility = "abnormal-defend-power-value"
	ItemMainAbility_ATTACK_CRITICAL_DAMAGE_VALUE ItemMainAbility = "attack-critical-damage-value"
	ItemMainAbility_ABNORMAL_ATTACK_POWER_VALUE ItemMainAbility = "abnormal-attack-power-value"
	ItemMainAbility_ABNORMAL_ATTACK_BASE_PERCENT ItemMainAbility = "abnormal-attack-base-percent"
	ItemMainAbility_MAX_GUARD_GAUGE ItemMainAbility = "max-guard-gauge"
	ItemMainAbility_ATTACK_ATTRIBUTE_VALUE ItemMainAbility = "attack-attribute-value"
	ItemMainAbility_ATTACK_ATTRIBUTE_BASE_PERCENT ItemMainAbility = "attack-attribute-base-percent"
	ItemMainAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE ItemMainAbility = "r-attack-stiff-duration-equip-value"
	ItemMainAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE ItemMainAbility = "r-defend-stiff-duration-equip-value"
	ItemMainAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP ItemMainAbility = "r-aoe-defend-power-value-equip"
	ItemMainAbility_R_HEAL_POWER_EQUIP_VALUE ItemMainAbility = "r-heal-power-equip-value"
	ItemMainAbility_R_DEFEND_STRENGTH_EQUIP_VALUE ItemMainAbility = "r-defend-strength-equip-value"
	ItemMainAbility_R_ATTACK_PRECISE_EQUIP_VALUE ItemMainAbility = "r-attack-precise-equip-value"
	ItemMainAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP ItemMainAbility = "r-attack-aoe-pierce-value-equip"
	ItemMainAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemMainAbility = "r-attack-abnormal-hit-equip-value"
	ItemMainAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE ItemMainAbility = "r-defend-abnormal-dodge-equip-value"
	ItemMainAbility_R_SUPPORT_POWER_EQUIP_VALUE ItemMainAbility = "r-support-power-equip-value"
	ItemMainAbility_R_HYPERMOVE_POWER_EQUIP_VALUE ItemMainAbility = "r-hypermove-power-equip-value"
	ItemMainAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT ItemMainAbility = "defend-difficulty-type-damage-reduce-percent"
	ItemMainAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP ItemMainAbility = "attack-attribute-value-equip"
	ItemMainAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP ItemMainAbility = "abnormal-attack-power-value-equip"
	ItemMainAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP ItemMainAbility = "attack-critical-damage-value-equip"
	ItemMainAbility_ATTACK_PIERCE_BASE_PERCENT ItemMainAbility = "attack-pierce-base-percent"
	ItemMainAbility_HEAL_POWER_BASE_PERCENT ItemMainAbility = "heal-power-base-percent"
	ItemMainAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-1-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-2-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-3-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-4-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-5-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-6-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-7-attack-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-1-defend-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-2-defend-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-3-defend-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-4-defend-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-5-defend-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-6-defend-damage-modify-percent"
	ItemMainAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "race-type-7-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-1-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-2-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-3-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-4-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-5-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-6-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-7-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-8-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-9-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-10-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-11-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-12-attack-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-1-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-2-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-3-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-4-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-5-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-6-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-7-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-8-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-9-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-10-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-11-defend-damage-modify-percent"
	ItemMainAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT ItemMainAbility = "attribute-type-12-defend-damage-modify-percent"
	ItemMainAbility_DEFEND_CRITICAL_DAMAGE_VALUE ItemMainAbility = "defend-critical-damage-value"
	ItemMainAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP ItemMainAbility = "defend-critical-damage-value-equip"
	ItemMainAbility_ATTACK_PARRY_PIERCE_PERCENT ItemMainAbility = "attack-parry-pierce-percent"
	ItemMainAbility_DEFEND_CRITICAL_DAMAGE_PERCENT ItemMainAbility = "defend-critical-damage-percent"
	ItemMainAbility_JOB_ABILITY_1 ItemMainAbility = "job-ability-1"
	ItemMainAbility_JOB_ABILITY_2 ItemMainAbility = "job-ability-2"
	ItemMainAbility_HEAL_POWER_DIFF ItemMainAbility = "heal-power-diff"
	ItemMainAbility_AOE_DEFEND_BASE_PERCENT ItemMainAbility = "aoe-defend-base-percent"
	ItemMainAbility_AOE_DEFEND_POWER_VALUE ItemMainAbility = "aoe-defend-power-value"
	ItemMainAbility_HATE_POWER_EQUIP_VALUE ItemMainAbility = "hate-power-equip-value"
	ItemMainAbility_ADDITIONAL_EXP_DIFF_BY_KILL ItemMainAbility = "additional-exp-diff-by-kill"
	ItemMainAbility_ADDITIONAL_EXP_PERCENT_BY_KILL ItemMainAbility = "additional-exp-percent-by-kill"
	ItemMainAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemMainAbility = "attack-abnormal-hit-equip-value"
	ItemMainAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE ItemMainAbility = "defend-abnormal-resistance-equip-value"
)

func (t *ItemMainAbility) UnmarshalText(text []byte) error {
	*t = ItemMainAbility(string(text))
	return nil
}


// ItemRequiredSeedItemGrowthCourse 枚举类型定义
type ItemRequiredSeedItemGrowthCourse string

const (
	ItemRequiredSeedItemGrowthCourse_NONE ItemRequiredSeedItemGrowthCourse = "none"
	ItemRequiredSeedItemGrowthCourse_NORMAL ItemRequiredSeedItemGrowthCourse = "normal"
	ItemRequiredSeedItemGrowthCourse_COIN ItemRequiredSeedItemGrowthCourse = "coin"
)

func (t *ItemRequiredSeedItemGrowthCourse) UnmarshalText(text []byte) error {
	*t = ItemRequiredSeedItemGrowthCourse(string(text))
	return nil
}


// ItemRequiredSeedItemConditionType 枚举类型定义
type ItemRequiredSeedItemConditionType string

const (
	ItemRequiredSeedItemConditionType_NONE ItemRequiredSeedItemConditionType = "none"
	ItemRequiredSeedItemConditionType_ALL ItemRequiredSeedItemConditionType = "all"
	ItemRequiredSeedItemConditionType_WEAPON ItemRequiredSeedItemConditionType = "weapon"
	ItemRequiredSeedItemConditionType_SWORD ItemRequiredSeedItemConditionType = "sword"
	ItemRequiredSeedItemConditionType_BLADE_MASTER_SWORD ItemRequiredSeedItemConditionType = "blade-master-sword"
	ItemRequiredSeedItemConditionType_LYN_SWORD ItemRequiredSeedItemConditionType = "lyn-sword"
	ItemRequiredSeedItemConditionType_GAUNTLET ItemRequiredSeedItemConditionType = "gauntlet"
	ItemRequiredSeedItemConditionType_STAFF ItemRequiredSeedItemConditionType = "staff"
	ItemRequiredSeedItemConditionType_AURA_BANGLE ItemRequiredSeedItemConditionType = "aura-bangle"
	ItemRequiredSeedItemConditionType_DAGGER ItemRequiredSeedItemConditionType = "dagger"
	ItemRequiredSeedItemConditionType_AXE ItemRequiredSeedItemConditionType = "axe"
	ItemRequiredSeedItemConditionType_ACCESSORY ItemRequiredSeedItemConditionType = "accessory"
	ItemRequiredSeedItemConditionType_RING ItemRequiredSeedItemConditionType = "ring"
	ItemRequiredSeedItemConditionType_EARRING ItemRequiredSeedItemConditionType = "earring"
	ItemRequiredSeedItemConditionType_NECKLACE ItemRequiredSeedItemConditionType = "necklace"
	ItemRequiredSeedItemConditionType_BELT ItemRequiredSeedItemConditionType = "belt"
	ItemRequiredSeedItemConditionType_BRACELET ItemRequiredSeedItemConditionType = "bracelet"
	ItemRequiredSeedItemConditionType_SOUL ItemRequiredSeedItemConditionType = "soul"
	ItemRequiredSeedItemConditionType_ASSASSIN_DAGGER ItemRequiredSeedItemConditionType = "assassin-dagger"
	ItemRequiredSeedItemConditionType_WARLOCK_DAGGER ItemRequiredSeedItemConditionType = "warlock-dagger"
	ItemRequiredSeedItemConditionType_GEM_1 ItemRequiredSeedItemConditionType = "gem-1"
	ItemRequiredSeedItemConditionType_GEM_2 ItemRequiredSeedItemConditionType = "gem-2"
	ItemRequiredSeedItemConditionType_GEM_3 ItemRequiredSeedItemConditionType = "gem-3"
	ItemRequiredSeedItemConditionType_GEM_4 ItemRequiredSeedItemConditionType = "gem-4"
	ItemRequiredSeedItemConditionType_GEM_5 ItemRequiredSeedItemConditionType = "gem-5"
	ItemRequiredSeedItemConditionType_GEM_6 ItemRequiredSeedItemConditionType = "gem-6"
	ItemRequiredSeedItemConditionType_GEM_7 ItemRequiredSeedItemConditionType = "gem-7"
	ItemRequiredSeedItemConditionType_GEM_8 ItemRequiredSeedItemConditionType = "gem-8"
	ItemRequiredSeedItemConditionType_SOUL_2 ItemRequiredSeedItemConditionType = "soul-2"
	ItemRequiredSeedItemConditionType_GLOVES ItemRequiredSeedItemConditionType = "gloves"
	ItemRequiredSeedItemConditionType_PET_1 ItemRequiredSeedItemConditionType = "pet-1"
	ItemRequiredSeedItemConditionType_PET_2 ItemRequiredSeedItemConditionType = "pet-2"
	ItemRequiredSeedItemConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemRequiredSeedItemConditionType = "kung-fu-fighter-gauntlet"
	ItemRequiredSeedItemConditionType_SOUL_FIGHTER_GAUNTLET ItemRequiredSeedItemConditionType = "soul-fighter-gauntlet"
	ItemRequiredSeedItemConditionType_SHOOTER_GUN ItemRequiredSeedItemConditionType = "shooter-gun"
	ItemRequiredSeedItemConditionType_RUNE_1 ItemRequiredSeedItemConditionType = "rune-1"
	ItemRequiredSeedItemConditionType_RUNE_2 ItemRequiredSeedItemConditionType = "rune-2"
	ItemRequiredSeedItemConditionType_WEAPON_ENCHANT_GEM ItemRequiredSeedItemConditionType = "weapon-enchant-gem"
	ItemRequiredSeedItemConditionType_WEAPON_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "weapon-enchant-gem-1"
	ItemRequiredSeedItemConditionType_WEAPON_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "weapon-enchant-gem-2"
	ItemRequiredSeedItemConditionType_GREAT_SWORD ItemRequiredSeedItemConditionType = "great-sword"
	ItemRequiredSeedItemConditionType_LONG_BOW ItemRequiredSeedItemConditionType = "long-bow"
	ItemRequiredSeedItemConditionType_SPEAR ItemRequiredSeedItemConditionType = "spear"
	ItemRequiredSeedItemConditionType_ORB ItemRequiredSeedItemConditionType = "orb"
	ItemRequiredSeedItemConditionType_DUAL_BLADE ItemRequiredSeedItemConditionType = "dual-blade"
	ItemRequiredSeedItemConditionType_NOVA ItemRequiredSeedItemConditionType = "nova"
	ItemRequiredSeedItemConditionType_BADGE_1 ItemRequiredSeedItemConditionType = "badge-1"
	ItemRequiredSeedItemConditionType_BADGE_2 ItemRequiredSeedItemConditionType = "badge-2"
	ItemRequiredSeedItemConditionType_BADGE_3 ItemRequiredSeedItemConditionType = "badge-3"
	ItemRequiredSeedItemConditionType_BADGE_APPEARANCE ItemRequiredSeedItemConditionType = "badge-appearance"
	ItemRequiredSeedItemConditionType_ACCESSORY_ENCHANT_GEM ItemRequiredSeedItemConditionType = "accessory-enchant-gem"
	ItemRequiredSeedItemConditionType_RING_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "ring-enchant-gem-1"
	ItemRequiredSeedItemConditionType_RING_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "ring-enchant-gem-2"
	ItemRequiredSeedItemConditionType_RING_ENCHANT_GEM_3 ItemRequiredSeedItemConditionType = "ring-enchant-gem-3"
	ItemRequiredSeedItemConditionType_EARRING_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "earring-enchant-gem-1"
	ItemRequiredSeedItemConditionType_EARRING_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "earring-enchant-gem-2"
	ItemRequiredSeedItemConditionType_EARRING_ENCHANT_GEM_3 ItemRequiredSeedItemConditionType = "earring-enchant-gem-3"
	ItemRequiredSeedItemConditionType_NECKLACE_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "necklace-enchant-gem-1"
	ItemRequiredSeedItemConditionType_NECKLACE_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "necklace-enchant-gem-2"
	ItemRequiredSeedItemConditionType_NECKLACE_ENCHANT_GEM_3 ItemRequiredSeedItemConditionType = "necklace-enchant-gem-3"
	ItemRequiredSeedItemConditionType_BELT_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "belt-enchant-gem-1"
	ItemRequiredSeedItemConditionType_BELT_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "belt-enchant-gem-2"
	ItemRequiredSeedItemConditionType_BELT_ENCHANT_GEM_3 ItemRequiredSeedItemConditionType = "belt-enchant-gem-3"
	ItemRequiredSeedItemConditionType_BRACELET_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "bracelet-enchant-gem-1"
	ItemRequiredSeedItemConditionType_BRACELET_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "bracelet-enchant-gem-2"
	ItemRequiredSeedItemConditionType_BRACELET_ENCHANT_GEM_3 ItemRequiredSeedItemConditionType = "bracelet-enchant-gem-3"
	ItemRequiredSeedItemConditionType_GLOVES_ENCHANT_GEM_1 ItemRequiredSeedItemConditionType = "gloves-enchant-gem-1"
	ItemRequiredSeedItemConditionType_GLOVES_ENCHANT_GEM_2 ItemRequiredSeedItemConditionType = "gloves-enchant-gem-2"
	ItemRequiredSeedItemConditionType_GLOVES_ENCHANT_GEM_3 ItemRequiredSeedItemConditionType = "gloves-enchant-gem-3"
	ItemRequiredSeedItemConditionType_INSTRUMENT ItemRequiredSeedItemConditionType = "instrument"
	ItemRequiredSeedItemConditionType_ARMLET_1 ItemRequiredSeedItemConditionType = "armlet-1"
	ItemRequiredSeedItemConditionType_ARMLET_2 ItemRequiredSeedItemConditionType = "armlet-2"
)

func (t *ItemRequiredSeedItemConditionType) UnmarshalText(text []byte) error {
	*t = ItemRequiredSeedItemConditionType(string(text))
	return nil
}


// ItemRequiredFeedItemConditionType 枚举类型定义
type ItemRequiredFeedItemConditionType string

const (
	ItemRequiredFeedItemConditionType_NONE ItemRequiredFeedItemConditionType = "none"
	ItemRequiredFeedItemConditionType_ALL ItemRequiredFeedItemConditionType = "all"
	ItemRequiredFeedItemConditionType_WEAPON ItemRequiredFeedItemConditionType = "weapon"
	ItemRequiredFeedItemConditionType_SWORD ItemRequiredFeedItemConditionType = "sword"
	ItemRequiredFeedItemConditionType_BLADE_MASTER_SWORD ItemRequiredFeedItemConditionType = "blade-master-sword"
	ItemRequiredFeedItemConditionType_LYN_SWORD ItemRequiredFeedItemConditionType = "lyn-sword"
	ItemRequiredFeedItemConditionType_GAUNTLET ItemRequiredFeedItemConditionType = "gauntlet"
	ItemRequiredFeedItemConditionType_STAFF ItemRequiredFeedItemConditionType = "staff"
	ItemRequiredFeedItemConditionType_AURA_BANGLE ItemRequiredFeedItemConditionType = "aura-bangle"
	ItemRequiredFeedItemConditionType_DAGGER ItemRequiredFeedItemConditionType = "dagger"
	ItemRequiredFeedItemConditionType_AXE ItemRequiredFeedItemConditionType = "axe"
	ItemRequiredFeedItemConditionType_ACCESSORY ItemRequiredFeedItemConditionType = "accessory"
	ItemRequiredFeedItemConditionType_RING ItemRequiredFeedItemConditionType = "ring"
	ItemRequiredFeedItemConditionType_EARRING ItemRequiredFeedItemConditionType = "earring"
	ItemRequiredFeedItemConditionType_NECKLACE ItemRequiredFeedItemConditionType = "necklace"
	ItemRequiredFeedItemConditionType_BELT ItemRequiredFeedItemConditionType = "belt"
	ItemRequiredFeedItemConditionType_BRACELET ItemRequiredFeedItemConditionType = "bracelet"
	ItemRequiredFeedItemConditionType_SOUL ItemRequiredFeedItemConditionType = "soul"
	ItemRequiredFeedItemConditionType_ASSASSIN_DAGGER ItemRequiredFeedItemConditionType = "assassin-dagger"
	ItemRequiredFeedItemConditionType_WARLOCK_DAGGER ItemRequiredFeedItemConditionType = "warlock-dagger"
	ItemRequiredFeedItemConditionType_GEM_1 ItemRequiredFeedItemConditionType = "gem-1"
	ItemRequiredFeedItemConditionType_GEM_2 ItemRequiredFeedItemConditionType = "gem-2"
	ItemRequiredFeedItemConditionType_GEM_3 ItemRequiredFeedItemConditionType = "gem-3"
	ItemRequiredFeedItemConditionType_GEM_4 ItemRequiredFeedItemConditionType = "gem-4"
	ItemRequiredFeedItemConditionType_GEM_5 ItemRequiredFeedItemConditionType = "gem-5"
	ItemRequiredFeedItemConditionType_GEM_6 ItemRequiredFeedItemConditionType = "gem-6"
	ItemRequiredFeedItemConditionType_GEM_7 ItemRequiredFeedItemConditionType = "gem-7"
	ItemRequiredFeedItemConditionType_GEM_8 ItemRequiredFeedItemConditionType = "gem-8"
	ItemRequiredFeedItemConditionType_SOUL_2 ItemRequiredFeedItemConditionType = "soul-2"
	ItemRequiredFeedItemConditionType_GLOVES ItemRequiredFeedItemConditionType = "gloves"
	ItemRequiredFeedItemConditionType_PET_1 ItemRequiredFeedItemConditionType = "pet-1"
	ItemRequiredFeedItemConditionType_PET_2 ItemRequiredFeedItemConditionType = "pet-2"
	ItemRequiredFeedItemConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemRequiredFeedItemConditionType = "kung-fu-fighter-gauntlet"
	ItemRequiredFeedItemConditionType_SOUL_FIGHTER_GAUNTLET ItemRequiredFeedItemConditionType = "soul-fighter-gauntlet"
	ItemRequiredFeedItemConditionType_SHOOTER_GUN ItemRequiredFeedItemConditionType = "shooter-gun"
	ItemRequiredFeedItemConditionType_RUNE_1 ItemRequiredFeedItemConditionType = "rune-1"
	ItemRequiredFeedItemConditionType_RUNE_2 ItemRequiredFeedItemConditionType = "rune-2"
	ItemRequiredFeedItemConditionType_WEAPON_ENCHANT_GEM ItemRequiredFeedItemConditionType = "weapon-enchant-gem"
	ItemRequiredFeedItemConditionType_WEAPON_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "weapon-enchant-gem-1"
	ItemRequiredFeedItemConditionType_WEAPON_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "weapon-enchant-gem-2"
	ItemRequiredFeedItemConditionType_GREAT_SWORD ItemRequiredFeedItemConditionType = "great-sword"
	ItemRequiredFeedItemConditionType_LONG_BOW ItemRequiredFeedItemConditionType = "long-bow"
	ItemRequiredFeedItemConditionType_SPEAR ItemRequiredFeedItemConditionType = "spear"
	ItemRequiredFeedItemConditionType_ORB ItemRequiredFeedItemConditionType = "orb"
	ItemRequiredFeedItemConditionType_DUAL_BLADE ItemRequiredFeedItemConditionType = "dual-blade"
	ItemRequiredFeedItemConditionType_NOVA ItemRequiredFeedItemConditionType = "nova"
	ItemRequiredFeedItemConditionType_BADGE_1 ItemRequiredFeedItemConditionType = "badge-1"
	ItemRequiredFeedItemConditionType_BADGE_2 ItemRequiredFeedItemConditionType = "badge-2"
	ItemRequiredFeedItemConditionType_BADGE_3 ItemRequiredFeedItemConditionType = "badge-3"
	ItemRequiredFeedItemConditionType_BADGE_APPEARANCE ItemRequiredFeedItemConditionType = "badge-appearance"
	ItemRequiredFeedItemConditionType_ACCESSORY_ENCHANT_GEM ItemRequiredFeedItemConditionType = "accessory-enchant-gem"
	ItemRequiredFeedItemConditionType_RING_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "ring-enchant-gem-1"
	ItemRequiredFeedItemConditionType_RING_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "ring-enchant-gem-2"
	ItemRequiredFeedItemConditionType_RING_ENCHANT_GEM_3 ItemRequiredFeedItemConditionType = "ring-enchant-gem-3"
	ItemRequiredFeedItemConditionType_EARRING_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "earring-enchant-gem-1"
	ItemRequiredFeedItemConditionType_EARRING_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "earring-enchant-gem-2"
	ItemRequiredFeedItemConditionType_EARRING_ENCHANT_GEM_3 ItemRequiredFeedItemConditionType = "earring-enchant-gem-3"
	ItemRequiredFeedItemConditionType_NECKLACE_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "necklace-enchant-gem-1"
	ItemRequiredFeedItemConditionType_NECKLACE_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "necklace-enchant-gem-2"
	ItemRequiredFeedItemConditionType_NECKLACE_ENCHANT_GEM_3 ItemRequiredFeedItemConditionType = "necklace-enchant-gem-3"
	ItemRequiredFeedItemConditionType_BELT_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "belt-enchant-gem-1"
	ItemRequiredFeedItemConditionType_BELT_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "belt-enchant-gem-2"
	ItemRequiredFeedItemConditionType_BELT_ENCHANT_GEM_3 ItemRequiredFeedItemConditionType = "belt-enchant-gem-3"
	ItemRequiredFeedItemConditionType_BRACELET_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "bracelet-enchant-gem-1"
	ItemRequiredFeedItemConditionType_BRACELET_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "bracelet-enchant-gem-2"
	ItemRequiredFeedItemConditionType_BRACELET_ENCHANT_GEM_3 ItemRequiredFeedItemConditionType = "bracelet-enchant-gem-3"
	ItemRequiredFeedItemConditionType_GLOVES_ENCHANT_GEM_1 ItemRequiredFeedItemConditionType = "gloves-enchant-gem-1"
	ItemRequiredFeedItemConditionType_GLOVES_ENCHANT_GEM_2 ItemRequiredFeedItemConditionType = "gloves-enchant-gem-2"
	ItemRequiredFeedItemConditionType_GLOVES_ENCHANT_GEM_3 ItemRequiredFeedItemConditionType = "gloves-enchant-gem-3"
	ItemRequiredFeedItemConditionType_INSTRUMENT ItemRequiredFeedItemConditionType = "instrument"
	ItemRequiredFeedItemConditionType_ARMLET_1 ItemRequiredFeedItemConditionType = "armlet-1"
	ItemRequiredFeedItemConditionType_ARMLET_2 ItemRequiredFeedItemConditionType = "armlet-2"
)

func (t *ItemRequiredFeedItemConditionType) UnmarshalText(text []byte) error {
	*t = ItemRequiredFeedItemConditionType(string(text))
	return nil
}


// ItemTimeLimitType 枚举类型定义
type ItemTimeLimitType string

const (
	ItemTimeLimitType_INVALID ItemTimeLimitType = "invalid"
	ItemTimeLimitType_NONE ItemTimeLimitType = "none"
	ItemTimeLimitType_DURATION ItemTimeLimitType = "duration"
	ItemTimeLimitType_FIXED ItemTimeLimitType = "fixed"
	ItemTimeLimitType_DURATION_WITH_FIXED ItemTimeLimitType = "duration-with-fixed"
	ItemTimeLimitType_UNDEFINED ItemTimeLimitType = "undefined"
)

func (t *ItemTimeLimitType) UnmarshalText(text []byte) error {
	*t = ItemTimeLimitType(string(text))
	return nil
}


// ItemDeleteExpirationType 枚举类型定义
type ItemDeleteExpirationType string

const (
	ItemDeleteExpirationType_NONE ItemDeleteExpirationType = "none"
	ItemDeleteExpirationType_SELL ItemDeleteExpirationType = "sell"
)

func (t *ItemDeleteExpirationType) UnmarshalText(text []byte) error {
	*t = ItemDeleteExpirationType(string(text))
	return nil
}


// ItemFusionCategory1 枚举类型定义
type ItemFusionCategory1 string

const (
	ItemFusionCategory1_NONE ItemFusionCategory1 = "none"
	ItemFusionCategory1_ALL ItemFusionCategory1 = "all"
	ItemFusionCategory1_DRESS ItemFusionCategory1 = "dress"
	ItemFusionCategory1_SUMMONED_PET_DRESS ItemFusionCategory1 = "summoned-pet-dress"
	ItemFusionCategory1_EQUIP_GEM ItemFusionCategory1 = "equip-gem"
	ItemFusionCategory1_WEAPON_GEM ItemFusionCategory1 = "weapon-gem"
	ItemFusionCategory1_WEAPON ItemFusionCategory1 = "weapon"
	ItemFusionCategory1_ACCESSORY ItemFusionCategory1 = "accessory"
	ItemFusionCategory1_SOUL ItemFusionCategory1 = "soul"
	ItemFusionCategory1_SOUL_2 ItemFusionCategory1 = "soul-2"
	ItemFusionCategory1_NOVA ItemFusionCategory1 = "nova"
	ItemFusionCategory1_PET ItemFusionCategory1 = "pet"
	ItemFusionCategory1_CORUNDUM ItemFusionCategory1 = "corundum"
)

func (t *ItemFusionCategory1) UnmarshalText(text []byte) error {
	*t = ItemFusionCategory1(string(text))
	return nil
}


// ItemFusionCategory2 枚举类型定义
type ItemFusionCategory2 string

const (
	ItemFusionCategory2_NONE ItemFusionCategory2 = "none"
	ItemFusionCategory2_COSTUME ItemFusionCategory2 = "costume"
	ItemFusionCategory2_HEAD_ATTACH ItemFusionCategory2 = "head-attach"
	ItemFusionCategory2_FACE_ATTACH ItemFusionCategory2 = "face-attach"
	ItemFusionCategory2_COSTUME_ATTACH ItemFusionCategory2 = "costume-attach"
	ItemFusionCategory2_SUMMONED_PET_COSTUME ItemFusionCategory2 = "summoned-pet-costume"
	ItemFusionCategory2_SUMMONED_PET_HAT ItemFusionCategory2 = "summoned-pet-hat"
	ItemFusionCategory2_SUMMONED_PET_ATTACH ItemFusionCategory2 = "summoned-pet-attach"
	ItemFusionCategory2_GAM1 ItemFusionCategory2 = "gam1"
	ItemFusionCategory2_GAN2 ItemFusionCategory2 = "gan2"
	ItemFusionCategory2_JIN3 ItemFusionCategory2 = "jin3"
	ItemFusionCategory2_SON4 ItemFusionCategory2 = "son4"
	ItemFusionCategory2_RI5 ItemFusionCategory2 = "ri5"
	ItemFusionCategory2_GON6 ItemFusionCategory2 = "gon6"
	ItemFusionCategory2_TAE7 ItemFusionCategory2 = "tae7"
	ItemFusionCategory2_GEON8 ItemFusionCategory2 = "geon8"
	ItemFusionCategory2_WEAPON_GEM ItemFusionCategory2 = "weapon-gem"
	ItemFusionCategory2_SWORD ItemFusionCategory2 = "sword"
	ItemFusionCategory2_GAUNTLET ItemFusionCategory2 = "gauntlet"
	ItemFusionCategory2_AURA_BANGLE ItemFusionCategory2 = "aura-bangle"
	ItemFusionCategory2_AXE ItemFusionCategory2 = "axe"
	ItemFusionCategory2_DAGGER ItemFusionCategory2 = "dagger"
	ItemFusionCategory2_STAFF ItemFusionCategory2 = "staff"
	ItemFusionCategory2_LYN_SWORD ItemFusionCategory2 = "lyn-sword"
	ItemFusionCategory2_WARLOCK_DAGGER ItemFusionCategory2 = "warlock-dagger"
	ItemFusionCategory2_SOUL_FIGHTER_GAUNTLET ItemFusionCategory2 = "soul-fighter-gauntlet"
	ItemFusionCategory2_GUN ItemFusionCategory2 = "gun"
	ItemFusionCategory2_LONG_BOW ItemFusionCategory2 = "long-bow"
	ItemFusionCategory2_GREAT_SWORD ItemFusionCategory2 = "great-sword"
	ItemFusionCategory2_ORB ItemFusionCategory2 = "orb"
	ItemFusionCategory2_NECKLACE ItemFusionCategory2 = "necklace"
	ItemFusionCategory2_RING ItemFusionCategory2 = "ring"
	ItemFusionCategory2_EARRING ItemFusionCategory2 = "earring"
	ItemFusionCategory2_BRACELET ItemFusionCategory2 = "bracelet"
	ItemFusionCategory2_BELT ItemFusionCategory2 = "belt"
	ItemFusionCategory2_GLOVES ItemFusionCategory2 = "gloves"
	ItemFusionCategory2_SOUL ItemFusionCategory2 = "soul"
	ItemFusionCategory2_SOUL_2 ItemFusionCategory2 = "soul-2"
	ItemFusionCategory2_NOVA ItemFusionCategory2 = "nova"
	ItemFusionCategory2_PET ItemFusionCategory2 = "pet"
	ItemFusionCategory2_CORUNDUM_WHITE ItemFusionCategory2 = "corundum-white"
	ItemFusionCategory2_CORUNDUM_BLACK ItemFusionCategory2 = "corundum-black"
	ItemFusionCategory2_CORUNDUM_PINK ItemFusionCategory2 = "corundum-pink"
	ItemFusionCategory2_CORUNDUM_YELLOW ItemFusionCategory2 = "corundum-yellow"
	ItemFusionCategory2_CORUNDUM_BLUEGREEN ItemFusionCategory2 = "corundum-bluegreen"
	ItemFusionCategory2_CORUNDUM_BLUE ItemFusionCategory2 = "corundum-blue"
	ItemFusionCategory2_DUAL_BLADE ItemFusionCategory2 = "dual-blade"
	ItemFusionCategory2_INSTRUMENT ItemFusionCategory2 = "instrument"
)

func (t *ItemFusionCategory2) UnmarshalText(text []byte) error {
	*t = ItemFusionCategory2(string(text))
	return nil
}


// ItemBoastEventType 枚举类型定义
type ItemBoastEventType string

const (
	ItemBoastEventType_NONE ItemBoastEventType = "none"
	ItemBoastEventType_CONDITIONAL ItemBoastEventType = "conditional"
	ItemBoastEventType_ALWAYS ItemBoastEventType = "always"
)

func (t *ItemBoastEventType) UnmarshalText(text []byte) error {
	*t = ItemBoastEventType(string(text))
	return nil
}


// ItemUiIconState 枚举类型定义
type ItemUiIconState string

const (
	ItemUiIconState_NONE ItemUiIconState = "none"
	ItemUiIconState_DECOMPOSE ItemUiIconState = "decompose"
	ItemUiIconState_SELL ItemUiIconState = "sell"
	ItemUiIconState_EXCHANGE ItemUiIconState = "exchange"
)

func (t *ItemUiIconState) UnmarshalText(text []byte) error {
	*t = ItemUiIconState(string(text))
	return nil
}


// ItemItemStyle 枚举类型定义
type ItemItemStyle string

const (
	ItemItemStyle_NONE ItemItemStyle = "none"
	ItemItemStyle_NORMAL ItemItemStyle = "normal"
	ItemItemStyle_PVE_WEAPON1 ItemItemStyle = "pve-weapon1"
	ItemItemStyle_PVE_WEAPON2 ItemItemStyle = "pve-weapon2"
	ItemItemStyle_RAID_WEAPON1 ItemItemStyle = "raid-weapon1"
	ItemItemStyle_HC_WEAPON1 ItemItemStyle = "hc-weapon1"
	ItemItemStyle_AWAKEN1 ItemItemStyle = "awaken1"
	ItemItemStyle_AWAKEN2 ItemItemStyle = "awaken2"
	ItemItemStyle_AWAKEN3 ItemItemStyle = "awaken3"
	ItemItemStyle_PVP ItemItemStyle = "pvp"
	ItemItemStyle_SOUL_LONG ItemItemStyle = "soul-long"
	ItemItemStyle_SOUL_SHORT ItemItemStyle = "soul-short"
)

func (t *ItemItemStyle) UnmarshalText(text []byte) error {
	*t = ItemItemStyle(string(text))
	return nil
}


// ItemWeapon 子结构
type ItemWeapon struct {
	WeaponType                    ItemWeaponWeaponType `bns:"weapon-type;required:true;max:0" json:"weapon-type" xml:"weapon-type,attr"`
	EquipShow                     string `bns:"equip-show;max:256" json:"equip-show" xml:"equip-show,attr"`
	DefaultGemLevel               int16 `bns:"default-gem-level;min:1;max:32767;default:1" json:"default-gem-level" xml:"default-gem-level,attr"`
	MaxGemSlotLevel               int16 `bns:"max-gem-slot-level;min:3;max:7;default:3" json:"max-gem-slot-level" xml:"max-gem-slot-level,attr"`
	IdentifyEnable                bool `bns:"identify-enable;max:0;default:n" json:"identify-enable" xml:"identify-enable,attr"`
	IdentifyGrocery               string `bns:"identify-grocery;max:0" json:"identify-grocery" xml:"identify-grocery,attr"`
	GemSlotByProbability          bool `bns:"gem-slot-by-probability;max:0;default:n" json:"gem-slot-by-probability" xml:"gem-slot-by-probability,attr"`
	GemSlotType                   ItemWeaponGemSlotType `bns:"gem-slot-type;repeat:4;max:0;default:closed" json:"gem-slot-type" xml:"gem-slot-type,attr"`
	OpenGemSlotGrocery            []string `bns:"open-gem-slot-grocery;repeat:8;max:0" json:"open-gem-slot-grocery" xml:"open-gem-slot-grocery,attr"`
	OpenGemSlotGroceryCount       []int16 `bns:"open-gem-slot-grocery-count;repeat:8;min:-32768;max:32767;default:1" json:"open-gem-slot-grocery-count" xml:"open-gem-slot-grocery-count,attr"`
	OpenGemSlotPrice              []int32 `bns:"open-gem-slot-price;repeat:8;min:-2147483647;default:0" json:"open-gem-slot-price" xml:"open-gem-slot-price,attr"`
	FixedOpenGemSlot              int8 `bns:"fixed-open-gem-slot;max:8;default:0" json:"fixed-open-gem-slot" xml:"fixed-open-gem-slot,attr"`
	MaxGemSlotCount               int8 `bns:"max-gem-slot-count;max:8;default:4" json:"max-gem-slot-count" xml:"max-gem-slot-count,attr"`
	EnchantGemSlotUsable          []bool `bns:"enchant-gem-slot-usable;repeat:2;max:0;default:n" json:"enchant-gem-slot-usable" xml:"enchant-gem-slot-usable,attr"`
	Repairable                    bool `bns:"repairable;max:0;default:y" json:"repairable" xml:"repairable,attr"`
	RepairLevel                   int16 `bns:"repair-level;min:1;max:32767;default:1" json:"repair-level" xml:"repair-level,attr"`
	RepairItemCount               int16 `bns:"repair-item-count;min:1;max:32767;default:1" json:"repair-item-count" xml:"repair-item-count,attr"`
	UiRepairItem                  string `bns:"ui-repair-item;max:0" json:"ui-repair-item" xml:"ui-repair-item,attr"`
	GemSlotExpandable             bool `bns:"gem-slot-expandable;max:0;default:n" json:"gem-slot-expandable" xml:"gem-slot-expandable,attr"`
	SkillByEquipment              string `bns:"skill-by-equipment;max:0" json:"skill-by-equipment" xml:"skill-by-equipment,attr"`
	WeaponAppearanceChangeType    ItemWeaponWeaponAppearanceChangeType `bns:"weapon-appearance-change-type;max:0;default:none" json:"weapon-appearance-change-type" xml:"weapon-appearance-change-type,attr"`
	Pet                           string `bns:"pet;max:0" json:"pet" xml:"pet,attr"`
	ClosetGroupId                 int32 `bns:"closet-group-id;min:-2147483647;default:0" json:"closet-group-id" xml:"closet-group-id,attr"`
	SkillSkin                     string `bns:"skill-skin;max:0" json:"skill-skin" xml:"skill-skin,attr"`
	HiddenPowerAttach             int16 `bns:"hidden-power-attach;max:32767;default:0" json:"hidden-power-attach" xml:"hidden-power-attach,attr"`
	UnsealConsumeItem2            []string `bns:"unseal-consume-item2;repeat:4;max:0" json:"unseal-consume-item2" xml:"unseal-consume-item2,attr"`
	UnsealConsumeItem2StackCount  []int16 `bns:"unseal-consume-item2-stack-count;repeat:4;max:1000;default:0" json:"unseal-consume-item2-stack-count" xml:"unseal-consume-item2-stack-count,attr"`
	WeaponAppearanceJobChange     bool `bns:"weapon-appearance-job-change;max:0;default:n" json:"weapon-appearance-job-change" xml:"weapon-appearance-job-change,attr"`
	SoulGemSlotProbability        int8 `bns:"soul-gem-slot-probability;max:100;default:0" json:"soul-gem-slot-probability" xml:"soul-gem-slot-probability,attr"`
	StarStoneSlotPropWeight       []int16 `bns:"star-stone-slot-prop-weight;repeat:9;max:10000;default:0" json:"star-stone-slot-prop-weight" xml:"star-stone-slot-prop-weight,attr"`
	InitStarStoneSlotCostGroup    string `bns:"init-star-stone-slot-cost-group;max:0" json:"init-star-stone-slot-cost-group" xml:"init-star-stone-slot-cost-group,attr"`
}

// ItemWeaponWeaponType 枚举类型定义
type ItemWeaponWeaponType string

const (
	ItemWeaponWeaponType_NONE ItemWeaponWeaponType = "none"
	ItemWeaponWeaponType_BARE_HAND ItemWeaponWeaponType = "bare-hand"
	ItemWeaponWeaponType_SWORD ItemWeaponWeaponType = "sword"
	ItemWeaponWeaponType_GAUNTLET ItemWeaponWeaponType = "gauntlet"
	ItemWeaponWeaponType_AURA_BANGLE ItemWeaponWeaponType = "aura-bangle"
	ItemWeaponWeaponType_PISTOL ItemWeaponWeaponType = "pistol"
	ItemWeaponWeaponType_RIFLE ItemWeaponWeaponType = "rifle"
	ItemWeaponWeaponType_TWO_HANDED_AXE ItemWeaponWeaponType = "two-handed-axe"
	ItemWeaponWeaponType_BOW ItemWeaponWeaponType = "bow"
	ItemWeaponWeaponType_STAFF ItemWeaponWeaponType = "staff"
	ItemWeaponWeaponType_DAGGER ItemWeaponWeaponType = "dagger"
	ItemWeaponWeaponType_PET_1 ItemWeaponWeaponType = "pet-1"
	ItemWeaponWeaponType_PET_2 ItemWeaponWeaponType = "pet-2"
	ItemWeaponWeaponType_GUN ItemWeaponWeaponType = "gun"
	ItemWeaponWeaponType_GREAT_SWORD ItemWeaponWeaponType = "great-sword"
	ItemWeaponWeaponType_LONG_BOW ItemWeaponWeaponType = "long-bow"
	ItemWeaponWeaponType_SPEAR ItemWeaponWeaponType = "spear"
	ItemWeaponWeaponType_ORB ItemWeaponWeaponType = "orb"
	ItemWeaponWeaponType_DUAL_BLADE ItemWeaponWeaponType = "dual-blade"
	ItemWeaponWeaponType_INSTRUMENT ItemWeaponWeaponType = "instrument"
)

func (t *ItemWeaponWeaponType) UnmarshalText(text []byte) error {
	*t = ItemWeaponWeaponType(string(text))
	return nil
}


// ItemWeaponGemSlotType 枚举类型定义
type ItemWeaponGemSlotType string

const (
	ItemWeaponGemSlotType_CLOSED ItemWeaponGemSlotType = "closed"
	ItemWeaponGemSlotType_MINUS_ONE ItemWeaponGemSlotType = "minus-one"
	ItemWeaponGemSlotType_PLUS_ZERO ItemWeaponGemSlotType = "plus-zero"
	ItemWeaponGemSlotType_PLUS_ONE ItemWeaponGemSlotType = "plus-one"
	ItemWeaponGemSlotType_MINUS_FOUR ItemWeaponGemSlotType = "minus-four"
	ItemWeaponGemSlotType_MINUS_THREE ItemWeaponGemSlotType = "minus-three"
	ItemWeaponGemSlotType_MINUS_TWO ItemWeaponGemSlotType = "minus-two"
	ItemWeaponGemSlotType_PLUS_TWO ItemWeaponGemSlotType = "plus-two"
	ItemWeaponGemSlotType_PLUS_THREE ItemWeaponGemSlotType = "plus-three"
	ItemWeaponGemSlotType_PLUS_FOUR ItemWeaponGemSlotType = "plus-four"
)

func (t *ItemWeaponGemSlotType) UnmarshalText(text []byte) error {
	*t = ItemWeaponGemSlotType(string(text))
	return nil
}


// ItemWeaponWeaponAppearanceChangeType 枚举类型定义
type ItemWeaponWeaponAppearanceChangeType string

const (
	ItemWeaponWeaponAppearanceChangeType_NONE ItemWeaponWeaponAppearanceChangeType = "none"
	ItemWeaponWeaponAppearanceChangeType_USED_ONLY_AS_TARGET_WEAPON ItemWeaponWeaponAppearanceChangeType = "used-only-as-target-weapon"
	ItemWeaponWeaponAppearanceChangeType_USED_ONLY_AS_APPLYING_WEAPON ItemWeaponWeaponAppearanceChangeType = "used-only-as-applying-weapon"
	ItemWeaponWeaponAppearanceChangeType_BOTH ItemWeaponWeaponAppearanceChangeType = "both"
)

func (t *ItemWeaponWeaponAppearanceChangeType) UnmarshalText(text []byte) error {
	*t = ItemWeaponWeaponAppearanceChangeType(string(text))
	return nil
}


// ItemCostume 子结构
type ItemCostume struct {
	GuildUsed                    bool `bns:"guild-used;max:0;default:n" json:"guild-used" xml:"guild-used,attr"`
	ClosetGroupId                int32 `bns:"closet-group-id;min:-2147483647;default:0" json:"closet-group-id" xml:"closet-group-id,attr"`
	TalkSocial                   string `bns:"talk-social;max:0" json:"talk-social" xml:"talk-social,attr"`
	PairCostume                  string `bns:"pair-costume;max:0" json:"pair-costume" xml:"pair-costume,attr"`
	PairCostumeBrand             string `bns:"pair-costume-brand;max:0" json:"pair-costume-brand" xml:"pair-costume-brand,attr"`
	PairCostumeSignalShow        string `bns:"pair-costume-signal-show;max:256" json:"pair-costume-signal-show" xml:"pair-costume-signal-show,attr"`
	PairCostumeSignalDetachShow  string `bns:"pair-costume-signal-detach-show;max:256" json:"pair-costume-signal-detach-show" xml:"pair-costume-signal-detach-show,attr"`
	CustomDressDesignState       ItemCostumeCustomDressDesignState `bns:"custom-dress-design-state;max:0;default:none" json:"custom-dress-design-state" xml:"custom-dress-design-state,attr"`
	SkillSkin                    string `bns:"skill-skin;max:0" json:"skill-skin" xml:"skill-skin,attr"`
}

// ItemCostumeCustomDressDesignState 枚举类型定义
type ItemCostumeCustomDressDesignState string

const (
	ItemCostumeCustomDressDesignState_NONE ItemCostumeCustomDressDesignState = "none"
	ItemCostumeCustomDressDesignState_DISABLED ItemCostumeCustomDressDesignState = "disabled"
	ItemCostumeCustomDressDesignState_ACTIVATED ItemCostumeCustomDressDesignState = "activated"
)

func (t *ItemCostumeCustomDressDesignState) UnmarshalText(text []byte) error {
	*t = ItemCostumeCustomDressDesignState(string(text))
	return nil
}


// ItemGrocery 子结构
type ItemGrocery struct {
	GroceryType                                ItemGroceryGroceryType `bns:"grocery-type;required:true;max:0" json:"grocery-type" xml:"grocery-type,attr"`
	StackCount                                 int16 `bns:"stack-count;min:1;max:30000;default:1" json:"stack-count" xml:"stack-count,attr"`
	StoreBundleCount                           int16 `bns:"store-bundle-count;max:1000;default:0" json:"store-bundle-count" xml:"store-bundle-count,attr"`
	Skill3                                     string `bns:"skill3;max:0" json:"skill3" xml:"skill3,attr"`
	DuelSkill3                                 string `bns:"duel-skill3;max:0" json:"duel-skill3" xml:"duel-skill3,attr"`
	SkillLimitLevel                            int8 `bns:"skill-limit-level;max:100;default:0" json:"skill-limit-level" xml:"skill-limit-level,attr"`
	SkillLimitLevelMax                         int8 `bns:"skill-limit-level-max;max:100;default:0" json:"skill-limit-level-max" xml:"skill-limit-level-max,attr"`
	SkillLimitMasteryLevel                     int8 `bns:"skill-limit-mastery-level;max:100;default:0" json:"skill-limit-mastery-level" xml:"skill-limit-mastery-level,attr"`
	SkillLimitMasteryLevelMax                  int8 `bns:"skill-limit-mastery-level-max;max:100;default:0" json:"skill-limit-mastery-level-max" xml:"skill-limit-mastery-level-max,attr"`
	SkillLimitJob                              models.JobSeq `bns:"skill-limit-job;max:0;default:job-none" json:"skill-limit-job" xml:"skill-limit-job,attr"`
	SkillLimitFaction                          string `bns:"skill-limit-faction;max:0" json:"skill-limit-faction" xml:"skill-limit-faction,attr"`
	SkillLimitFactionLevel                     int16 `bns:"skill-limit-faction-level;min:-32768;max:32767;default:0" json:"skill-limit-faction-level" xml:"skill-limit-faction-level,attr"`
	SkillLimitActivatedFaction                 string `bns:"skill-limit-activated-faction;max:0" json:"skill-limit-activated-faction" xml:"skill-limit-activated-faction,attr"`
	RechargeHeartType                          ItemGroceryRechargeHeartType `bns:"recharge-heart-type;max:0;default:none" json:"recharge-heart-type" xml:"recharge-heart-type,attr"`
	DisableVitalityZero                        bool `bns:"disable-vitality-zero;max:0;default:n" json:"disable-vitality-zero" xml:"disable-vitality-zero,attr"`
	DisableVitalityNoneZero                    bool `bns:"disable-vitality-none-zero;max:0;default:n" json:"disable-vitality-none-zero" xml:"disable-vitality-none-zero,attr"`
	SkillScorePoint                            int32 `bns:"skill-score-point;min:-2147483647;default:0" json:"skill-score-point" xml:"skill-score-point,attr"`
	SkillSkinAcquire                           string `bns:"skill-skin-acquire;max:0" json:"skill-skin-acquire" xml:"skill-skin-acquire,attr"`
	ResurrectEffect                            string `bns:"resurrect-effect;max:0" json:"resurrect-effect" xml:"resurrect-effect,attr"`
	BonusExp                                   int32 `bns:"bonus-exp;max:100000;default:0" json:"bonus-exp" xml:"bonus-exp,attr"`
	BonusMasteryExp                            int32 `bns:"bonus-mastery-exp;max:10000000;default:0" json:"bonus-mastery-exp" xml:"bonus-mastery-exp,attr"`
	BonusAccountExp                            int32 `bns:"bonus-account-exp;default:0" json:"bonus-account-exp" xml:"bonus-account-exp,attr"`
	BonusSealedDungeonExp                      int32 `bns:"bonus-sealed-dungeon-exp;default:0" json:"bonus-sealed-dungeon-exp" xml:"bonus-sealed-dungeon-exp,attr"`
	BonusSealedDungeonId                       string `bns:"bonus-sealed-dungeon-id;max:0" json:"bonus-sealed-dungeon-id" xml:"bonus-sealed-dungeon-id,attr"`
	EnergyMultiplePoint                        int32 `bns:"energy-multiple-point;default:0" json:"energy-multiple-point" xml:"energy-multiple-point,attr"`
	AdditionalMasteryStatPoint                 int16 `bns:"additional-mastery-stat-point;max:1000;default:0" json:"additional-mastery-stat-point" xml:"additional-mastery-stat-point,attr"`
	SkillBuildUpPoint                          int16 `bns:"skill-build-up-point;max:30000;default:0" json:"skill-build-up-point" xml:"skill-build-up-point,attr"`
	SoulBoostSeasonId                          int32 `bns:"soul-boost-season-id;min:-2147483647;default:0" json:"soul-boost-season-id" xml:"soul-boost-season-id,attr"`
	SoulBoostItemPoint                         int32 `bns:"soul-boost-item-point;min:1;max:10000000;default:1" json:"soul-boost-item-point" xml:"soul-boost-item-point,attr"`
	AcquireMoney                               int32 `bns:"acquire-money;min:-2147483647;default:0" json:"acquire-money" xml:"acquire-money,attr"`
	AcquireBlueStone                           int32 `bns:"acquire-blue-stone;min:-2147483647;default:0" json:"acquire-blue-stone" xml:"acquire-blue-stone,attr"`
	AcquireRedStone                            int32 `bns:"acquire-red-stone;min:-2147483647;default:0" json:"acquire-red-stone" xml:"acquire-red-stone,attr"`
	ConsumeBySkill                             bool `bns:"consume-by-skill;max:0;default:y" json:"consume-by-skill" xml:"consume-by-skill,attr"`
	RepairLevelMin                             int16 `bns:"repair-level-min;min:-32768;max:32767;default:0" json:"repair-level-min" xml:"repair-level-min,attr"`
	RepairLevelMax                             int16 `bns:"repair-level-max;min:-32768;max:32767;default:0" json:"repair-level-max" xml:"repair-level-max,attr"`
	RepairDuration                             string `bns:"repair-duration;min:-2147483647;default:0" json:"repair-duration" xml:"repair-duration,attr"`
	RepairGrade                                int8 `bns:"repair-grade;min:-128;max:127;default:0" json:"repair-grade" xml:"repair-grade,attr"`
	NecessaryCampfire                          bool `bns:"necessary-campfire;max:0;default:y" json:"necessary-campfire" xml:"necessary-campfire,attr"`
	ValidAttraction                            []string `bns:"valid-attraction;repeat:4;max:0" json:"valid-attraction" xml:"valid-attraction,attr"`
	ValidAttractionName                        string `bns:"valid-attraction-name;max:0" json:"valid-attraction-name" xml:"valid-attraction-name,attr"`
	UsableInCaveAndDungeonOnly                 bool `bns:"usable-in-cave-and-dungeon-only;max:0;default:n" json:"usable-in-cave-and-dungeon-only" xml:"usable-in-cave-and-dungeon-only,attr"`
	UsableInDuel                               bool `bns:"usable-in-duel;max:0;default:y" json:"usable-in-duel" xml:"usable-in-duel,attr"`
	DestZone                                   string `bns:"dest-zone;max:0" json:"dest-zone" xml:"dest-zone,attr"`
	ExpandWeaponGemSlotLevel                   []int8 `bns:"expand-weapon-gem-slot-level;repeat:2;min:3;max:6;default:3" json:"expand-weapon-gem-slot-level" xml:"expand-weapon-gem-slot-level,attr"`
	UnsealAcquireItem                          []string `bns:"unseal-acquire-item;repeat:20;max:0" json:"unseal-acquire-item" xml:"unseal-acquire-item,attr"`
	UnsealConsumeItem2                         []string `bns:"unseal-consume-item2;repeat:4;max:0" json:"unseal-consume-item2" xml:"unseal-consume-item2,attr"`
	UnsealConsumeItem2StackCount               []int16 `bns:"unseal-consume-item2-stack-count;repeat:4;max:1000;default:0" json:"unseal-consume-item2-stack-count" xml:"unseal-consume-item2-stack-count,attr"`
	UnsealResultPreviewItem                    string `bns:"unseal-result-preview-item;max:0" json:"unseal-result-preview-item" xml:"unseal-result-preview-item,attr"`
	TransformAddProbability                    int16 `bns:"transform-add-probability;max:1000;default:0" json:"transform-add-probability" xml:"transform-add-probability,attr"`
	TransformChangeGroup                       bool `bns:"transform-change-group;max:0;default:n" json:"transform-change-group" xml:"transform-change-group,attr"`
	AdditionalGrowthRecipeExpDiff              int32 `bns:"additional-growth-recipe-exp-diff;min:-2147483647;default:0" json:"additional-growth-recipe-exp-diff" xml:"additional-growth-recipe-exp-diff,attr"`
	AdditionalGrowthRecipeExpPercent           int32 `bns:"additional-growth-recipe-exp-percent;max:1000;default:0" json:"additional-growth-recipe-exp-percent" xml:"additional-growth-recipe-exp-percent,attr"`
	AdditionalAwakeningProbability             int8 `bns:"additional-awakening-probability;max:100;default:0" json:"additional-awakening-probability" xml:"additional-awakening-probability,attr"`
	RandomboxPreview                           string `bns:"randombox-preview;max:0" json:"randombox-preview" xml:"randombox-preview,attr"`
	MessageRange                               ItemGroceryMessageRange `bns:"message-range;max:0;default:none" json:"message-range" xml:"message-range,attr"`
	PetFoodRecovery                            string `bns:"pet-food-recovery;max:0" json:"pet-food-recovery" xml:"pet-food-recovery,attr"`
	ExceptionalUsableAttraction                string `bns:"exceptional-usable-attraction;max:0" json:"exceptional-usable-attraction" xml:"exceptional-usable-attraction,attr"`
	ItemUsableGroup                            string `bns:"item-usable-group;max:0" json:"item-usable-group" xml:"item-usable-group,attr"`
	RequiredCompletionQuest                    string `bns:"required-completion-quest;max:0" json:"required-completion-quest" xml:"required-completion-quest,attr"`
	SkillBookAchievementBlademaster            string `bns:"skill-book-achievement-blademaster;max:0" json:"skill-book-achievement-blademaster" xml:"skill-book-achievement-blademaster,attr"`
	SkillBookAchievementKungfufighter          string `bns:"skill-book-achievement-kungfufighter;max:0" json:"skill-book-achievement-kungfufighter" xml:"skill-book-achievement-kungfufighter,attr"`
	SkillBookAchievementForcemaster            string `bns:"skill-book-achievement-forcemaster;max:0" json:"skill-book-achievement-forcemaster" xml:"skill-book-achievement-forcemaster,attr"`
	SkillBookAchievementShooter                string `bns:"skill-book-achievement-shooter;max:0" json:"skill-book-achievement-shooter" xml:"skill-book-achievement-shooter,attr"`
	SkillBookAchievementDestroyer              string `bns:"skill-book-achievement-destroyer;max:0" json:"skill-book-achievement-destroyer" xml:"skill-book-achievement-destroyer,attr"`
	SkillBookAchievementSummoner               string `bns:"skill-book-achievement-summoner;max:0" json:"skill-book-achievement-summoner" xml:"skill-book-achievement-summoner,attr"`
	SkillBookAchievementAssassin               string `bns:"skill-book-achievement-assassin;max:0" json:"skill-book-achievement-assassin" xml:"skill-book-achievement-assassin,attr"`
	SkillBookAchievementSwordmaster            string `bns:"skill-book-achievement-swordmaster;max:0" json:"skill-book-achievement-swordmaster" xml:"skill-book-achievement-swordmaster,attr"`
	SkillBookAchievementWarlock                string `bns:"skill-book-achievement-warlock;max:0" json:"skill-book-achievement-warlock" xml:"skill-book-achievement-warlock,attr"`
	SkillBookAchievementSoulfighter            string `bns:"skill-book-achievement-soulfighter;max:0" json:"skill-book-achievement-soulfighter" xml:"skill-book-achievement-soulfighter,attr"`
	SkillBookAchievementWarrior                string `bns:"skill-book-achievement-warrior;max:0" json:"skill-book-achievement-warrior" xml:"skill-book-achievement-warrior,attr"`
	SkillBookAchievementArcher                 string `bns:"skill-book-achievement-archer;max:0" json:"skill-book-achievement-archer" xml:"skill-book-achievement-archer,attr"`
	SkillBookAchievementSpearMaster            string `bns:"skill-book-achievement-spear-master;max:0" json:"skill-book-achievement-spear-master" xml:"skill-book-achievement-spear-master,attr"`
	SkillBookAchievementThunderer              string `bns:"skill-book-achievement-thunderer;max:0" json:"skill-book-achievement-thunderer" xml:"skill-book-achievement-thunderer,attr"`
	SkillBookAchievementDualBlader             string `bns:"skill-book-achievement-dual-blader;max:0" json:"skill-book-achievement-dual-blader" xml:"skill-book-achievement-dual-blader,attr"`
	SkillBookAchievementBard                   string `bns:"skill-book-achievement-bard;max:0" json:"skill-book-achievement-bard" xml:"skill-book-achievement-bard,attr"`
	FishingPaste                               string `bns:"fishing-paste;max:0" json:"fishing-paste" xml:"fishing-paste,attr"`
	SecretTreasureId                           int16 `bns:"secret-treasure-id;min:-32768;max:32767;default:0" json:"secret-treasure-id" xml:"secret-treasure-id,attr"`
	BadgeGearScore                             int32 `bns:"badge-gear-score;min:-2147483647;default:0" json:"badge-gear-score" xml:"badge-gear-score,attr"`
	BadgeSynthesisScore                        int32 `bns:"badge-synthesis-score;min:-2147483647;default:0" json:"badge-synthesis-score" xml:"badge-synthesis-score,attr"`
	SlateScroll                                string `bns:"slate-scroll;max:0" json:"slate-scroll" xml:"slate-scroll,attr"`
	FusionTargetCategory                       ItemGroceryFusionTargetCategory `bns:"fusion-target-category;max:0;default:none" json:"fusion-target-category" xml:"fusion-target-category,attr"`
	FusionScoreFactor                          int16 `bns:"fusion-score-factor;max:10000;default:0" json:"fusion-score-factor" xml:"fusion-score-factor,attr"`
	GroceryEffectType                          ItemGroceryGroceryEffectType `bns:"grocery-effect-type;max:0;default:etc" json:"grocery-effect-type" xml:"grocery-effect-type,attr"`
	GroceryEffectLevel                         int16 `bns:"grocery-effect-level;max:1000;default:0" json:"grocery-effect-level" xml:"grocery-effect-level,attr"`
	Card                                       string `bns:"card;max:0" json:"card" xml:"card,attr"`
	UseFailCasterFlag                          ItemGroceryUseFailCasterFlag `bns:"use-fail-caster-flag;max:0;default:none" json:"use-fail-caster-flag" xml:"use-fail-caster-flag,attr"`
	GlyphReward                                string `bns:"glyph-reward;max:0" json:"glyph-reward" xml:"glyph-reward,attr"`
	GlyphRewardFixed                           string `bns:"glyph-reward-fixed;max:0" json:"glyph-reward-fixed" xml:"glyph-reward-fixed,attr"`
	GroceryBatchType                           ItemGroceryGroceryBatchType `bns:"grocery-batch-type;max:0;default:none" json:"grocery-batch-type" xml:"grocery-batch-type,attr"`
	RelicSymbol                                string `bns:"relic-symbol;max:0" json:"relic-symbol" xml:"relic-symbol,attr"`
	RelicImage                                 models.Icon `bns:"relic-image;max:32767" json:"relic-image" xml:"relic-image,attr"`
	RelicMainOption                            string `bns:"relic-main-option;max:0" json:"relic-main-option" xml:"relic-main-option,attr"`
	RelicSubOption                             string `bns:"relic-sub-option;max:0" json:"relic-sub-option" xml:"relic-sub-option,attr"`
	RelicBonus1Option                          string `bns:"relic-bonus-1-option;max:0" json:"relic-bonus-1-option" xml:"relic-bonus-1-option,attr"`
	RelicBonus2Option                          string `bns:"relic-bonus-2-option;max:0" json:"relic-bonus-2-option" xml:"relic-bonus-2-option,attr"`
	RelicSynthesisScore                        int32 `bns:"relic-synthesis-score;min:-2147483647;max:5000;default:0" json:"relic-synthesis-score" xml:"relic-synthesis-score,attr"`
	RelicSetItem                               string `bns:"relic-set-item;max:0" json:"relic-set-item" xml:"relic-set-item,attr"`
	RelicEnhanceCost                           string `bns:"relic-enhance-cost;max:0" json:"relic-enhance-cost" xml:"relic-enhance-cost,attr"`
	RelicEnhanceMaxCount                       int8 `bns:"relic-enhance-max-count;max:10;default:0" json:"relic-enhance-max-count" xml:"relic-enhance-max-count,attr"`
	CharacterMembership                        string `bns:"character-membership;max:0" json:"character-membership" xml:"character-membership,attr"`
	CharacterMembershipDuration                int32 `bns:"character-membership-duration;max:94608000;default:0" json:"character-membership-duration" xml:"character-membership-duration,attr"`
	BlueVirtualCurrencyAdditionalQuota         int32 `bns:"blue-virtual-currency-additional-quota;default:0" json:"blue-virtual-currency-additional-quota" xml:"blue-virtual-currency-additional-quota,attr"`
	LockType                                   int16 `bns:"lock-type;max:32767;default:0" json:"lock-type" xml:"lock-type,attr"`
	LockIndex                                  int16 `bns:"lock-index;max:32767;default:0" json:"lock-index" xml:"lock-index,attr"`
	SkillTrainByItemForTransmit                string `bns:"skill-train-by-item-for-transmit;max:0" json:"skill-train-by-item-for-transmit" xml:"skill-train-by-item-for-transmit,attr"`
	DecomposeRandomBoxReplacedByDecomposeItem  string `bns:"decompose-random-box-replaced-by-decompose-item;max:0" json:"decompose-random-box-replaced-by-decompose-item" xml:"decompose-random-box-replaced-by-decompose-item,attr"`
}

// ItemGroceryGroceryType 枚举类型定义
type ItemGroceryGroceryType string

const (
	ItemGroceryGroceryType_OTHER ItemGroceryGroceryType = "other"
	ItemGroceryGroceryType_REPAIR ItemGroceryGroceryType = "repair"
	ItemGroceryGroceryType_SEAL ItemGroceryGroceryType = "seal"
	ItemGroceryGroceryType_RANDOM_BOX ItemGroceryGroceryType = "random-box"
	ItemGroceryGroceryType_CAVE_ESCAPE ItemGroceryGroceryType = "cave-escape"
	ItemGroceryGroceryType_KEY ItemGroceryGroceryType = "key"
	ItemGroceryGroceryType_WEAPON_GEM_SLOT_EXPANDER ItemGroceryGroceryType = "weapon-gem-slot-expander"
	ItemGroceryGroceryType_SEALED ItemGroceryGroceryType = "sealed"
	ItemGroceryGroceryType_WEAPON_GEM_SLOT_ADDER ItemGroceryGroceryType = "weapon-gem-slot-adder"
	ItemGroceryGroceryType_MESSENGER ItemGroceryGroceryType = "messenger"
	ItemGroceryGroceryType_BASE_CAMP_WARP ItemGroceryGroceryType = "base-camp-warp"
	ItemGroceryGroceryType_PET_FOOD ItemGroceryGroceryType = "pet-food"
	ItemGroceryGroceryType_RESET_DUNGEON ItemGroceryGroceryType = "reset-dungeon"
	ItemGroceryGroceryType_SKILL_BOOK ItemGroceryGroceryType = "skill-book"
	ItemGroceryGroceryType_FISHING_PASTE ItemGroceryGroceryType = "fishing-paste"
	ItemGroceryGroceryType_BADGE ItemGroceryGroceryType = "badge"
	ItemGroceryGroceryType_SCROLL ItemGroceryGroceryType = "scroll"
	ItemGroceryGroceryType_FUSION_SUBITEM ItemGroceryGroceryType = "fusion-subitem"
	ItemGroceryGroceryType_CARD ItemGroceryGroceryType = "card"
	ItemGroceryGroceryType_RELIC ItemGroceryGroceryType = "relic"
	ItemGroceryGroceryType_RELIC_MATERIAL ItemGroceryGroceryType = "relic-material"
	ItemGroceryGroceryType_STAR_STONE ItemGroceryGroceryType = "star-stone"
	ItemGroceryGroceryType_VOUCHER ItemGroceryGroceryType = "voucher"
	ItemGroceryGroceryType_CAPITAL_TELEPORT ItemGroceryGroceryType = "capital-teleport"
	ItemGroceryGroceryType_SKILL_TRAIN_BY_ITEM_EXTRACT ItemGroceryGroceryType = "skill-train-by-item-extract"
	ItemGroceryGroceryType_SHUFFLE_GLYPH_COST_TICKET ItemGroceryGroceryType = "shuffle-glyph-cost-ticket"
	ItemGroceryGroceryType_SHUFFLE_WORLDACCOUNTCARD_COST_TICKET ItemGroceryGroceryType = "shuffle-worldaccountcard-cost-ticket"
)

func (t *ItemGroceryGroceryType) UnmarshalText(text []byte) error {
	*t = ItemGroceryGroceryType(string(text))
	return nil
}


// ItemGroceryRechargeHeartType 枚举类型定义
type ItemGroceryRechargeHeartType string

const (
	ItemGroceryRechargeHeartType_NONE ItemGroceryRechargeHeartType = "none"
	ItemGroceryRechargeHeartType_INSTANT_HEART ItemGroceryRechargeHeartType = "instant-heart"
	ItemGroceryRechargeHeartType_HEART ItemGroceryRechargeHeartType = "heart"
)

func (t *ItemGroceryRechargeHeartType) UnmarshalText(text []byte) error {
	*t = ItemGroceryRechargeHeartType(string(text))
	return nil
}


// ItemGroceryMessageRange 枚举类型定义
type ItemGroceryMessageRange string

const (
	ItemGroceryMessageRange_NONE ItemGroceryMessageRange = "none"
	ItemGroceryMessageRange_DISTRICT ItemGroceryMessageRange = "district"
	ItemGroceryMessageRange_ALL ItemGroceryMessageRange = "all"
)

func (t *ItemGroceryMessageRange) UnmarshalText(text []byte) error {
	*t = ItemGroceryMessageRange(string(text))
	return nil
}


// ItemGroceryFusionTargetCategory 枚举类型定义
type ItemGroceryFusionTargetCategory string

const (
	ItemGroceryFusionTargetCategory_NONE ItemGroceryFusionTargetCategory = "none"
	ItemGroceryFusionTargetCategory_ALL ItemGroceryFusionTargetCategory = "all"
	ItemGroceryFusionTargetCategory_DRESS ItemGroceryFusionTargetCategory = "dress"
	ItemGroceryFusionTargetCategory_SUMMONED_PET_DRESS ItemGroceryFusionTargetCategory = "summoned-pet-dress"
	ItemGroceryFusionTargetCategory_EQUIP_GEM ItemGroceryFusionTargetCategory = "equip-gem"
	ItemGroceryFusionTargetCategory_WEAPON_GEM ItemGroceryFusionTargetCategory = "weapon-gem"
	ItemGroceryFusionTargetCategory_WEAPON ItemGroceryFusionTargetCategory = "weapon"
	ItemGroceryFusionTargetCategory_ACCESSORY ItemGroceryFusionTargetCategory = "accessory"
	ItemGroceryFusionTargetCategory_SOUL ItemGroceryFusionTargetCategory = "soul"
	ItemGroceryFusionTargetCategory_SOUL_2 ItemGroceryFusionTargetCategory = "soul-2"
	ItemGroceryFusionTargetCategory_NOVA ItemGroceryFusionTargetCategory = "nova"
	ItemGroceryFusionTargetCategory_PET ItemGroceryFusionTargetCategory = "pet"
	ItemGroceryFusionTargetCategory_CORUNDUM ItemGroceryFusionTargetCategory = "corundum"
)

func (t *ItemGroceryFusionTargetCategory) UnmarshalText(text []byte) error {
	*t = ItemGroceryFusionTargetCategory(string(text))
	return nil
}


// ItemGroceryGroceryEffectType 枚举类型定义
type ItemGroceryGroceryEffectType string

const (
	ItemGroceryGroceryEffectType_HEAL_POTION ItemGroceryGroceryEffectType = "heal-potion"
	ItemGroceryGroceryEffectType_SP_POTION ItemGroceryGroceryEffectType = "sp-potion"
	ItemGroceryGroceryEffectType_BUFF_ITEM_01 ItemGroceryGroceryEffectType = "buff-item-01"
	ItemGroceryGroceryEffectType_BUFF_ITEM_02 ItemGroceryGroceryEffectType = "buff-item-02"
	ItemGroceryGroceryEffectType_BUFF_ITEM_03 ItemGroceryGroceryEffectType = "buff-item-03"
	ItemGroceryGroceryEffectType_BUFF_ITEM_04 ItemGroceryGroceryEffectType = "buff-item-04"
	ItemGroceryGroceryEffectType_BUFF_ITEM_05 ItemGroceryGroceryEffectType = "buff-item-05"
	ItemGroceryGroceryEffectType_BUFF_ITEM_06 ItemGroceryGroceryEffectType = "buff-item-06"
	ItemGroceryGroceryEffectType_BUFF_ITEM_07 ItemGroceryGroceryEffectType = "buff-item-07"
	ItemGroceryGroceryEffectType_BUFF_ITEM_08 ItemGroceryGroceryEffectType = "buff-item-08"
	ItemGroceryGroceryEffectType_BUFF_ITEM_09 ItemGroceryGroceryEffectType = "buff-item-09"
	ItemGroceryGroceryEffectType_BUFF_ITEM_10 ItemGroceryGroceryEffectType = "buff-item-10"
	ItemGroceryGroceryEffectType_BUFF_ITEM_11 ItemGroceryGroceryEffectType = "buff-item-11"
	ItemGroceryGroceryEffectType_BUFF_ITEM_12 ItemGroceryGroceryEffectType = "buff-item-12"
	ItemGroceryGroceryEffectType_BUFF_ITEM_13 ItemGroceryGroceryEffectType = "buff-item-13"
	ItemGroceryGroceryEffectType_BUFF_ITEM_14 ItemGroceryGroceryEffectType = "buff-item-14"
	ItemGroceryGroceryEffectType_BUFF_ITEM_15 ItemGroceryGroceryEffectType = "buff-item-15"
	ItemGroceryGroceryEffectType_BUFF_ITEM_16 ItemGroceryGroceryEffectType = "buff-item-16"
	ItemGroceryGroceryEffectType_BUFF_ITEM_17 ItemGroceryGroceryEffectType = "buff-item-17"
	ItemGroceryGroceryEffectType_BUFF_ITEM_18 ItemGroceryGroceryEffectType = "buff-item-18"
	ItemGroceryGroceryEffectType_BUFF_ITEM_19 ItemGroceryGroceryEffectType = "buff-item-19"
	ItemGroceryGroceryEffectType_BUFF_ITEM_20 ItemGroceryGroceryEffectType = "buff-item-20"
	ItemGroceryGroceryEffectType_ETC ItemGroceryGroceryEffectType = "etc"
)

func (t *ItemGroceryGroceryEffectType) UnmarshalText(text []byte) error {
	*t = ItemGroceryGroceryEffectType(string(text))
	return nil
}


// ItemGroceryUseFailCasterFlag 枚举类型定义
type ItemGroceryUseFailCasterFlag string

const (
	ItemGroceryUseFailCasterFlag_NONE ItemGroceryUseFailCasterFlag = "none"
	ItemGroceryUseFailCasterFlag_STUN ItemGroceryUseFailCasterFlag = "stun"
	ItemGroceryUseFailCasterFlag_AIRDASH ItemGroceryUseFailCasterFlag = "airdash"
	ItemGroceryUseFailCasterFlag_KNOCKBACK ItemGroceryUseFailCasterFlag = "knockback"
	ItemGroceryUseFailCasterFlag_BIND_PHANTOM ItemGroceryUseFailCasterFlag = "bind-phantom"
	ItemGroceryUseFailCasterFlag_LINK ItemGroceryUseFailCasterFlag = "link"
	ItemGroceryUseFailCasterFlag_DETECTION ItemGroceryUseFailCasterFlag = "detection"
	ItemGroceryUseFailCasterFlag_INTERNAL_INJURY ItemGroceryUseFailCasterFlag = "internal-injury"
	ItemGroceryUseFailCasterFlag_IMMEDIATELY_EXEC ItemGroceryUseFailCasterFlag = "immediately-exec"
	ItemGroceryUseFailCasterFlag_CONCENTRATION ItemGroceryUseFailCasterFlag = "concentration"
	ItemGroceryUseFailCasterFlag_INFINITY_SHOT ItemGroceryUseFailCasterFlag = "infinity-shot"
	ItemGroceryUseFailCasterFlag_DOWN ItemGroceryUseFailCasterFlag = "down"
	ItemGroceryUseFailCasterFlag_SWOON ItemGroceryUseFailCasterFlag = "swoon"
	ItemGroceryUseFailCasterFlag_DEFENCE ItemGroceryUseFailCasterFlag = "defence"
	ItemGroceryUseFailCasterFlag_KNEEL ItemGroceryUseFailCasterFlag = "kneel"
	ItemGroceryUseFailCasterFlag_PROVOCATION ItemGroceryUseFailCasterFlag = "provocation"
	ItemGroceryUseFailCasterFlag_MIDAIR_1 ItemGroceryUseFailCasterFlag = "midair-1"
	ItemGroceryUseFailCasterFlag_MIDAIR_2 ItemGroceryUseFailCasterFlag = "midair-2"
	ItemGroceryUseFailCasterFlag_MIDAIR_3 ItemGroceryUseFailCasterFlag = "midair-3"
	ItemGroceryUseFailCasterFlag_FROSTBITE ItemGroceryUseFailCasterFlag = "frostbite"
	ItemGroceryUseFailCasterFlag_MAGNETIC_SEAL ItemGroceryUseFailCasterFlag = "magnetic-seal"
	ItemGroceryUseFailCasterFlag_FAST_FREEZING ItemGroceryUseFailCasterFlag = "fast-freezing"
	ItemGroceryUseFailCasterFlag_RUPTURE ItemGroceryUseFailCasterFlag = "rupture"
	ItemGroceryUseFailCasterFlag_IMPREGNABILITY ItemGroceryUseFailCasterFlag = "impregnability"
	ItemGroceryUseFailCasterFlag_PRICKBLOOD ItemGroceryUseFailCasterFlag = "prickblood"
	ItemGroceryUseFailCasterFlag_WILDFIRE_1 ItemGroceryUseFailCasterFlag = "wildfire-1"
	ItemGroceryUseFailCasterFlag_WILDFIRE_2 ItemGroceryUseFailCasterFlag = "wildfire-2"
	ItemGroceryUseFailCasterFlag_WILDFIRE_3 ItemGroceryUseFailCasterFlag = "wildfire-3"
	ItemGroceryUseFailCasterFlag_HIDE ItemGroceryUseFailCasterFlag = "hide"
	ItemGroceryUseFailCasterFlag_BURROW ItemGroceryUseFailCasterFlag = "burrow"
	ItemGroceryUseFailCasterFlag_SMOKESCREEN ItemGroceryUseFailCasterFlag = "smokescreen"
	ItemGroceryUseFailCasterFlag_EMBERS ItemGroceryUseFailCasterFlag = "embers"
	ItemGroceryUseFailCasterFlag_POISON ItemGroceryUseFailCasterFlag = "poison"
	ItemGroceryUseFailCasterFlag_APPLIED_POISON ItemGroceryUseFailCasterFlag = "applied-poison"
	ItemGroceryUseFailCasterFlag_SPIDER_WEB ItemGroceryUseFailCasterFlag = "spider-web"
	ItemGroceryUseFailCasterFlag_TIME_BOMB ItemGroceryUseFailCasterFlag = "time-bomb"
	ItemGroceryUseFailCasterFlag_DEFENCE_BLOCK ItemGroceryUseFailCasterFlag = "defence-block"
	ItemGroceryUseFailCasterFlag_DASH_BLOCK ItemGroceryUseFailCasterFlag = "dash-block"
	ItemGroceryUseFailCasterFlag_DEXTERITY ItemGroceryUseFailCasterFlag = "dexterity"
	ItemGroceryUseFailCasterFlag_SOULBLADE_1 ItemGroceryUseFailCasterFlag = "soulblade-1"
	ItemGroceryUseFailCasterFlag_SOULBLADE_2 ItemGroceryUseFailCasterFlag = "soulblade-2"
	ItemGroceryUseFailCasterFlag_SOULBLADE_3 ItemGroceryUseFailCasterFlag = "soulblade-3"
	ItemGroceryUseFailCasterFlag_JOINT ItemGroceryUseFailCasterFlag = "joint"
	ItemGroceryUseFailCasterFlag_FLYDRAGON ItemGroceryUseFailCasterFlag = "flydragon"
	ItemGroceryUseFailCasterFlag_LANDDRAGON ItemGroceryUseFailCasterFlag = "landdragon"
	ItemGroceryUseFailCasterFlag_SILVERWEB_1 ItemGroceryUseFailCasterFlag = "silverweb-1"
	ItemGroceryUseFailCasterFlag_SILVERWEB_2 ItemGroceryUseFailCasterFlag = "silverweb-2"
	ItemGroceryUseFailCasterFlag_JUSTGUARD ItemGroceryUseFailCasterFlag = "justguard"
	ItemGroceryUseFailCasterFlag_FORCE_FLAG_1 ItemGroceryUseFailCasterFlag = "force-flag-1"
	ItemGroceryUseFailCasterFlag_FORCE_FLAG_2 ItemGroceryUseFailCasterFlag = "force-flag-2"
	ItemGroceryUseFailCasterFlag_FORCE_FLAG_3 ItemGroceryUseFailCasterFlag = "force-flag-3"
	ItemGroceryUseFailCasterFlag_CATCHSHIELD ItemGroceryUseFailCasterFlag = "catchshield"
	ItemGroceryUseFailCasterFlag_POUNDSHORT ItemGroceryUseFailCasterFlag = "poundshort"
	ItemGroceryUseFailCasterFlag_AXECHOPSHORT ItemGroceryUseFailCasterFlag = "axechopshort"
	ItemGroceryUseFailCasterFlag_SWINGSTRIKESHORT ItemGroceryUseFailCasterFlag = "swingstrikeshort"
	ItemGroceryUseFailCasterFlag_CHILBLAIN ItemGroceryUseFailCasterFlag = "chilblain"
	ItemGroceryUseFailCasterFlag_FRONTDOWN ItemGroceryUseFailCasterFlag = "frontdown"
	ItemGroceryUseFailCasterFlag_BLEEDING ItemGroceryUseFailCasterFlag = "bleeding"
	ItemGroceryUseFailCasterFlag_NPC_STATE_1 ItemGroceryUseFailCasterFlag = "npc-state-1"
	ItemGroceryUseFailCasterFlag_NPC_STATE_2 ItemGroceryUseFailCasterFlag = "npc-state-2"
	ItemGroceryUseFailCasterFlag_NPC_STATE_3 ItemGroceryUseFailCasterFlag = "npc-state-3"
	ItemGroceryUseFailCasterFlag_NPC_STATE_4 ItemGroceryUseFailCasterFlag = "npc-state-4"
	ItemGroceryUseFailCasterFlag_NPC_STATE_5 ItemGroceryUseFailCasterFlag = "npc-state-5"
	ItemGroceryUseFailCasterFlag_NPC_STATE_6 ItemGroceryUseFailCasterFlag = "npc-state-6"
	ItemGroceryUseFailCasterFlag_NPC_STATE_7 ItemGroceryUseFailCasterFlag = "npc-state-7"
	ItemGroceryUseFailCasterFlag_NPC_STATE_8 ItemGroceryUseFailCasterFlag = "npc-state-8"
	ItemGroceryUseFailCasterFlag_HARDWALL_BREAK ItemGroceryUseFailCasterFlag = "hardwall-break"
	ItemGroceryUseFailCasterFlag_REACT_LINK ItemGroceryUseFailCasterFlag = "react-link"
	ItemGroceryUseFailCasterFlag_COUNTER ItemGroceryUseFailCasterFlag = "counter"
	ItemGroceryUseFailCasterFlag_SHADOW ItemGroceryUseFailCasterFlag = "Shadow"
	ItemGroceryUseFailCasterFlag_SHURIKEN ItemGroceryUseFailCasterFlag = "Shuriken"
	ItemGroceryUseFailCasterFlag_INSTANTKICK ItemGroceryUseFailCasterFlag = "Instantkick"
	ItemGroceryUseFailCasterFlag_HYPERKICK ItemGroceryUseFailCasterFlag = "Hyperkick"
	ItemGroceryUseFailCasterFlag_SAVER ItemGroceryUseFailCasterFlag = "Saver"
	ItemGroceryUseFailCasterFlag_HEARTSTAB ItemGroceryUseFailCasterFlag = "HeartStab"
	ItemGroceryUseFailCasterFlag_LEAFDODGE ItemGroceryUseFailCasterFlag = "LeafDodge"
	ItemGroceryUseFailCasterFlag_DRAGONKICK ItemGroceryUseFailCasterFlag = "DragonKick"
	ItemGroceryUseFailCasterFlag_BURSTBLOW ItemGroceryUseFailCasterFlag = "BurstBlow"
	ItemGroceryUseFailCasterFlag_BLOOD ItemGroceryUseFailCasterFlag = "Blood"
	ItemGroceryUseFailCasterFlag_BLOODFULLSTACK ItemGroceryUseFailCasterFlag = "BloodFullStack"
	ItemGroceryUseFailCasterFlag_POISON2 ItemGroceryUseFailCasterFlag = "Poison2"
	ItemGroceryUseFailCasterFlag_POISON2FULLSTACK ItemGroceryUseFailCasterFlag = "Poison2FullStack"
	ItemGroceryUseFailCasterFlag_TANKINGDRAIN ItemGroceryUseFailCasterFlag = "TankingDrain"
	ItemGroceryUseFailCasterFlag_EMBERFULLSTACK ItemGroceryUseFailCasterFlag = "EmberFullStack"
	ItemGroceryUseFailCasterFlag_POISONFULLSTACK ItemGroceryUseFailCasterFlag = "PoisonFullStack"
	ItemGroceryUseFailCasterFlag_FIREBIT ItemGroceryUseFailCasterFlag = "FireBit"
	ItemGroceryUseFailCasterFlag_FIREBITFULLSTACK ItemGroceryUseFailCasterFlag = "FireBitFullStack"
	ItemGroceryUseFailCasterFlag_ICEBIT ItemGroceryUseFailCasterFlag = "IceBit"
	ItemGroceryUseFailCasterFlag_HOLE ItemGroceryUseFailCasterFlag = "Hole"
	ItemGroceryUseFailCasterFlag_HOLEFULLSTACK ItemGroceryUseFailCasterFlag = "HoleFullStack"
	ItemGroceryUseFailCasterFlag_BUBBLE ItemGroceryUseFailCasterFlag = "Bubble"
	ItemGroceryUseFailCasterFlag_SWALLOW ItemGroceryUseFailCasterFlag = "Swallow"
	ItemGroceryUseFailCasterFlag_FIREBIT2 ItemGroceryUseFailCasterFlag = "FireBit2"
	ItemGroceryUseFailCasterFlag_ICEBIT2 ItemGroceryUseFailCasterFlag = "IceBit2"
	ItemGroceryUseFailCasterFlag_ICEBITFULLSTACK ItemGroceryUseFailCasterFlag = "IceBitFullStack"
	ItemGroceryUseFailCasterFlag_FIREWALL1 ItemGroceryUseFailCasterFlag = "FireWall1"
	ItemGroceryUseFailCasterFlag_FIREWALL2 ItemGroceryUseFailCasterFlag = "FireWall2"
	ItemGroceryUseFailCasterFlag_FIREWALL3 ItemGroceryUseFailCasterFlag = "FireWall3"
	ItemGroceryUseFailCasterFlag_FIREWALL4 ItemGroceryUseFailCasterFlag = "FireWall4"
	ItemGroceryUseFailCasterFlag_HIGHKICK ItemGroceryUseFailCasterFlag = "HighKick"
	ItemGroceryUseFailCasterFlag_ABDOMEN ItemGroceryUseFailCasterFlag = "Abdomen"
	ItemGroceryUseFailCasterFlag_SHORTBURST ItemGroceryUseFailCasterFlag = "ShortBurst"
	ItemGroceryUseFailCasterFlag_MARTIALFULLHIT ItemGroceryUseFailCasterFlag = "MartialFullHit"
	ItemGroceryUseFailCasterFlag_SMASH ItemGroceryUseFailCasterFlag = "Smash"
	ItemGroceryUseFailCasterFlag_HOLE1 ItemGroceryUseFailCasterFlag = "Hole1"
	ItemGroceryUseFailCasterFlag_HOLE2 ItemGroceryUseFailCasterFlag = "Hole2"
	ItemGroceryUseFailCasterFlag_HOLE3 ItemGroceryUseFailCasterFlag = "Hole3"
	ItemGroceryUseFailCasterFlag_TARGETHOLE1 ItemGroceryUseFailCasterFlag = "TargetHole1"
	ItemGroceryUseFailCasterFlag_TARGETHOLE2 ItemGroceryUseFailCasterFlag = "TargetHole2"
	ItemGroceryUseFailCasterFlag_TARGETHOLE3 ItemGroceryUseFailCasterFlag = "TargetHole3"
	ItemGroceryUseFailCasterFlag_HORNET ItemGroceryUseFailCasterFlag = "Hornet"
	ItemGroceryUseFailCasterFlag_MORNINGGLORY ItemGroceryUseFailCasterFlag = "MorningGlory"
	ItemGroceryUseFailCasterFlag_CANNOT_RESURRECT ItemGroceryUseFailCasterFlag = "cannot-resurrect"
	ItemGroceryUseFailCasterFlag_ENABLE_GUILD_BATTLE_FIELD ItemGroceryUseFailCasterFlag = "enable-guild-battle-field"
	ItemGroceryUseFailCasterFlag_IMMUNE_LINK ItemGroceryUseFailCasterFlag = "Immune-link"
	ItemGroceryUseFailCasterFlag_GHOSTX0 ItemGroceryUseFailCasterFlag = "GhostX0"
	ItemGroceryUseFailCasterFlag_GHOSTX1 ItemGroceryUseFailCasterFlag = "GhostX1"
	ItemGroceryUseFailCasterFlag_GHOSTX2 ItemGroceryUseFailCasterFlag = "GhostX2"
	ItemGroceryUseFailCasterFlag_GHOSTX3 ItemGroceryUseFailCasterFlag = "GhostX3"
	ItemGroceryUseFailCasterFlag_THORNBUS ItemGroceryUseFailCasterFlag = "Thornbus"
	ItemGroceryUseFailCasterFlag_BLOODBURST ItemGroceryUseFailCasterFlag = "BloodBurst"
	ItemGroceryUseFailCasterFlag_ADVENTMARK1 ItemGroceryUseFailCasterFlag = "AdventMark1"
	ItemGroceryUseFailCasterFlag_ADVENTMARK2 ItemGroceryUseFailCasterFlag = "AdventMark2"
	ItemGroceryUseFailCasterFlag_HYPERMOVE ItemGroceryUseFailCasterFlag = "HyperMove"
	ItemGroceryUseFailCasterFlag_TALISMAN ItemGroceryUseFailCasterFlag = "Talisman"
	ItemGroceryUseFailCasterFlag_SPECTOR01 ItemGroceryUseFailCasterFlag = "Spector01"
	ItemGroceryUseFailCasterFlag_SPECTOR02 ItemGroceryUseFailCasterFlag = "Spector02"
	ItemGroceryUseFailCasterFlag_SPECTOR03 ItemGroceryUseFailCasterFlag = "Spector03"
	ItemGroceryUseFailCasterFlag_PHANTOMSOUL ItemGroceryUseFailCasterFlag = "Phantomsoul"
	ItemGroceryUseFailCasterFlag_BLUESKY ItemGroceryUseFailCasterFlag = "BlueSky"
	ItemGroceryUseFailCasterFlag_EGOAUTOPARRY ItemGroceryUseFailCasterFlag = "EgoAutoParry"
	ItemGroceryUseFailCasterFlag_PIERCE ItemGroceryUseFailCasterFlag = "Pierce"
	ItemGroceryUseFailCasterFlag_BURN ItemGroceryUseFailCasterFlag = "burn"
	ItemGroceryUseFailCasterFlag_ATTACKGLIDE ItemGroceryUseFailCasterFlag = "AttackGlide"
	ItemGroceryUseFailCasterFlag_SECONDGAUGESTOPPED ItemGroceryUseFailCasterFlag = "SecondGaugeStopped"
	ItemGroceryUseFailCasterFlag_BIGBOSSJUMP ItemGroceryUseFailCasterFlag = "BigBossJump"
	ItemGroceryUseFailCasterFlag_BIGBOSSSTATE_1 ItemGroceryUseFailCasterFlag = "BigBossState-1"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_1 ItemGroceryUseFailCasterFlag = "JobSkillFlag-1"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_2 ItemGroceryUseFailCasterFlag = "JobSkillFlag-2"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_3 ItemGroceryUseFailCasterFlag = "JobSkillFlag-3"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_4 ItemGroceryUseFailCasterFlag = "JobSkillFlag-4"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_5 ItemGroceryUseFailCasterFlag = "JobSkillFlag-5"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_6 ItemGroceryUseFailCasterFlag = "JobSkillFlag-6"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_7 ItemGroceryUseFailCasterFlag = "JobSkillFlag-7"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_8 ItemGroceryUseFailCasterFlag = "JobSkillFlag-8"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_9 ItemGroceryUseFailCasterFlag = "JobSkillFlag-9"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_10 ItemGroceryUseFailCasterFlag = "JobSkillFlag-10"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_11 ItemGroceryUseFailCasterFlag = "JobSkillFlag-11"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_12 ItemGroceryUseFailCasterFlag = "JobSkillFlag-12"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_13 ItemGroceryUseFailCasterFlag = "JobSkillFlag-13"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_14 ItemGroceryUseFailCasterFlag = "JobSkillFlag-14"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_15 ItemGroceryUseFailCasterFlag = "JobSkillFlag-15"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_16 ItemGroceryUseFailCasterFlag = "JobSkillFlag-16"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_17 ItemGroceryUseFailCasterFlag = "JobSkillFlag-17"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_18 ItemGroceryUseFailCasterFlag = "JobSkillFlag-18"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_19 ItemGroceryUseFailCasterFlag = "JobSkillFlag-19"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_20 ItemGroceryUseFailCasterFlag = "JobSkillFlag-20"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_21 ItemGroceryUseFailCasterFlag = "JobSkillFlag-21"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_22 ItemGroceryUseFailCasterFlag = "JobSkillFlag-22"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_23 ItemGroceryUseFailCasterFlag = "JobSkillFlag-23"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_24 ItemGroceryUseFailCasterFlag = "JobSkillFlag-24"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_25 ItemGroceryUseFailCasterFlag = "JobSkillFlag-25"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_26 ItemGroceryUseFailCasterFlag = "JobSkillFlag-26"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_27 ItemGroceryUseFailCasterFlag = "JobSkillFlag-27"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_28 ItemGroceryUseFailCasterFlag = "JobSkillFlag-28"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_29 ItemGroceryUseFailCasterFlag = "JobSkillFlag-29"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_30 ItemGroceryUseFailCasterFlag = "JobSkillFlag-30"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_31 ItemGroceryUseFailCasterFlag = "JobSkillFlag-31"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_32 ItemGroceryUseFailCasterFlag = "JobSkillFlag-32"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_33 ItemGroceryUseFailCasterFlag = "JobSkillFlag-33"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_34 ItemGroceryUseFailCasterFlag = "JobSkillFlag-34"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_35 ItemGroceryUseFailCasterFlag = "JobSkillFlag-35"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_36 ItemGroceryUseFailCasterFlag = "JobSkillFlag-36"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_37 ItemGroceryUseFailCasterFlag = "JobSkillFlag-37"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_38 ItemGroceryUseFailCasterFlag = "JobSkillFlag-38"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_39 ItemGroceryUseFailCasterFlag = "JobSkillFlag-39"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_40 ItemGroceryUseFailCasterFlag = "JobSkillFlag-40"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_41 ItemGroceryUseFailCasterFlag = "JobSkillFlag-41"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_42 ItemGroceryUseFailCasterFlag = "JobSkillFlag-42"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_43 ItemGroceryUseFailCasterFlag = "JobSkillFlag-43"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_44 ItemGroceryUseFailCasterFlag = "JobSkillFlag-44"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_45 ItemGroceryUseFailCasterFlag = "JobSkillFlag-45"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_46 ItemGroceryUseFailCasterFlag = "JobSkillFlag-46"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_47 ItemGroceryUseFailCasterFlag = "JobSkillFlag-47"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_48 ItemGroceryUseFailCasterFlag = "JobSkillFlag-48"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_49 ItemGroceryUseFailCasterFlag = "JobSkillFlag-49"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_50 ItemGroceryUseFailCasterFlag = "JobSkillFlag-50"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_51 ItemGroceryUseFailCasterFlag = "JobSkillFlag-51"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_52 ItemGroceryUseFailCasterFlag = "JobSkillFlag-52"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_53 ItemGroceryUseFailCasterFlag = "JobSkillFlag-53"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_54 ItemGroceryUseFailCasterFlag = "JobSkillFlag-54"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_55 ItemGroceryUseFailCasterFlag = "JobSkillFlag-55"
	ItemGroceryUseFailCasterFlag_JOBSKILLFLAG_56 ItemGroceryUseFailCasterFlag = "JobSkillFlag-56"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_1 ItemGroceryUseFailCasterFlag = "npc-skill-1"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_2 ItemGroceryUseFailCasterFlag = "npc-skill-2"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_3 ItemGroceryUseFailCasterFlag = "npc-skill-3"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_4 ItemGroceryUseFailCasterFlag = "npc-skill-4"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_5 ItemGroceryUseFailCasterFlag = "npc-skill-5"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_6 ItemGroceryUseFailCasterFlag = "npc-skill-6"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_7 ItemGroceryUseFailCasterFlag = "npc-skill-7"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_8 ItemGroceryUseFailCasterFlag = "npc-skill-8"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_9 ItemGroceryUseFailCasterFlag = "npc-skill-9"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_10 ItemGroceryUseFailCasterFlag = "npc-skill-10"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_11 ItemGroceryUseFailCasterFlag = "npc-skill-11"
	ItemGroceryUseFailCasterFlag_NPC_SKILL_12 ItemGroceryUseFailCasterFlag = "npc-skill-12"
	ItemGroceryUseFailCasterFlag_STUN_MISS ItemGroceryUseFailCasterFlag = "stun-miss"
	ItemGroceryUseFailCasterFlag_DOWN_MISS ItemGroceryUseFailCasterFlag = "down-miss"
	ItemGroceryUseFailCasterFlag_STRUGGLE ItemGroceryUseFailCasterFlag = "Struggle"
	ItemGroceryUseFailCasterFlag_BOUTIQUEFREE ItemGroceryUseFailCasterFlag = "boutiquefree"
	ItemGroceryUseFailCasterFlag_TUMBLING_BLOCK ItemGroceryUseFailCasterFlag = "tumbling-block"
	ItemGroceryUseFailCasterFlag_PEACEAREA ItemGroceryUseFailCasterFlag = "PeaceArea"
	ItemGroceryUseFailCasterFlag_PERFECT_DODGED ItemGroceryUseFailCasterFlag = "perfect-dodged"
	ItemGroceryUseFailCasterFlag_KNEEL_MISS ItemGroceryUseFailCasterFlag = "kneel-miss"
	ItemGroceryUseFailCasterFlag_GLYPH_1 ItemGroceryUseFailCasterFlag = "glyph-1"
	ItemGroceryUseFailCasterFlag_GLYPH_2 ItemGroceryUseFailCasterFlag = "glyph-2"
	ItemGroceryUseFailCasterFlag_GLYPH_3 ItemGroceryUseFailCasterFlag = "glyph-3"
	ItemGroceryUseFailCasterFlag_GLYPH_4 ItemGroceryUseFailCasterFlag = "glyph-4"
	ItemGroceryUseFailCasterFlag_GLYPH_5 ItemGroceryUseFailCasterFlag = "glyph-5"
	ItemGroceryUseFailCasterFlag_GLYPH_6 ItemGroceryUseFailCasterFlag = "glyph-6"
	ItemGroceryUseFailCasterFlag_GLYPH_7 ItemGroceryUseFailCasterFlag = "glyph-7"
	ItemGroceryUseFailCasterFlag_GLYPH_8 ItemGroceryUseFailCasterFlag = "glyph-8"
	ItemGroceryUseFailCasterFlag_GLYPH_9 ItemGroceryUseFailCasterFlag = "glyph-9"
	ItemGroceryUseFailCasterFlag_GLYPH_10 ItemGroceryUseFailCasterFlag = "glyph-10"
	ItemGroceryUseFailCasterFlag_GLYPH_11 ItemGroceryUseFailCasterFlag = "glyph-11"
	ItemGroceryUseFailCasterFlag_GLYPH_12 ItemGroceryUseFailCasterFlag = "glyph-12"
	ItemGroceryUseFailCasterFlag_GLYPH_13 ItemGroceryUseFailCasterFlag = "glyph-13"
	ItemGroceryUseFailCasterFlag_GLYPH_14 ItemGroceryUseFailCasterFlag = "glyph-14"
	ItemGroceryUseFailCasterFlag_GLYPH_15 ItemGroceryUseFailCasterFlag = "glyph-15"
	ItemGroceryUseFailCasterFlag_GLYPH_16 ItemGroceryUseFailCasterFlag = "glyph-16"
	ItemGroceryUseFailCasterFlag_GLYPH_17 ItemGroceryUseFailCasterFlag = "glyph-17"
	ItemGroceryUseFailCasterFlag_GLYPH_18 ItemGroceryUseFailCasterFlag = "glyph-18"
	ItemGroceryUseFailCasterFlag_GLYPH_19 ItemGroceryUseFailCasterFlag = "glyph-19"
	ItemGroceryUseFailCasterFlag_GLYPH_20 ItemGroceryUseFailCasterFlag = "glyph-20"
	ItemGroceryUseFailCasterFlag_BREAK_1 ItemGroceryUseFailCasterFlag = "Break-1"
	ItemGroceryUseFailCasterFlag_BREAK_2 ItemGroceryUseFailCasterFlag = "Break-2"
	ItemGroceryUseFailCasterFlag_BREAK_3 ItemGroceryUseFailCasterFlag = "Break-3"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_1 ItemGroceryUseFailCasterFlag = "condition-event-1"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_2 ItemGroceryUseFailCasterFlag = "condition-event-2"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_3 ItemGroceryUseFailCasterFlag = "condition-event-3"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_4 ItemGroceryUseFailCasterFlag = "condition-event-4"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_5 ItemGroceryUseFailCasterFlag = "condition-event-5"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_6 ItemGroceryUseFailCasterFlag = "condition-event-6"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_7 ItemGroceryUseFailCasterFlag = "condition-event-7"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_8 ItemGroceryUseFailCasterFlag = "condition-event-8"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_9 ItemGroceryUseFailCasterFlag = "condition-event-9"
	ItemGroceryUseFailCasterFlag_CONDITION_EVENT_10 ItemGroceryUseFailCasterFlag = "condition-event-10"
	ItemGroceryUseFailCasterFlag_LINKED ItemGroceryUseFailCasterFlag = "linked"
)

func (t *ItemGroceryUseFailCasterFlag) UnmarshalText(text []byte) error {
	*t = ItemGroceryUseFailCasterFlag(string(text))
	return nil
}


// ItemGroceryGroceryBatchType 枚举类型定义
type ItemGroceryGroceryBatchType string

const (
	ItemGroceryGroceryBatchType_NONE ItemGroceryGroceryBatchType = "none"
	ItemGroceryGroceryBatchType_GLYPH ItemGroceryGroceryBatchType = "glyph"
	ItemGroceryGroceryBatchType_SOUL_BOOST ItemGroceryGroceryBatchType = "soul-boost"
	ItemGroceryGroceryBatchType_BONUS_EXP ItemGroceryGroceryBatchType = "bonus-exp"
	ItemGroceryGroceryBatchType_BONUS_MASTERY_EXP ItemGroceryGroceryBatchType = "bonus-mastery-exp"
	ItemGroceryGroceryBatchType_BONUS_ACCOUNT_EXP ItemGroceryGroceryBatchType = "bonus-account-exp"
	ItemGroceryGroceryBatchType_BONUS_SEALED_DUNGEON_EXP ItemGroceryGroceryBatchType = "bonus-sealed-dungeon-exp"
	ItemGroceryGroceryBatchType_VOUCHER_MONEY ItemGroceryGroceryBatchType = "voucher-money"
	ItemGroceryGroceryBatchType_VOUCHER_VIRTUAL_CURRENCY ItemGroceryGroceryBatchType = "voucher-virtual-currency"
)

func (t *ItemGroceryGroceryBatchType) UnmarshalText(text []byte) error {
	*t = ItemGroceryGroceryBatchType(string(text))
	return nil
}


// ItemGem 子结构
type ItemGem struct {
	GemType                                     ItemGemGemType `bns:"gem-type;required:true;max:0" json:"gem-type" xml:"gem-type,attr"`
	WeaponGemType                               ItemGemWeaponGemType `bns:"weapon-gem-type;required:true;max:0" json:"weapon-gem-type" xml:"weapon-gem-type,attr"`
	WeaponGemLevel                              int16 `bns:"weapon-gem-level;min:-32768;max:32767;default:0" json:"weapon-gem-level" xml:"weapon-gem-level,attr"`
	CannotTransform                             bool `bns:"cannot-transform;max:0;default:n" json:"cannot-transform" xml:"cannot-transform,attr"`
	ExtraIcon                                   models.Icon `bns:"extra-icon;max:32767" json:"extra-icon" xml:"extra-icon,attr"`
	ExtraIconGrade                              models.Icon `bns:"extra-icon-grade;max:32767" json:"extra-icon-grade" xml:"extra-icon-grade,attr"`
	WeaponEnchantGemSlotType                    ItemGemWeaponEnchantGemSlotType `bns:"weapon-enchant-gem-slot-type;required:true;max:0" json:"weapon-enchant-gem-slot-type" xml:"weapon-enchant-gem-slot-type,attr"`
	AccessoryEnchantGemEquipAccessoryType       ItemGemAccessoryEnchantGemEquipAccessoryType `bns:"accessory-enchant-gem-equip-accessory-type;max:0;default:none" json:"accessory-enchant-gem-equip-accessory-type" xml:"accessory-enchant-gem-equip-accessory-type,attr"`
	AccessoryEnchantGemSlotType                 ItemGemAccessoryEnchantGemSlotType `bns:"accessory-enchant-gem-slot-type;max:0;default:none" json:"accessory-enchant-gem-slot-type" xml:"accessory-enchant-gem-slot-type,attr"`
	RevealConsumableItem                        []string `bns:"reveal-consumable-item;repeat:4;max:0" json:"reveal-consumable-item" xml:"reveal-consumable-item,attr"`
	RevealConsumableItemCount                   []int8 `bns:"reveal-consumable-item-count;repeat:4;min:1;max:100;default:1" json:"reveal-consumable-item-count" xml:"reveal-consumable-item-count,attr"`
	EquipGemPiece                               []string `bns:"equip-gem-piece;repeat:4;max:0" json:"equip-gem-piece" xml:"equip-gem-piece,attr"`
	AttachEquipGemPieceConsumableItem           []string `bns:"attach-equip-gem-piece-consumable-item;repeat:4;max:0" json:"attach-equip-gem-piece-consumable-item" xml:"attach-equip-gem-piece-consumable-item,attr"`
	AttachEquipGemPieceConsumableItemCount      []int16 `bns:"attach-equip-gem-piece-consumable-item-count;repeat:4;min:1;max:10000;default:1" json:"attach-equip-gem-piece-consumable-item-count" xml:"attach-equip-gem-piece-consumable-item-count,attr"`
	AttachEquipGemPieceMoneyCost                int32 `bns:"attach-equip-gem-piece-money-cost;min:-2147483647;default:0" json:"attach-equip-gem-piece-money-cost" xml:"attach-equip-gem-piece-money-cost,attr"`
	AttachEquipGemPiece                         []string `bns:"attach-equip-gem-piece;repeat:10;max:0" json:"attach-equip-gem-piece" xml:"attach-equip-gem-piece,attr"`
	AttachEquipGemPiecePropWeight               []int16 `bns:"attach-equip-gem-piece-prop-weight;repeat:10;max:1000;default:0" json:"attach-equip-gem-piece-prop-weight" xml:"attach-equip-gem-piece-prop-weight,attr"`
	AttachEquipGemPieceTotalPropWeight          int32 `bns:"attach-equip-gem-piece-total-prop-weight;min:-2147483647;default:0" json:"attach-equip-gem-piece-total-prop-weight" xml:"attach-equip-gem-piece-total-prop-weight,attr"`
	AttachEquipGemPiecePrimaryGemEquipLevelMin  int8 `bns:"attach-equip-gem-piece-primary-gem-equip-level-min;min:-128;max:127;default:0" json:"attach-equip-gem-piece-primary-gem-equip-level-min" xml:"attach-equip-gem-piece-primary-gem-equip-level-min,attr"`
	AttachEquipGemPiecePrimaryGemEquipLevelMax  int8 `bns:"attach-equip-gem-piece-primary-gem-equip-level-max;min:-128;max:127;default:0" json:"attach-equip-gem-piece-primary-gem-equip-level-max" xml:"attach-equip-gem-piece-primary-gem-equip-level-max,attr"`
	AttackEffect                                []string `bns:"attack-effect;repeat:2;max:0" json:"attack-effect" xml:"attack-effect,attr"`
	AttackEffectSkillResult                     ItemGemAttackEffectSkillResult `bns:"attack-effect-skill-result;max:0;default:hit" json:"attack-effect-skill-result" xml:"attack-effect-skill-result,attr"`
	AttackEffectProbability                     int8 `bns:"attack-effect-probability;min:1;max:100;default:100" json:"attack-effect-probability" xml:"attack-effect-probability,attr"`
	AttackEffectTargetLimitLevel                int8 `bns:"attack-effect-target-limit-level;min:-128;max:127;default:0" json:"attack-effect-target-limit-level" xml:"attack-effect-target-limit-level,attr"`
	AttackEffectTargetEffectFlag                ItemGemAttackEffectTargetEffectFlag `bns:"attack-effect-target-effect-flag;repeat:4;max:0;default:none" json:"attack-effect-target-effect-flag" xml:"attack-effect-target-effect-flag,attr"`
	AttackEffectCasterEffectFlag                ItemGemAttackEffectCasterEffectFlag `bns:"attack-effect-caster-effect-flag;repeat:4;max:0;default:none" json:"attack-effect-caster-effect-flag" xml:"attack-effect-caster-effect-flag,attr"`
	SecondAttackEffect                          []string `bns:"second-attack-effect;repeat:2;max:0" json:"second-attack-effect" xml:"second-attack-effect,attr"`
	SecondAttackEffectSkillResult               ItemGemSecondAttackEffectSkillResult `bns:"second-attack-effect-skill-result;max:0;default:hit" json:"second-attack-effect-skill-result" xml:"second-attack-effect-skill-result,attr"`
	SecondAttackEffectProbability               int8 `bns:"second-attack-effect-probability;min:1;max:100;default:100" json:"second-attack-effect-probability" xml:"second-attack-effect-probability,attr"`
	SecondAttackEffectTargetLimitLevel          int8 `bns:"second-attack-effect-target-limit-level;min:-128;max:127;default:0" json:"second-attack-effect-target-limit-level" xml:"second-attack-effect-target-limit-level,attr"`
	SecondAttackEffectTargetEffectFlag          ItemGemSecondAttackEffectTargetEffectFlag `bns:"second-attack-effect-target-effect-flag;repeat:4;max:0;default:none" json:"second-attack-effect-target-effect-flag" xml:"second-attack-effect-target-effect-flag,attr"`
	SecondAttackEffectCasterEffectFlag          ItemGemSecondAttackEffectCasterEffectFlag `bns:"second-attack-effect-caster-effect-flag;repeat:4;max:0;default:none" json:"second-attack-effect-caster-effect-flag" xml:"second-attack-effect-caster-effect-flag,attr"`
	DetachGemMoneyCost                          int32 `bns:"detach-gem-money-cost;min:-2147483647;default:0" json:"detach-gem-money-cost" xml:"detach-gem-money-cost,attr"`
	MainAbilityFixed                            string `bns:"main-ability-fixed;max:0" json:"main-ability-fixed" xml:"main-ability-fixed,attr"`
	SubAbilityFixed                             string `bns:"sub-ability-fixed;max:0" json:"sub-ability-fixed" xml:"sub-ability-fixed,attr"`
	SubAbilityRandomCount                       int8 `bns:"sub-ability-random-count;min:-128;max:127;default:0" json:"sub-ability-random-count" xml:"sub-ability-random-count,attr"`
	SubAbilityRandom                            []string `bns:"sub-ability-random;repeat:8;max:0" json:"sub-ability-random" xml:"sub-ability-random,attr"`
	FeedAbilityRandom                           []string `bns:"feed-ability-random;repeat:8;max:0" json:"feed-ability-random" xml:"feed-ability-random,attr"`
	FeedAbilityRandomCount                      int8 `bns:"feed-ability-random-count;min:-128;max:127;default:0" json:"feed-ability-random-count" xml:"feed-ability-random-count,attr"`
	AbilityFeedingRequiredMoney                 int32 `bns:"ability-feeding-required-money;min:-2147483647;default:0" json:"ability-feeding-required-money" xml:"ability-feeding-required-money,attr"`
	AbilityFeedingRequiredItem                  []string `bns:"ability-feeding-required-item;repeat:2;max:0" json:"ability-feeding-required-item" xml:"ability-feeding-required-item,attr"`
	AbilityFeedingRequiredItemCount             []int16 `bns:"ability-feeding-required-item-count;repeat:2;min:-32768;max:32767;default:0" json:"ability-feeding-required-item-count" xml:"ability-feeding-required-item-count,attr"`
	AbilityFeedingSpecialItem                   string `bns:"ability-feeding-special-item;max:0" json:"ability-feeding-special-item" xml:"ability-feeding-special-item,attr"`
	AbilityFeedingSpecialItemCount              int16 `bns:"ability-feeding-special-item-count;min:-32768;max:32767;default:0" json:"ability-feeding-special-item-count" xml:"ability-feeding-special-item-count,attr"`
	AbilityFeedingTarget                        []string `bns:"ability-feeding-target;repeat:2;max:0" json:"ability-feeding-target" xml:"ability-feeding-target,attr"`
	SkillByEquipment                            string `bns:"skill-by-equipment;max:0" json:"skill-by-equipment" xml:"skill-by-equipment,attr"`
	HiddenPowerAttach                           int16 `bns:"hidden-power-attach;max:32767;default:0" json:"hidden-power-attach" xml:"hidden-power-attach,attr"`
	WeaponSoulGemPet                            string `bns:"weapon-soul-gem-pet;max:0" json:"weapon-soul-gem-pet" xml:"weapon-soul-gem-pet,attr"`
	UnsealConsumeItem2                          []string `bns:"unseal-consume-item2;repeat:4;max:0" json:"unseal-consume-item2" xml:"unseal-consume-item2,attr"`
	UnsealConsumeItem2StackCount                []int16 `bns:"unseal-consume-item2-stack-count;repeat:4;max:1000;default:0" json:"unseal-consume-item2-stack-count" xml:"unseal-consume-item2-stack-count,attr"`
	Skill3                                      string `bns:"skill3;max:0" json:"skill3" xml:"skill3,attr"`
	EquipShow                                   string `bns:"equip-show;max:256" json:"equip-show" xml:"equip-show,attr"`
	SubAbilityRandomDrawEnable                  bool `bns:"sub-ability-random-draw-enable;max:0;default:n" json:"sub-ability-random-draw-enable" xml:"sub-ability-random-draw-enable,attr"`
	SubAbilityRandomDrawCost                    []string `bns:"sub-ability-random-draw-cost;repeat:8;max:0" json:"sub-ability-random-draw-cost" xml:"sub-ability-random-draw-cost,attr"`
}

// ItemGemGemType 枚举类型定义
type ItemGemGemType string

const (
	ItemGemGemType_NONE ItemGemGemType = "none"
	ItemGemGemType_WEAPON_GEM ItemGemGemType = "weapon-gem"
	ItemGemGemType_EQUIP_GEM ItemGemGemType = "equip-gem"
	ItemGemGemType_RANDOM_STAT_EQUIP_GEM ItemGemGemType = "random-stat-equip-gem"
	ItemGemGemType_FEED_GEM ItemGemGemType = "feed-gem"
	ItemGemGemType_WEAPON_ENCHANT_GEM ItemGemGemType = "weapon-enchant-gem"
	ItemGemGemType_PET_GEM ItemGemGemType = "pet-gem"
	ItemGemGemType_ACCESSORY_ENCHANT_GEM ItemGemGemType = "accessory-enchant-gem"
	ItemGemGemType_WEAPON_SOUL_GEM ItemGemGemType = "weapon-soul-gem"
)

func (t *ItemGemGemType) UnmarshalText(text []byte) error {
	*t = ItemGemGemType(string(text))
	return nil
}


// ItemGemWeaponGemType 枚举类型定义
type ItemGemWeaponGemType string

const (
	ItemGemWeaponGemType_NONE ItemGemWeaponGemType = "none"
	ItemGemWeaponGemType_RUBY ItemGemWeaponGemType = "ruby"
	ItemGemWeaponGemType_TOPAZ ItemGemWeaponGemType = "topaz"
	ItemGemWeaponGemType_SAPPHIRE ItemGemWeaponGemType = "sapphire"
	ItemGemWeaponGemType_JADE ItemGemWeaponGemType = "jade"
	ItemGemWeaponGemType_AMETHYST ItemGemWeaponGemType = "amethyst"
	ItemGemWeaponGemType_EMERALD ItemGemWeaponGemType = "emerald"
	ItemGemWeaponGemType_DIAMOND ItemGemWeaponGemType = "diamond"
	ItemGemWeaponGemType_OBSIDIAN ItemGemWeaponGemType = "obsidian"
	ItemGemWeaponGemType_AMBER ItemGemWeaponGemType = "amber"
	ItemGemWeaponGemType_GARNET ItemGemWeaponGemType = "garnet"
	ItemGemWeaponGemType_AQUAMARINE ItemGemWeaponGemType = "aquamarine"
	ItemGemWeaponGemType_RUBY_TOPAZ ItemGemWeaponGemType = "ruby-topaz"
	ItemGemWeaponGemType_RUBY_SAPPHIRE ItemGemWeaponGemType = "ruby-sapphire"
	ItemGemWeaponGemType_RUBY_JADE ItemGemWeaponGemType = "ruby-jade"
	ItemGemWeaponGemType_RUBY_AMETHYST ItemGemWeaponGemType = "ruby-amethyst"
	ItemGemWeaponGemType_RUBY_EMERALD ItemGemWeaponGemType = "ruby-emerald"
	ItemGemWeaponGemType_RUBY_DIAMOND ItemGemWeaponGemType = "ruby-diamond"
	ItemGemWeaponGemType_TOPAZ_SAPPHIRE ItemGemWeaponGemType = "topaz-sapphire"
	ItemGemWeaponGemType_TOPAZ_JADE ItemGemWeaponGemType = "topaz-jade"
	ItemGemWeaponGemType_TOPAZ_AMETHYST ItemGemWeaponGemType = "topaz-amethyst"
	ItemGemWeaponGemType_TOPAZ_EMERALD ItemGemWeaponGemType = "topaz-emerald"
	ItemGemWeaponGemType_TOPAZ_DIAMOND ItemGemWeaponGemType = "topaz-diamond"
	ItemGemWeaponGemType_SAPPHIRE_JADE ItemGemWeaponGemType = "sapphire-jade"
	ItemGemWeaponGemType_SAPPHIRE_AMETHYST ItemGemWeaponGemType = "sapphire-amethyst"
	ItemGemWeaponGemType_SAPPHIRE_EMERALD ItemGemWeaponGemType = "sapphire-emerald"
	ItemGemWeaponGemType_SAPPHIRE_DIAMOND ItemGemWeaponGemType = "sapphire-diamond"
	ItemGemWeaponGemType_JADE_AMETHYST ItemGemWeaponGemType = "jade-amethyst"
	ItemGemWeaponGemType_JADE_EMERALD ItemGemWeaponGemType = "jade-emerald"
	ItemGemWeaponGemType_JADE_DIAMOND ItemGemWeaponGemType = "jade-diamond"
	ItemGemWeaponGemType_AMETHYST_EMERALD ItemGemWeaponGemType = "amethyst-emerald"
	ItemGemWeaponGemType_AMETHYST_DIAMOND ItemGemWeaponGemType = "amethyst-diamond"
	ItemGemWeaponGemType_EMERALD_DIAMOND ItemGemWeaponGemType = "emerald-diamond"
	ItemGemWeaponGemType_AQUAMARINE_DIAMOND ItemGemWeaponGemType = "aquamarine-diamond"
	ItemGemWeaponGemType_AMBER_DIAMOND ItemGemWeaponGemType = "amber-diamond"
	ItemGemWeaponGemType_OBSIDIAN_GARNET ItemGemWeaponGemType = "obsidian-garnet"
	ItemGemWeaponGemType_CORUNDUM_WHITE ItemGemWeaponGemType = "corundum-white"
	ItemGemWeaponGemType_CORUNDUM_BLACK ItemGemWeaponGemType = "corundum-black"
	ItemGemWeaponGemType_CORUNDUM_PINK ItemGemWeaponGemType = "corundum-pink"
	ItemGemWeaponGemType_CORUNDUM_YELLOW ItemGemWeaponGemType = "corundum-yellow"
	ItemGemWeaponGemType_CORUNDUM_BLUEGREEN ItemGemWeaponGemType = "corundum-bluegreen"
	ItemGemWeaponGemType_CORUNDUM_BLUE ItemGemWeaponGemType = "corundum-blue"
	ItemGemWeaponGemType_CORUNDUM_AQUAMARINE ItemGemWeaponGemType = "corundum-aquamarine"
	ItemGemWeaponGemType_CORUNDUM_AMBER ItemGemWeaponGemType = "corundum-amber"
	ItemGemWeaponGemType_CORUNDUM_RUBY ItemGemWeaponGemType = "corundum-ruby"
	ItemGemWeaponGemType_CORUNDUM_AMETHYST ItemGemWeaponGemType = "corundum-amethyst"
	ItemGemWeaponGemType_CORUNDUM_JADE ItemGemWeaponGemType = "corundum-jade"
	ItemGemWeaponGemType_AQUAMARINE_AMBER ItemGemWeaponGemType = "aquamarine-amber"
)

func (t *ItemGemWeaponGemType) UnmarshalText(text []byte) error {
	*t = ItemGemWeaponGemType(string(text))
	return nil
}


// ItemGemWeaponEnchantGemSlotType 枚举类型定义
type ItemGemWeaponEnchantGemSlotType string

const (
	ItemGemWeaponEnchantGemSlotType_NONE ItemGemWeaponEnchantGemSlotType = "none"
	ItemGemWeaponEnchantGemSlotType_FIRST ItemGemWeaponEnchantGemSlotType = "first"
	ItemGemWeaponEnchantGemSlotType_SECOND ItemGemWeaponEnchantGemSlotType = "second"
)

func (t *ItemGemWeaponEnchantGemSlotType) UnmarshalText(text []byte) error {
	*t = ItemGemWeaponEnchantGemSlotType(string(text))
	return nil
}


// ItemGemAccessoryEnchantGemEquipAccessoryType 枚举类型定义
type ItemGemAccessoryEnchantGemEquipAccessoryType string

const (
	ItemGemAccessoryEnchantGemEquipAccessoryType_NONE ItemGemAccessoryEnchantGemEquipAccessoryType = "none"
	ItemGemAccessoryEnchantGemEquipAccessoryType_RING ItemGemAccessoryEnchantGemEquipAccessoryType = "ring"
	ItemGemAccessoryEnchantGemEquipAccessoryType_EARRING ItemGemAccessoryEnchantGemEquipAccessoryType = "earring"
	ItemGemAccessoryEnchantGemEquipAccessoryType_NECKLACE ItemGemAccessoryEnchantGemEquipAccessoryType = "necklace"
	ItemGemAccessoryEnchantGemEquipAccessoryType_BELT ItemGemAccessoryEnchantGemEquipAccessoryType = "belt"
	ItemGemAccessoryEnchantGemEquipAccessoryType_BRACELET ItemGemAccessoryEnchantGemEquipAccessoryType = "bracelet"
	ItemGemAccessoryEnchantGemEquipAccessoryType_GLOVES ItemGemAccessoryEnchantGemEquipAccessoryType = "gloves"
)

func (t *ItemGemAccessoryEnchantGemEquipAccessoryType) UnmarshalText(text []byte) error {
	*t = ItemGemAccessoryEnchantGemEquipAccessoryType(string(text))
	return nil
}


// ItemGemAccessoryEnchantGemSlotType 枚举类型定义
type ItemGemAccessoryEnchantGemSlotType string

const (
	ItemGemAccessoryEnchantGemSlotType_NONE ItemGemAccessoryEnchantGemSlotType = "none"
	ItemGemAccessoryEnchantGemSlotType_FIRST ItemGemAccessoryEnchantGemSlotType = "first"
	ItemGemAccessoryEnchantGemSlotType_SECOND ItemGemAccessoryEnchantGemSlotType = "second"
	ItemGemAccessoryEnchantGemSlotType_THIRD ItemGemAccessoryEnchantGemSlotType = "third"
)

func (t *ItemGemAccessoryEnchantGemSlotType) UnmarshalText(text []byte) error {
	*t = ItemGemAccessoryEnchantGemSlotType(string(text))
	return nil
}


// ItemGemAttackEffectSkillResult 枚举类型定义
type ItemGemAttackEffectSkillResult string

const (
	ItemGemAttackEffectSkillResult_NONE ItemGemAttackEffectSkillResult = "none"
	ItemGemAttackEffectSkillResult_HIT ItemGemAttackEffectSkillResult = "hit"
	ItemGemAttackEffectSkillResult_MISS ItemGemAttackEffectSkillResult = "miss"
	ItemGemAttackEffectSkillResult_DODGE ItemGemAttackEffectSkillResult = "dodge"
	ItemGemAttackEffectSkillResult_PARRY ItemGemAttackEffectSkillResult = "parry"
	ItemGemAttackEffectSkillResult_PERFECT_PARRY ItemGemAttackEffectSkillResult = "perfect-parry"
	ItemGemAttackEffectSkillResult_BOUNCE ItemGemAttackEffectSkillResult = "bounce"
	ItemGemAttackEffectSkillResult_COUNTER ItemGemAttackEffectSkillResult = "counter"
	ItemGemAttackEffectSkillResult_CRITICAL_HIT ItemGemAttackEffectSkillResult = "critical-hit"
	ItemGemAttackEffectSkillResult_HIT_CRITICAL_HIT ItemGemAttackEffectSkillResult = "hit-critical-hit"
	ItemGemAttackEffectSkillResult_BACK_HIT_CRITICAL_HIT ItemGemAttackEffectSkillResult = "back-hit-critical-hit"
	ItemGemAttackEffectSkillResult_NOT_HIT ItemGemAttackEffectSkillResult = "not-hit"
	ItemGemAttackEffectSkillResult_ALL ItemGemAttackEffectSkillResult = "all"
	ItemGemAttackEffectSkillResult_HIT_CRITICAL_HIT_PARRY ItemGemAttackEffectSkillResult = "hit-critical-hit-parry"
	ItemGemAttackEffectSkillResult_PARRY_PERFECT_PARRY ItemGemAttackEffectSkillResult = "parry-perfect-parry"
	ItemGemAttackEffectSkillResult_FRONT_HIT_CRITICAL_HIT ItemGemAttackEffectSkillResult = "front-hit-critical-hit"
	ItemGemAttackEffectSkillResult_PARRY_PERFECT_PARRY_COUNTER ItemGemAttackEffectSkillResult = "parry-perfect-parry-counter"
	ItemGemAttackEffectSkillResult_PARRY_PERFECT_PARRY_DODGE ItemGemAttackEffectSkillResult = "parry-perfect-parry-dodge"
	ItemGemAttackEffectSkillResult_PARRY_DODGE ItemGemAttackEffectSkillResult = "parry-dodge"
)

func (t *ItemGemAttackEffectSkillResult) UnmarshalText(text []byte) error {
	*t = ItemGemAttackEffectSkillResult(string(text))
	return nil
}


// ItemGemAttackEffectTargetEffectFlag 枚举类型定义
type ItemGemAttackEffectTargetEffectFlag string

const (
	ItemGemAttackEffectTargetEffectFlag_NONE ItemGemAttackEffectTargetEffectFlag = "none"
	ItemGemAttackEffectTargetEffectFlag_STUN ItemGemAttackEffectTargetEffectFlag = "stun"
	ItemGemAttackEffectTargetEffectFlag_AIRDASH ItemGemAttackEffectTargetEffectFlag = "airdash"
	ItemGemAttackEffectTargetEffectFlag_KNOCKBACK ItemGemAttackEffectTargetEffectFlag = "knockback"
	ItemGemAttackEffectTargetEffectFlag_BIND_PHANTOM ItemGemAttackEffectTargetEffectFlag = "bind-phantom"
	ItemGemAttackEffectTargetEffectFlag_LINK ItemGemAttackEffectTargetEffectFlag = "link"
	ItemGemAttackEffectTargetEffectFlag_DETECTION ItemGemAttackEffectTargetEffectFlag = "detection"
	ItemGemAttackEffectTargetEffectFlag_INTERNAL_INJURY ItemGemAttackEffectTargetEffectFlag = "internal-injury"
	ItemGemAttackEffectTargetEffectFlag_IMMEDIATELY_EXEC ItemGemAttackEffectTargetEffectFlag = "immediately-exec"
	ItemGemAttackEffectTargetEffectFlag_CONCENTRATION ItemGemAttackEffectTargetEffectFlag = "concentration"
	ItemGemAttackEffectTargetEffectFlag_INFINITY_SHOT ItemGemAttackEffectTargetEffectFlag = "infinity-shot"
	ItemGemAttackEffectTargetEffectFlag_DOWN ItemGemAttackEffectTargetEffectFlag = "down"
	ItemGemAttackEffectTargetEffectFlag_SWOON ItemGemAttackEffectTargetEffectFlag = "swoon"
	ItemGemAttackEffectTargetEffectFlag_DEFENCE ItemGemAttackEffectTargetEffectFlag = "defence"
	ItemGemAttackEffectTargetEffectFlag_KNEEL ItemGemAttackEffectTargetEffectFlag = "kneel"
	ItemGemAttackEffectTargetEffectFlag_PROVOCATION ItemGemAttackEffectTargetEffectFlag = "provocation"
	ItemGemAttackEffectTargetEffectFlag_MIDAIR_1 ItemGemAttackEffectTargetEffectFlag = "midair-1"
	ItemGemAttackEffectTargetEffectFlag_MIDAIR_2 ItemGemAttackEffectTargetEffectFlag = "midair-2"
	ItemGemAttackEffectTargetEffectFlag_MIDAIR_3 ItemGemAttackEffectTargetEffectFlag = "midair-3"
	ItemGemAttackEffectTargetEffectFlag_FROSTBITE ItemGemAttackEffectTargetEffectFlag = "frostbite"
	ItemGemAttackEffectTargetEffectFlag_MAGNETIC_SEAL ItemGemAttackEffectTargetEffectFlag = "magnetic-seal"
	ItemGemAttackEffectTargetEffectFlag_FAST_FREEZING ItemGemAttackEffectTargetEffectFlag = "fast-freezing"
	ItemGemAttackEffectTargetEffectFlag_RUPTURE ItemGemAttackEffectTargetEffectFlag = "rupture"
	ItemGemAttackEffectTargetEffectFlag_IMPREGNABILITY ItemGemAttackEffectTargetEffectFlag = "impregnability"
	ItemGemAttackEffectTargetEffectFlag_PRICKBLOOD ItemGemAttackEffectTargetEffectFlag = "prickblood"
	ItemGemAttackEffectTargetEffectFlag_WILDFIRE_1 ItemGemAttackEffectTargetEffectFlag = "wildfire-1"
	ItemGemAttackEffectTargetEffectFlag_WILDFIRE_2 ItemGemAttackEffectTargetEffectFlag = "wildfire-2"
	ItemGemAttackEffectTargetEffectFlag_WILDFIRE_3 ItemGemAttackEffectTargetEffectFlag = "wildfire-3"
	ItemGemAttackEffectTargetEffectFlag_HIDE ItemGemAttackEffectTargetEffectFlag = "hide"
	ItemGemAttackEffectTargetEffectFlag_BURROW ItemGemAttackEffectTargetEffectFlag = "burrow"
	ItemGemAttackEffectTargetEffectFlag_SMOKESCREEN ItemGemAttackEffectTargetEffectFlag = "smokescreen"
	ItemGemAttackEffectTargetEffectFlag_EMBERS ItemGemAttackEffectTargetEffectFlag = "embers"
	ItemGemAttackEffectTargetEffectFlag_POISON ItemGemAttackEffectTargetEffectFlag = "poison"
	ItemGemAttackEffectTargetEffectFlag_APPLIED_POISON ItemGemAttackEffectTargetEffectFlag = "applied-poison"
	ItemGemAttackEffectTargetEffectFlag_SPIDER_WEB ItemGemAttackEffectTargetEffectFlag = "spider-web"
	ItemGemAttackEffectTargetEffectFlag_TIME_BOMB ItemGemAttackEffectTargetEffectFlag = "time-bomb"
	ItemGemAttackEffectTargetEffectFlag_DEFENCE_BLOCK ItemGemAttackEffectTargetEffectFlag = "defence-block"
	ItemGemAttackEffectTargetEffectFlag_DASH_BLOCK ItemGemAttackEffectTargetEffectFlag = "dash-block"
	ItemGemAttackEffectTargetEffectFlag_DEXTERITY ItemGemAttackEffectTargetEffectFlag = "dexterity"
	ItemGemAttackEffectTargetEffectFlag_SOULBLADE_1 ItemGemAttackEffectTargetEffectFlag = "soulblade-1"
	ItemGemAttackEffectTargetEffectFlag_SOULBLADE_2 ItemGemAttackEffectTargetEffectFlag = "soulblade-2"
	ItemGemAttackEffectTargetEffectFlag_SOULBLADE_3 ItemGemAttackEffectTargetEffectFlag = "soulblade-3"
	ItemGemAttackEffectTargetEffectFlag_JOINT ItemGemAttackEffectTargetEffectFlag = "joint"
	ItemGemAttackEffectTargetEffectFlag_FLYDRAGON ItemGemAttackEffectTargetEffectFlag = "flydragon"
	ItemGemAttackEffectTargetEffectFlag_LANDDRAGON ItemGemAttackEffectTargetEffectFlag = "landdragon"
	ItemGemAttackEffectTargetEffectFlag_SILVERWEB_1 ItemGemAttackEffectTargetEffectFlag = "silverweb-1"
	ItemGemAttackEffectTargetEffectFlag_SILVERWEB_2 ItemGemAttackEffectTargetEffectFlag = "silverweb-2"
	ItemGemAttackEffectTargetEffectFlag_JUSTGUARD ItemGemAttackEffectTargetEffectFlag = "justguard"
	ItemGemAttackEffectTargetEffectFlag_FORCE_FLAG_1 ItemGemAttackEffectTargetEffectFlag = "force-flag-1"
	ItemGemAttackEffectTargetEffectFlag_FORCE_FLAG_2 ItemGemAttackEffectTargetEffectFlag = "force-flag-2"
	ItemGemAttackEffectTargetEffectFlag_FORCE_FLAG_3 ItemGemAttackEffectTargetEffectFlag = "force-flag-3"
	ItemGemAttackEffectTargetEffectFlag_CATCHSHIELD ItemGemAttackEffectTargetEffectFlag = "catchshield"
	ItemGemAttackEffectTargetEffectFlag_POUNDSHORT ItemGemAttackEffectTargetEffectFlag = "poundshort"
	ItemGemAttackEffectTargetEffectFlag_AXECHOPSHORT ItemGemAttackEffectTargetEffectFlag = "axechopshort"
	ItemGemAttackEffectTargetEffectFlag_SWINGSTRIKESHORT ItemGemAttackEffectTargetEffectFlag = "swingstrikeshort"
	ItemGemAttackEffectTargetEffectFlag_CHILBLAIN ItemGemAttackEffectTargetEffectFlag = "chilblain"
	ItemGemAttackEffectTargetEffectFlag_FRONTDOWN ItemGemAttackEffectTargetEffectFlag = "frontdown"
	ItemGemAttackEffectTargetEffectFlag_BLEEDING ItemGemAttackEffectTargetEffectFlag = "bleeding"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_1 ItemGemAttackEffectTargetEffectFlag = "npc-state-1"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_2 ItemGemAttackEffectTargetEffectFlag = "npc-state-2"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_3 ItemGemAttackEffectTargetEffectFlag = "npc-state-3"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_4 ItemGemAttackEffectTargetEffectFlag = "npc-state-4"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_5 ItemGemAttackEffectTargetEffectFlag = "npc-state-5"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_6 ItemGemAttackEffectTargetEffectFlag = "npc-state-6"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_7 ItemGemAttackEffectTargetEffectFlag = "npc-state-7"
	ItemGemAttackEffectTargetEffectFlag_NPC_STATE_8 ItemGemAttackEffectTargetEffectFlag = "npc-state-8"
	ItemGemAttackEffectTargetEffectFlag_HARDWALL_BREAK ItemGemAttackEffectTargetEffectFlag = "hardwall-break"
	ItemGemAttackEffectTargetEffectFlag_REACT_LINK ItemGemAttackEffectTargetEffectFlag = "react-link"
	ItemGemAttackEffectTargetEffectFlag_COUNTER ItemGemAttackEffectTargetEffectFlag = "counter"
	ItemGemAttackEffectTargetEffectFlag_SHADOW ItemGemAttackEffectTargetEffectFlag = "Shadow"
	ItemGemAttackEffectTargetEffectFlag_SHURIKEN ItemGemAttackEffectTargetEffectFlag = "Shuriken"
	ItemGemAttackEffectTargetEffectFlag_INSTANTKICK ItemGemAttackEffectTargetEffectFlag = "Instantkick"
	ItemGemAttackEffectTargetEffectFlag_HYPERKICK ItemGemAttackEffectTargetEffectFlag = "Hyperkick"
	ItemGemAttackEffectTargetEffectFlag_SAVER ItemGemAttackEffectTargetEffectFlag = "Saver"
	ItemGemAttackEffectTargetEffectFlag_HEARTSTAB ItemGemAttackEffectTargetEffectFlag = "HeartStab"
	ItemGemAttackEffectTargetEffectFlag_LEAFDODGE ItemGemAttackEffectTargetEffectFlag = "LeafDodge"
	ItemGemAttackEffectTargetEffectFlag_DRAGONKICK ItemGemAttackEffectTargetEffectFlag = "DragonKick"
	ItemGemAttackEffectTargetEffectFlag_BURSTBLOW ItemGemAttackEffectTargetEffectFlag = "BurstBlow"
	ItemGemAttackEffectTargetEffectFlag_BLOOD ItemGemAttackEffectTargetEffectFlag = "Blood"
	ItemGemAttackEffectTargetEffectFlag_BLOODFULLSTACK ItemGemAttackEffectTargetEffectFlag = "BloodFullStack"
	ItemGemAttackEffectTargetEffectFlag_POISON2 ItemGemAttackEffectTargetEffectFlag = "Poison2"
	ItemGemAttackEffectTargetEffectFlag_POISON2FULLSTACK ItemGemAttackEffectTargetEffectFlag = "Poison2FullStack"
	ItemGemAttackEffectTargetEffectFlag_TANKINGDRAIN ItemGemAttackEffectTargetEffectFlag = "TankingDrain"
	ItemGemAttackEffectTargetEffectFlag_EMBERFULLSTACK ItemGemAttackEffectTargetEffectFlag = "EmberFullStack"
	ItemGemAttackEffectTargetEffectFlag_POISONFULLSTACK ItemGemAttackEffectTargetEffectFlag = "PoisonFullStack"
	ItemGemAttackEffectTargetEffectFlag_FIREBIT ItemGemAttackEffectTargetEffectFlag = "FireBit"
	ItemGemAttackEffectTargetEffectFlag_FIREBITFULLSTACK ItemGemAttackEffectTargetEffectFlag = "FireBitFullStack"
	ItemGemAttackEffectTargetEffectFlag_ICEBIT ItemGemAttackEffectTargetEffectFlag = "IceBit"
	ItemGemAttackEffectTargetEffectFlag_HOLE ItemGemAttackEffectTargetEffectFlag = "Hole"
	ItemGemAttackEffectTargetEffectFlag_HOLEFULLSTACK ItemGemAttackEffectTargetEffectFlag = "HoleFullStack"
	ItemGemAttackEffectTargetEffectFlag_BUBBLE ItemGemAttackEffectTargetEffectFlag = "Bubble"
	ItemGemAttackEffectTargetEffectFlag_SWALLOW ItemGemAttackEffectTargetEffectFlag = "Swallow"
	ItemGemAttackEffectTargetEffectFlag_FIREBIT2 ItemGemAttackEffectTargetEffectFlag = "FireBit2"
	ItemGemAttackEffectTargetEffectFlag_ICEBIT2 ItemGemAttackEffectTargetEffectFlag = "IceBit2"
	ItemGemAttackEffectTargetEffectFlag_ICEBITFULLSTACK ItemGemAttackEffectTargetEffectFlag = "IceBitFullStack"
	ItemGemAttackEffectTargetEffectFlag_FIREWALL1 ItemGemAttackEffectTargetEffectFlag = "FireWall1"
	ItemGemAttackEffectTargetEffectFlag_FIREWALL2 ItemGemAttackEffectTargetEffectFlag = "FireWall2"
	ItemGemAttackEffectTargetEffectFlag_FIREWALL3 ItemGemAttackEffectTargetEffectFlag = "FireWall3"
	ItemGemAttackEffectTargetEffectFlag_FIREWALL4 ItemGemAttackEffectTargetEffectFlag = "FireWall4"
	ItemGemAttackEffectTargetEffectFlag_HIGHKICK ItemGemAttackEffectTargetEffectFlag = "HighKick"
	ItemGemAttackEffectTargetEffectFlag_ABDOMEN ItemGemAttackEffectTargetEffectFlag = "Abdomen"
	ItemGemAttackEffectTargetEffectFlag_SHORTBURST ItemGemAttackEffectTargetEffectFlag = "ShortBurst"
	ItemGemAttackEffectTargetEffectFlag_MARTIALFULLHIT ItemGemAttackEffectTargetEffectFlag = "MartialFullHit"
	ItemGemAttackEffectTargetEffectFlag_SMASH ItemGemAttackEffectTargetEffectFlag = "Smash"
	ItemGemAttackEffectTargetEffectFlag_HOLE1 ItemGemAttackEffectTargetEffectFlag = "Hole1"
	ItemGemAttackEffectTargetEffectFlag_HOLE2 ItemGemAttackEffectTargetEffectFlag = "Hole2"
	ItemGemAttackEffectTargetEffectFlag_HOLE3 ItemGemAttackEffectTargetEffectFlag = "Hole3"
	ItemGemAttackEffectTargetEffectFlag_TARGETHOLE1 ItemGemAttackEffectTargetEffectFlag = "TargetHole1"
	ItemGemAttackEffectTargetEffectFlag_TARGETHOLE2 ItemGemAttackEffectTargetEffectFlag = "TargetHole2"
	ItemGemAttackEffectTargetEffectFlag_TARGETHOLE3 ItemGemAttackEffectTargetEffectFlag = "TargetHole3"
	ItemGemAttackEffectTargetEffectFlag_HORNET ItemGemAttackEffectTargetEffectFlag = "Hornet"
	ItemGemAttackEffectTargetEffectFlag_MORNINGGLORY ItemGemAttackEffectTargetEffectFlag = "MorningGlory"
	ItemGemAttackEffectTargetEffectFlag_CANNOT_RESURRECT ItemGemAttackEffectTargetEffectFlag = "cannot-resurrect"
	ItemGemAttackEffectTargetEffectFlag_ENABLE_GUILD_BATTLE_FIELD ItemGemAttackEffectTargetEffectFlag = "enable-guild-battle-field"
	ItemGemAttackEffectTargetEffectFlag_IMMUNE_LINK ItemGemAttackEffectTargetEffectFlag = "Immune-link"
	ItemGemAttackEffectTargetEffectFlag_GHOSTX0 ItemGemAttackEffectTargetEffectFlag = "GhostX0"
	ItemGemAttackEffectTargetEffectFlag_GHOSTX1 ItemGemAttackEffectTargetEffectFlag = "GhostX1"
	ItemGemAttackEffectTargetEffectFlag_GHOSTX2 ItemGemAttackEffectTargetEffectFlag = "GhostX2"
	ItemGemAttackEffectTargetEffectFlag_GHOSTX3 ItemGemAttackEffectTargetEffectFlag = "GhostX3"
	ItemGemAttackEffectTargetEffectFlag_THORNBUS ItemGemAttackEffectTargetEffectFlag = "Thornbus"
	ItemGemAttackEffectTargetEffectFlag_BLOODBURST ItemGemAttackEffectTargetEffectFlag = "BloodBurst"
	ItemGemAttackEffectTargetEffectFlag_ADVENTMARK1 ItemGemAttackEffectTargetEffectFlag = "AdventMark1"
	ItemGemAttackEffectTargetEffectFlag_ADVENTMARK2 ItemGemAttackEffectTargetEffectFlag = "AdventMark2"
	ItemGemAttackEffectTargetEffectFlag_HYPERMOVE ItemGemAttackEffectTargetEffectFlag = "HyperMove"
	ItemGemAttackEffectTargetEffectFlag_TALISMAN ItemGemAttackEffectTargetEffectFlag = "Talisman"
	ItemGemAttackEffectTargetEffectFlag_SPECTOR01 ItemGemAttackEffectTargetEffectFlag = "Spector01"
	ItemGemAttackEffectTargetEffectFlag_SPECTOR02 ItemGemAttackEffectTargetEffectFlag = "Spector02"
	ItemGemAttackEffectTargetEffectFlag_SPECTOR03 ItemGemAttackEffectTargetEffectFlag = "Spector03"
	ItemGemAttackEffectTargetEffectFlag_PHANTOMSOUL ItemGemAttackEffectTargetEffectFlag = "Phantomsoul"
	ItemGemAttackEffectTargetEffectFlag_BLUESKY ItemGemAttackEffectTargetEffectFlag = "BlueSky"
	ItemGemAttackEffectTargetEffectFlag_EGOAUTOPARRY ItemGemAttackEffectTargetEffectFlag = "EgoAutoParry"
	ItemGemAttackEffectTargetEffectFlag_PIERCE ItemGemAttackEffectTargetEffectFlag = "Pierce"
	ItemGemAttackEffectTargetEffectFlag_BURN ItemGemAttackEffectTargetEffectFlag = "burn"
	ItemGemAttackEffectTargetEffectFlag_ATTACKGLIDE ItemGemAttackEffectTargetEffectFlag = "AttackGlide"
	ItemGemAttackEffectTargetEffectFlag_SECONDGAUGESTOPPED ItemGemAttackEffectTargetEffectFlag = "SecondGaugeStopped"
	ItemGemAttackEffectTargetEffectFlag_BIGBOSSJUMP ItemGemAttackEffectTargetEffectFlag = "BigBossJump"
	ItemGemAttackEffectTargetEffectFlag_BIGBOSSSTATE_1 ItemGemAttackEffectTargetEffectFlag = "BigBossState-1"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_1 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-1"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_2 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-2"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_3 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-3"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_4 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-4"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_5 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-5"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_6 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-6"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_7 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-7"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_8 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-8"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_9 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-9"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_10 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-10"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_11 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-11"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_12 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-12"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_13 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-13"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_14 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-14"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_15 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-15"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_16 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-16"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_17 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-17"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_18 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-18"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_19 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-19"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_20 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-20"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_21 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-21"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_22 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-22"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_23 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-23"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_24 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-24"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_25 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-25"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_26 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-26"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_27 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-27"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_28 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-28"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_29 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-29"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_30 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-30"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_31 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-31"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_32 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-32"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_33 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-33"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_34 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-34"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_35 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-35"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_36 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-36"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_37 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-37"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_38 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-38"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_39 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-39"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_40 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-40"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_41 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-41"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_42 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-42"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_43 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-43"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_44 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-44"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_45 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-45"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_46 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-46"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_47 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-47"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_48 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-48"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_49 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-49"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_50 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-50"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_51 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-51"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_52 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-52"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_53 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-53"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_54 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-54"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_55 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-55"
	ItemGemAttackEffectTargetEffectFlag_JOBSKILLFLAG_56 ItemGemAttackEffectTargetEffectFlag = "JobSkillFlag-56"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_1 ItemGemAttackEffectTargetEffectFlag = "npc-skill-1"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_2 ItemGemAttackEffectTargetEffectFlag = "npc-skill-2"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_3 ItemGemAttackEffectTargetEffectFlag = "npc-skill-3"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_4 ItemGemAttackEffectTargetEffectFlag = "npc-skill-4"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_5 ItemGemAttackEffectTargetEffectFlag = "npc-skill-5"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_6 ItemGemAttackEffectTargetEffectFlag = "npc-skill-6"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_7 ItemGemAttackEffectTargetEffectFlag = "npc-skill-7"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_8 ItemGemAttackEffectTargetEffectFlag = "npc-skill-8"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_9 ItemGemAttackEffectTargetEffectFlag = "npc-skill-9"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_10 ItemGemAttackEffectTargetEffectFlag = "npc-skill-10"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_11 ItemGemAttackEffectTargetEffectFlag = "npc-skill-11"
	ItemGemAttackEffectTargetEffectFlag_NPC_SKILL_12 ItemGemAttackEffectTargetEffectFlag = "npc-skill-12"
	ItemGemAttackEffectTargetEffectFlag_STUN_MISS ItemGemAttackEffectTargetEffectFlag = "stun-miss"
	ItemGemAttackEffectTargetEffectFlag_DOWN_MISS ItemGemAttackEffectTargetEffectFlag = "down-miss"
	ItemGemAttackEffectTargetEffectFlag_STRUGGLE ItemGemAttackEffectTargetEffectFlag = "Struggle"
	ItemGemAttackEffectTargetEffectFlag_BOUTIQUEFREE ItemGemAttackEffectTargetEffectFlag = "boutiquefree"
	ItemGemAttackEffectTargetEffectFlag_TUMBLING_BLOCK ItemGemAttackEffectTargetEffectFlag = "tumbling-block"
	ItemGemAttackEffectTargetEffectFlag_PEACEAREA ItemGemAttackEffectTargetEffectFlag = "PeaceArea"
	ItemGemAttackEffectTargetEffectFlag_PERFECT_DODGED ItemGemAttackEffectTargetEffectFlag = "perfect-dodged"
	ItemGemAttackEffectTargetEffectFlag_KNEEL_MISS ItemGemAttackEffectTargetEffectFlag = "kneel-miss"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_1 ItemGemAttackEffectTargetEffectFlag = "glyph-1"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_2 ItemGemAttackEffectTargetEffectFlag = "glyph-2"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_3 ItemGemAttackEffectTargetEffectFlag = "glyph-3"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_4 ItemGemAttackEffectTargetEffectFlag = "glyph-4"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_5 ItemGemAttackEffectTargetEffectFlag = "glyph-5"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_6 ItemGemAttackEffectTargetEffectFlag = "glyph-6"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_7 ItemGemAttackEffectTargetEffectFlag = "glyph-7"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_8 ItemGemAttackEffectTargetEffectFlag = "glyph-8"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_9 ItemGemAttackEffectTargetEffectFlag = "glyph-9"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_10 ItemGemAttackEffectTargetEffectFlag = "glyph-10"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_11 ItemGemAttackEffectTargetEffectFlag = "glyph-11"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_12 ItemGemAttackEffectTargetEffectFlag = "glyph-12"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_13 ItemGemAttackEffectTargetEffectFlag = "glyph-13"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_14 ItemGemAttackEffectTargetEffectFlag = "glyph-14"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_15 ItemGemAttackEffectTargetEffectFlag = "glyph-15"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_16 ItemGemAttackEffectTargetEffectFlag = "glyph-16"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_17 ItemGemAttackEffectTargetEffectFlag = "glyph-17"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_18 ItemGemAttackEffectTargetEffectFlag = "glyph-18"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_19 ItemGemAttackEffectTargetEffectFlag = "glyph-19"
	ItemGemAttackEffectTargetEffectFlag_GLYPH_20 ItemGemAttackEffectTargetEffectFlag = "glyph-20"
	ItemGemAttackEffectTargetEffectFlag_BREAK_1 ItemGemAttackEffectTargetEffectFlag = "Break-1"
	ItemGemAttackEffectTargetEffectFlag_BREAK_2 ItemGemAttackEffectTargetEffectFlag = "Break-2"
	ItemGemAttackEffectTargetEffectFlag_BREAK_3 ItemGemAttackEffectTargetEffectFlag = "Break-3"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_1 ItemGemAttackEffectTargetEffectFlag = "condition-event-1"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_2 ItemGemAttackEffectTargetEffectFlag = "condition-event-2"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_3 ItemGemAttackEffectTargetEffectFlag = "condition-event-3"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_4 ItemGemAttackEffectTargetEffectFlag = "condition-event-4"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_5 ItemGemAttackEffectTargetEffectFlag = "condition-event-5"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_6 ItemGemAttackEffectTargetEffectFlag = "condition-event-6"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_7 ItemGemAttackEffectTargetEffectFlag = "condition-event-7"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_8 ItemGemAttackEffectTargetEffectFlag = "condition-event-8"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_9 ItemGemAttackEffectTargetEffectFlag = "condition-event-9"
	ItemGemAttackEffectTargetEffectFlag_CONDITION_EVENT_10 ItemGemAttackEffectTargetEffectFlag = "condition-event-10"
	ItemGemAttackEffectTargetEffectFlag_LINKED ItemGemAttackEffectTargetEffectFlag = "linked"
)

func (t *ItemGemAttackEffectTargetEffectFlag) UnmarshalText(text []byte) error {
	*t = ItemGemAttackEffectTargetEffectFlag(string(text))
	return nil
}


// ItemGemAttackEffectCasterEffectFlag 枚举类型定义
type ItemGemAttackEffectCasterEffectFlag string

const (
	ItemGemAttackEffectCasterEffectFlag_NONE ItemGemAttackEffectCasterEffectFlag = "none"
	ItemGemAttackEffectCasterEffectFlag_STUN ItemGemAttackEffectCasterEffectFlag = "stun"
	ItemGemAttackEffectCasterEffectFlag_AIRDASH ItemGemAttackEffectCasterEffectFlag = "airdash"
	ItemGemAttackEffectCasterEffectFlag_KNOCKBACK ItemGemAttackEffectCasterEffectFlag = "knockback"
	ItemGemAttackEffectCasterEffectFlag_BIND_PHANTOM ItemGemAttackEffectCasterEffectFlag = "bind-phantom"
	ItemGemAttackEffectCasterEffectFlag_LINK ItemGemAttackEffectCasterEffectFlag = "link"
	ItemGemAttackEffectCasterEffectFlag_DETECTION ItemGemAttackEffectCasterEffectFlag = "detection"
	ItemGemAttackEffectCasterEffectFlag_INTERNAL_INJURY ItemGemAttackEffectCasterEffectFlag = "internal-injury"
	ItemGemAttackEffectCasterEffectFlag_IMMEDIATELY_EXEC ItemGemAttackEffectCasterEffectFlag = "immediately-exec"
	ItemGemAttackEffectCasterEffectFlag_CONCENTRATION ItemGemAttackEffectCasterEffectFlag = "concentration"
	ItemGemAttackEffectCasterEffectFlag_INFINITY_SHOT ItemGemAttackEffectCasterEffectFlag = "infinity-shot"
	ItemGemAttackEffectCasterEffectFlag_DOWN ItemGemAttackEffectCasterEffectFlag = "down"
	ItemGemAttackEffectCasterEffectFlag_SWOON ItemGemAttackEffectCasterEffectFlag = "swoon"
	ItemGemAttackEffectCasterEffectFlag_DEFENCE ItemGemAttackEffectCasterEffectFlag = "defence"
	ItemGemAttackEffectCasterEffectFlag_KNEEL ItemGemAttackEffectCasterEffectFlag = "kneel"
	ItemGemAttackEffectCasterEffectFlag_PROVOCATION ItemGemAttackEffectCasterEffectFlag = "provocation"
	ItemGemAttackEffectCasterEffectFlag_MIDAIR_1 ItemGemAttackEffectCasterEffectFlag = "midair-1"
	ItemGemAttackEffectCasterEffectFlag_MIDAIR_2 ItemGemAttackEffectCasterEffectFlag = "midair-2"
	ItemGemAttackEffectCasterEffectFlag_MIDAIR_3 ItemGemAttackEffectCasterEffectFlag = "midair-3"
	ItemGemAttackEffectCasterEffectFlag_FROSTBITE ItemGemAttackEffectCasterEffectFlag = "frostbite"
	ItemGemAttackEffectCasterEffectFlag_MAGNETIC_SEAL ItemGemAttackEffectCasterEffectFlag = "magnetic-seal"
	ItemGemAttackEffectCasterEffectFlag_FAST_FREEZING ItemGemAttackEffectCasterEffectFlag = "fast-freezing"
	ItemGemAttackEffectCasterEffectFlag_RUPTURE ItemGemAttackEffectCasterEffectFlag = "rupture"
	ItemGemAttackEffectCasterEffectFlag_IMPREGNABILITY ItemGemAttackEffectCasterEffectFlag = "impregnability"
	ItemGemAttackEffectCasterEffectFlag_PRICKBLOOD ItemGemAttackEffectCasterEffectFlag = "prickblood"
	ItemGemAttackEffectCasterEffectFlag_WILDFIRE_1 ItemGemAttackEffectCasterEffectFlag = "wildfire-1"
	ItemGemAttackEffectCasterEffectFlag_WILDFIRE_2 ItemGemAttackEffectCasterEffectFlag = "wildfire-2"
	ItemGemAttackEffectCasterEffectFlag_WILDFIRE_3 ItemGemAttackEffectCasterEffectFlag = "wildfire-3"
	ItemGemAttackEffectCasterEffectFlag_HIDE ItemGemAttackEffectCasterEffectFlag = "hide"
	ItemGemAttackEffectCasterEffectFlag_BURROW ItemGemAttackEffectCasterEffectFlag = "burrow"
	ItemGemAttackEffectCasterEffectFlag_SMOKESCREEN ItemGemAttackEffectCasterEffectFlag = "smokescreen"
	ItemGemAttackEffectCasterEffectFlag_EMBERS ItemGemAttackEffectCasterEffectFlag = "embers"
	ItemGemAttackEffectCasterEffectFlag_POISON ItemGemAttackEffectCasterEffectFlag = "poison"
	ItemGemAttackEffectCasterEffectFlag_APPLIED_POISON ItemGemAttackEffectCasterEffectFlag = "applied-poison"
	ItemGemAttackEffectCasterEffectFlag_SPIDER_WEB ItemGemAttackEffectCasterEffectFlag = "spider-web"
	ItemGemAttackEffectCasterEffectFlag_TIME_BOMB ItemGemAttackEffectCasterEffectFlag = "time-bomb"
	ItemGemAttackEffectCasterEffectFlag_DEFENCE_BLOCK ItemGemAttackEffectCasterEffectFlag = "defence-block"
	ItemGemAttackEffectCasterEffectFlag_DASH_BLOCK ItemGemAttackEffectCasterEffectFlag = "dash-block"
	ItemGemAttackEffectCasterEffectFlag_DEXTERITY ItemGemAttackEffectCasterEffectFlag = "dexterity"
	ItemGemAttackEffectCasterEffectFlag_SOULBLADE_1 ItemGemAttackEffectCasterEffectFlag = "soulblade-1"
	ItemGemAttackEffectCasterEffectFlag_SOULBLADE_2 ItemGemAttackEffectCasterEffectFlag = "soulblade-2"
	ItemGemAttackEffectCasterEffectFlag_SOULBLADE_3 ItemGemAttackEffectCasterEffectFlag = "soulblade-3"
	ItemGemAttackEffectCasterEffectFlag_JOINT ItemGemAttackEffectCasterEffectFlag = "joint"
	ItemGemAttackEffectCasterEffectFlag_FLYDRAGON ItemGemAttackEffectCasterEffectFlag = "flydragon"
	ItemGemAttackEffectCasterEffectFlag_LANDDRAGON ItemGemAttackEffectCasterEffectFlag = "landdragon"
	ItemGemAttackEffectCasterEffectFlag_SILVERWEB_1 ItemGemAttackEffectCasterEffectFlag = "silverweb-1"
	ItemGemAttackEffectCasterEffectFlag_SILVERWEB_2 ItemGemAttackEffectCasterEffectFlag = "silverweb-2"
	ItemGemAttackEffectCasterEffectFlag_JUSTGUARD ItemGemAttackEffectCasterEffectFlag = "justguard"
	ItemGemAttackEffectCasterEffectFlag_FORCE_FLAG_1 ItemGemAttackEffectCasterEffectFlag = "force-flag-1"
	ItemGemAttackEffectCasterEffectFlag_FORCE_FLAG_2 ItemGemAttackEffectCasterEffectFlag = "force-flag-2"
	ItemGemAttackEffectCasterEffectFlag_FORCE_FLAG_3 ItemGemAttackEffectCasterEffectFlag = "force-flag-3"
	ItemGemAttackEffectCasterEffectFlag_CATCHSHIELD ItemGemAttackEffectCasterEffectFlag = "catchshield"
	ItemGemAttackEffectCasterEffectFlag_POUNDSHORT ItemGemAttackEffectCasterEffectFlag = "poundshort"
	ItemGemAttackEffectCasterEffectFlag_AXECHOPSHORT ItemGemAttackEffectCasterEffectFlag = "axechopshort"
	ItemGemAttackEffectCasterEffectFlag_SWINGSTRIKESHORT ItemGemAttackEffectCasterEffectFlag = "swingstrikeshort"
	ItemGemAttackEffectCasterEffectFlag_CHILBLAIN ItemGemAttackEffectCasterEffectFlag = "chilblain"
	ItemGemAttackEffectCasterEffectFlag_FRONTDOWN ItemGemAttackEffectCasterEffectFlag = "frontdown"
	ItemGemAttackEffectCasterEffectFlag_BLEEDING ItemGemAttackEffectCasterEffectFlag = "bleeding"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_1 ItemGemAttackEffectCasterEffectFlag = "npc-state-1"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_2 ItemGemAttackEffectCasterEffectFlag = "npc-state-2"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_3 ItemGemAttackEffectCasterEffectFlag = "npc-state-3"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_4 ItemGemAttackEffectCasterEffectFlag = "npc-state-4"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_5 ItemGemAttackEffectCasterEffectFlag = "npc-state-5"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_6 ItemGemAttackEffectCasterEffectFlag = "npc-state-6"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_7 ItemGemAttackEffectCasterEffectFlag = "npc-state-7"
	ItemGemAttackEffectCasterEffectFlag_NPC_STATE_8 ItemGemAttackEffectCasterEffectFlag = "npc-state-8"
	ItemGemAttackEffectCasterEffectFlag_HARDWALL_BREAK ItemGemAttackEffectCasterEffectFlag = "hardwall-break"
	ItemGemAttackEffectCasterEffectFlag_REACT_LINK ItemGemAttackEffectCasterEffectFlag = "react-link"
	ItemGemAttackEffectCasterEffectFlag_COUNTER ItemGemAttackEffectCasterEffectFlag = "counter"
	ItemGemAttackEffectCasterEffectFlag_SHADOW ItemGemAttackEffectCasterEffectFlag = "Shadow"
	ItemGemAttackEffectCasterEffectFlag_SHURIKEN ItemGemAttackEffectCasterEffectFlag = "Shuriken"
	ItemGemAttackEffectCasterEffectFlag_INSTANTKICK ItemGemAttackEffectCasterEffectFlag = "Instantkick"
	ItemGemAttackEffectCasterEffectFlag_HYPERKICK ItemGemAttackEffectCasterEffectFlag = "Hyperkick"
	ItemGemAttackEffectCasterEffectFlag_SAVER ItemGemAttackEffectCasterEffectFlag = "Saver"
	ItemGemAttackEffectCasterEffectFlag_HEARTSTAB ItemGemAttackEffectCasterEffectFlag = "HeartStab"
	ItemGemAttackEffectCasterEffectFlag_LEAFDODGE ItemGemAttackEffectCasterEffectFlag = "LeafDodge"
	ItemGemAttackEffectCasterEffectFlag_DRAGONKICK ItemGemAttackEffectCasterEffectFlag = "DragonKick"
	ItemGemAttackEffectCasterEffectFlag_BURSTBLOW ItemGemAttackEffectCasterEffectFlag = "BurstBlow"
	ItemGemAttackEffectCasterEffectFlag_BLOOD ItemGemAttackEffectCasterEffectFlag = "Blood"
	ItemGemAttackEffectCasterEffectFlag_BLOODFULLSTACK ItemGemAttackEffectCasterEffectFlag = "BloodFullStack"
	ItemGemAttackEffectCasterEffectFlag_POISON2 ItemGemAttackEffectCasterEffectFlag = "Poison2"
	ItemGemAttackEffectCasterEffectFlag_POISON2FULLSTACK ItemGemAttackEffectCasterEffectFlag = "Poison2FullStack"
	ItemGemAttackEffectCasterEffectFlag_TANKINGDRAIN ItemGemAttackEffectCasterEffectFlag = "TankingDrain"
	ItemGemAttackEffectCasterEffectFlag_EMBERFULLSTACK ItemGemAttackEffectCasterEffectFlag = "EmberFullStack"
	ItemGemAttackEffectCasterEffectFlag_POISONFULLSTACK ItemGemAttackEffectCasterEffectFlag = "PoisonFullStack"
	ItemGemAttackEffectCasterEffectFlag_FIREBIT ItemGemAttackEffectCasterEffectFlag = "FireBit"
	ItemGemAttackEffectCasterEffectFlag_FIREBITFULLSTACK ItemGemAttackEffectCasterEffectFlag = "FireBitFullStack"
	ItemGemAttackEffectCasterEffectFlag_ICEBIT ItemGemAttackEffectCasterEffectFlag = "IceBit"
	ItemGemAttackEffectCasterEffectFlag_HOLE ItemGemAttackEffectCasterEffectFlag = "Hole"
	ItemGemAttackEffectCasterEffectFlag_HOLEFULLSTACK ItemGemAttackEffectCasterEffectFlag = "HoleFullStack"
	ItemGemAttackEffectCasterEffectFlag_BUBBLE ItemGemAttackEffectCasterEffectFlag = "Bubble"
	ItemGemAttackEffectCasterEffectFlag_SWALLOW ItemGemAttackEffectCasterEffectFlag = "Swallow"
	ItemGemAttackEffectCasterEffectFlag_FIREBIT2 ItemGemAttackEffectCasterEffectFlag = "FireBit2"
	ItemGemAttackEffectCasterEffectFlag_ICEBIT2 ItemGemAttackEffectCasterEffectFlag = "IceBit2"
	ItemGemAttackEffectCasterEffectFlag_ICEBITFULLSTACK ItemGemAttackEffectCasterEffectFlag = "IceBitFullStack"
	ItemGemAttackEffectCasterEffectFlag_FIREWALL1 ItemGemAttackEffectCasterEffectFlag = "FireWall1"
	ItemGemAttackEffectCasterEffectFlag_FIREWALL2 ItemGemAttackEffectCasterEffectFlag = "FireWall2"
	ItemGemAttackEffectCasterEffectFlag_FIREWALL3 ItemGemAttackEffectCasterEffectFlag = "FireWall3"
	ItemGemAttackEffectCasterEffectFlag_FIREWALL4 ItemGemAttackEffectCasterEffectFlag = "FireWall4"
	ItemGemAttackEffectCasterEffectFlag_HIGHKICK ItemGemAttackEffectCasterEffectFlag = "HighKick"
	ItemGemAttackEffectCasterEffectFlag_ABDOMEN ItemGemAttackEffectCasterEffectFlag = "Abdomen"
	ItemGemAttackEffectCasterEffectFlag_SHORTBURST ItemGemAttackEffectCasterEffectFlag = "ShortBurst"
	ItemGemAttackEffectCasterEffectFlag_MARTIALFULLHIT ItemGemAttackEffectCasterEffectFlag = "MartialFullHit"
	ItemGemAttackEffectCasterEffectFlag_SMASH ItemGemAttackEffectCasterEffectFlag = "Smash"
	ItemGemAttackEffectCasterEffectFlag_HOLE1 ItemGemAttackEffectCasterEffectFlag = "Hole1"
	ItemGemAttackEffectCasterEffectFlag_HOLE2 ItemGemAttackEffectCasterEffectFlag = "Hole2"
	ItemGemAttackEffectCasterEffectFlag_HOLE3 ItemGemAttackEffectCasterEffectFlag = "Hole3"
	ItemGemAttackEffectCasterEffectFlag_TARGETHOLE1 ItemGemAttackEffectCasterEffectFlag = "TargetHole1"
	ItemGemAttackEffectCasterEffectFlag_TARGETHOLE2 ItemGemAttackEffectCasterEffectFlag = "TargetHole2"
	ItemGemAttackEffectCasterEffectFlag_TARGETHOLE3 ItemGemAttackEffectCasterEffectFlag = "TargetHole3"
	ItemGemAttackEffectCasterEffectFlag_HORNET ItemGemAttackEffectCasterEffectFlag = "Hornet"
	ItemGemAttackEffectCasterEffectFlag_MORNINGGLORY ItemGemAttackEffectCasterEffectFlag = "MorningGlory"
	ItemGemAttackEffectCasterEffectFlag_CANNOT_RESURRECT ItemGemAttackEffectCasterEffectFlag = "cannot-resurrect"
	ItemGemAttackEffectCasterEffectFlag_ENABLE_GUILD_BATTLE_FIELD ItemGemAttackEffectCasterEffectFlag = "enable-guild-battle-field"
	ItemGemAttackEffectCasterEffectFlag_IMMUNE_LINK ItemGemAttackEffectCasterEffectFlag = "Immune-link"
	ItemGemAttackEffectCasterEffectFlag_GHOSTX0 ItemGemAttackEffectCasterEffectFlag = "GhostX0"
	ItemGemAttackEffectCasterEffectFlag_GHOSTX1 ItemGemAttackEffectCasterEffectFlag = "GhostX1"
	ItemGemAttackEffectCasterEffectFlag_GHOSTX2 ItemGemAttackEffectCasterEffectFlag = "GhostX2"
	ItemGemAttackEffectCasterEffectFlag_GHOSTX3 ItemGemAttackEffectCasterEffectFlag = "GhostX3"
	ItemGemAttackEffectCasterEffectFlag_THORNBUS ItemGemAttackEffectCasterEffectFlag = "Thornbus"
	ItemGemAttackEffectCasterEffectFlag_BLOODBURST ItemGemAttackEffectCasterEffectFlag = "BloodBurst"
	ItemGemAttackEffectCasterEffectFlag_ADVENTMARK1 ItemGemAttackEffectCasterEffectFlag = "AdventMark1"
	ItemGemAttackEffectCasterEffectFlag_ADVENTMARK2 ItemGemAttackEffectCasterEffectFlag = "AdventMark2"
	ItemGemAttackEffectCasterEffectFlag_HYPERMOVE ItemGemAttackEffectCasterEffectFlag = "HyperMove"
	ItemGemAttackEffectCasterEffectFlag_TALISMAN ItemGemAttackEffectCasterEffectFlag = "Talisman"
	ItemGemAttackEffectCasterEffectFlag_SPECTOR01 ItemGemAttackEffectCasterEffectFlag = "Spector01"
	ItemGemAttackEffectCasterEffectFlag_SPECTOR02 ItemGemAttackEffectCasterEffectFlag = "Spector02"
	ItemGemAttackEffectCasterEffectFlag_SPECTOR03 ItemGemAttackEffectCasterEffectFlag = "Spector03"
	ItemGemAttackEffectCasterEffectFlag_PHANTOMSOUL ItemGemAttackEffectCasterEffectFlag = "Phantomsoul"
	ItemGemAttackEffectCasterEffectFlag_BLUESKY ItemGemAttackEffectCasterEffectFlag = "BlueSky"
	ItemGemAttackEffectCasterEffectFlag_EGOAUTOPARRY ItemGemAttackEffectCasterEffectFlag = "EgoAutoParry"
	ItemGemAttackEffectCasterEffectFlag_PIERCE ItemGemAttackEffectCasterEffectFlag = "Pierce"
	ItemGemAttackEffectCasterEffectFlag_BURN ItemGemAttackEffectCasterEffectFlag = "burn"
	ItemGemAttackEffectCasterEffectFlag_ATTACKGLIDE ItemGemAttackEffectCasterEffectFlag = "AttackGlide"
	ItemGemAttackEffectCasterEffectFlag_SECONDGAUGESTOPPED ItemGemAttackEffectCasterEffectFlag = "SecondGaugeStopped"
	ItemGemAttackEffectCasterEffectFlag_BIGBOSSJUMP ItemGemAttackEffectCasterEffectFlag = "BigBossJump"
	ItemGemAttackEffectCasterEffectFlag_BIGBOSSSTATE_1 ItemGemAttackEffectCasterEffectFlag = "BigBossState-1"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_1 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-1"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_2 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-2"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_3 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-3"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_4 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-4"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_5 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-5"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_6 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-6"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_7 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-7"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_8 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-8"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_9 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-9"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_10 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-10"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_11 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-11"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_12 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-12"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_13 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-13"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_14 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-14"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_15 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-15"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_16 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-16"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_17 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-17"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_18 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-18"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_19 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-19"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_20 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-20"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_21 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-21"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_22 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-22"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_23 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-23"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_24 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-24"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_25 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-25"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_26 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-26"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_27 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-27"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_28 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-28"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_29 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-29"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_30 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-30"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_31 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-31"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_32 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-32"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_33 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-33"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_34 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-34"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_35 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-35"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_36 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-36"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_37 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-37"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_38 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-38"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_39 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-39"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_40 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-40"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_41 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-41"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_42 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-42"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_43 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-43"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_44 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-44"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_45 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-45"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_46 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-46"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_47 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-47"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_48 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-48"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_49 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-49"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_50 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-50"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_51 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-51"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_52 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-52"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_53 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-53"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_54 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-54"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_55 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-55"
	ItemGemAttackEffectCasterEffectFlag_JOBSKILLFLAG_56 ItemGemAttackEffectCasterEffectFlag = "JobSkillFlag-56"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_1 ItemGemAttackEffectCasterEffectFlag = "npc-skill-1"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_2 ItemGemAttackEffectCasterEffectFlag = "npc-skill-2"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_3 ItemGemAttackEffectCasterEffectFlag = "npc-skill-3"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_4 ItemGemAttackEffectCasterEffectFlag = "npc-skill-4"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_5 ItemGemAttackEffectCasterEffectFlag = "npc-skill-5"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_6 ItemGemAttackEffectCasterEffectFlag = "npc-skill-6"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_7 ItemGemAttackEffectCasterEffectFlag = "npc-skill-7"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_8 ItemGemAttackEffectCasterEffectFlag = "npc-skill-8"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_9 ItemGemAttackEffectCasterEffectFlag = "npc-skill-9"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_10 ItemGemAttackEffectCasterEffectFlag = "npc-skill-10"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_11 ItemGemAttackEffectCasterEffectFlag = "npc-skill-11"
	ItemGemAttackEffectCasterEffectFlag_NPC_SKILL_12 ItemGemAttackEffectCasterEffectFlag = "npc-skill-12"
	ItemGemAttackEffectCasterEffectFlag_STUN_MISS ItemGemAttackEffectCasterEffectFlag = "stun-miss"
	ItemGemAttackEffectCasterEffectFlag_DOWN_MISS ItemGemAttackEffectCasterEffectFlag = "down-miss"
	ItemGemAttackEffectCasterEffectFlag_STRUGGLE ItemGemAttackEffectCasterEffectFlag = "Struggle"
	ItemGemAttackEffectCasterEffectFlag_BOUTIQUEFREE ItemGemAttackEffectCasterEffectFlag = "boutiquefree"
	ItemGemAttackEffectCasterEffectFlag_TUMBLING_BLOCK ItemGemAttackEffectCasterEffectFlag = "tumbling-block"
	ItemGemAttackEffectCasterEffectFlag_PEACEAREA ItemGemAttackEffectCasterEffectFlag = "PeaceArea"
	ItemGemAttackEffectCasterEffectFlag_PERFECT_DODGED ItemGemAttackEffectCasterEffectFlag = "perfect-dodged"
	ItemGemAttackEffectCasterEffectFlag_KNEEL_MISS ItemGemAttackEffectCasterEffectFlag = "kneel-miss"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_1 ItemGemAttackEffectCasterEffectFlag = "glyph-1"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_2 ItemGemAttackEffectCasterEffectFlag = "glyph-2"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_3 ItemGemAttackEffectCasterEffectFlag = "glyph-3"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_4 ItemGemAttackEffectCasterEffectFlag = "glyph-4"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_5 ItemGemAttackEffectCasterEffectFlag = "glyph-5"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_6 ItemGemAttackEffectCasterEffectFlag = "glyph-6"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_7 ItemGemAttackEffectCasterEffectFlag = "glyph-7"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_8 ItemGemAttackEffectCasterEffectFlag = "glyph-8"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_9 ItemGemAttackEffectCasterEffectFlag = "glyph-9"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_10 ItemGemAttackEffectCasterEffectFlag = "glyph-10"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_11 ItemGemAttackEffectCasterEffectFlag = "glyph-11"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_12 ItemGemAttackEffectCasterEffectFlag = "glyph-12"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_13 ItemGemAttackEffectCasterEffectFlag = "glyph-13"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_14 ItemGemAttackEffectCasterEffectFlag = "glyph-14"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_15 ItemGemAttackEffectCasterEffectFlag = "glyph-15"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_16 ItemGemAttackEffectCasterEffectFlag = "glyph-16"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_17 ItemGemAttackEffectCasterEffectFlag = "glyph-17"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_18 ItemGemAttackEffectCasterEffectFlag = "glyph-18"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_19 ItemGemAttackEffectCasterEffectFlag = "glyph-19"
	ItemGemAttackEffectCasterEffectFlag_GLYPH_20 ItemGemAttackEffectCasterEffectFlag = "glyph-20"
	ItemGemAttackEffectCasterEffectFlag_BREAK_1 ItemGemAttackEffectCasterEffectFlag = "Break-1"
	ItemGemAttackEffectCasterEffectFlag_BREAK_2 ItemGemAttackEffectCasterEffectFlag = "Break-2"
	ItemGemAttackEffectCasterEffectFlag_BREAK_3 ItemGemAttackEffectCasterEffectFlag = "Break-3"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_1 ItemGemAttackEffectCasterEffectFlag = "condition-event-1"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_2 ItemGemAttackEffectCasterEffectFlag = "condition-event-2"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_3 ItemGemAttackEffectCasterEffectFlag = "condition-event-3"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_4 ItemGemAttackEffectCasterEffectFlag = "condition-event-4"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_5 ItemGemAttackEffectCasterEffectFlag = "condition-event-5"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_6 ItemGemAttackEffectCasterEffectFlag = "condition-event-6"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_7 ItemGemAttackEffectCasterEffectFlag = "condition-event-7"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_8 ItemGemAttackEffectCasterEffectFlag = "condition-event-8"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_9 ItemGemAttackEffectCasterEffectFlag = "condition-event-9"
	ItemGemAttackEffectCasterEffectFlag_CONDITION_EVENT_10 ItemGemAttackEffectCasterEffectFlag = "condition-event-10"
	ItemGemAttackEffectCasterEffectFlag_LINKED ItemGemAttackEffectCasterEffectFlag = "linked"
)

func (t *ItemGemAttackEffectCasterEffectFlag) UnmarshalText(text []byte) error {
	*t = ItemGemAttackEffectCasterEffectFlag(string(text))
	return nil
}


// ItemGemSecondAttackEffectSkillResult 枚举类型定义
type ItemGemSecondAttackEffectSkillResult string

const (
	ItemGemSecondAttackEffectSkillResult_NONE ItemGemSecondAttackEffectSkillResult = "none"
	ItemGemSecondAttackEffectSkillResult_HIT ItemGemSecondAttackEffectSkillResult = "hit"
	ItemGemSecondAttackEffectSkillResult_MISS ItemGemSecondAttackEffectSkillResult = "miss"
	ItemGemSecondAttackEffectSkillResult_DODGE ItemGemSecondAttackEffectSkillResult = "dodge"
	ItemGemSecondAttackEffectSkillResult_PARRY ItemGemSecondAttackEffectSkillResult = "parry"
	ItemGemSecondAttackEffectSkillResult_PERFECT_PARRY ItemGemSecondAttackEffectSkillResult = "perfect-parry"
	ItemGemSecondAttackEffectSkillResult_BOUNCE ItemGemSecondAttackEffectSkillResult = "bounce"
	ItemGemSecondAttackEffectSkillResult_COUNTER ItemGemSecondAttackEffectSkillResult = "counter"
	ItemGemSecondAttackEffectSkillResult_CRITICAL_HIT ItemGemSecondAttackEffectSkillResult = "critical-hit"
	ItemGemSecondAttackEffectSkillResult_HIT_CRITICAL_HIT ItemGemSecondAttackEffectSkillResult = "hit-critical-hit"
	ItemGemSecondAttackEffectSkillResult_BACK_HIT_CRITICAL_HIT ItemGemSecondAttackEffectSkillResult = "back-hit-critical-hit"
	ItemGemSecondAttackEffectSkillResult_NOT_HIT ItemGemSecondAttackEffectSkillResult = "not-hit"
	ItemGemSecondAttackEffectSkillResult_ALL ItemGemSecondAttackEffectSkillResult = "all"
	ItemGemSecondAttackEffectSkillResult_HIT_CRITICAL_HIT_PARRY ItemGemSecondAttackEffectSkillResult = "hit-critical-hit-parry"
	ItemGemSecondAttackEffectSkillResult_PARRY_PERFECT_PARRY ItemGemSecondAttackEffectSkillResult = "parry-perfect-parry"
	ItemGemSecondAttackEffectSkillResult_FRONT_HIT_CRITICAL_HIT ItemGemSecondAttackEffectSkillResult = "front-hit-critical-hit"
	ItemGemSecondAttackEffectSkillResult_PARRY_PERFECT_PARRY_COUNTER ItemGemSecondAttackEffectSkillResult = "parry-perfect-parry-counter"
	ItemGemSecondAttackEffectSkillResult_PARRY_PERFECT_PARRY_DODGE ItemGemSecondAttackEffectSkillResult = "parry-perfect-parry-dodge"
	ItemGemSecondAttackEffectSkillResult_PARRY_DODGE ItemGemSecondAttackEffectSkillResult = "parry-dodge"
)

func (t *ItemGemSecondAttackEffectSkillResult) UnmarshalText(text []byte) error {
	*t = ItemGemSecondAttackEffectSkillResult(string(text))
	return nil
}


// ItemGemSecondAttackEffectTargetEffectFlag 枚举类型定义
type ItemGemSecondAttackEffectTargetEffectFlag string

const (
	ItemGemSecondAttackEffectTargetEffectFlag_NONE ItemGemSecondAttackEffectTargetEffectFlag = "none"
	ItemGemSecondAttackEffectTargetEffectFlag_STUN ItemGemSecondAttackEffectTargetEffectFlag = "stun"
	ItemGemSecondAttackEffectTargetEffectFlag_AIRDASH ItemGemSecondAttackEffectTargetEffectFlag = "airdash"
	ItemGemSecondAttackEffectTargetEffectFlag_KNOCKBACK ItemGemSecondAttackEffectTargetEffectFlag = "knockback"
	ItemGemSecondAttackEffectTargetEffectFlag_BIND_PHANTOM ItemGemSecondAttackEffectTargetEffectFlag = "bind-phantom"
	ItemGemSecondAttackEffectTargetEffectFlag_LINK ItemGemSecondAttackEffectTargetEffectFlag = "link"
	ItemGemSecondAttackEffectTargetEffectFlag_DETECTION ItemGemSecondAttackEffectTargetEffectFlag = "detection"
	ItemGemSecondAttackEffectTargetEffectFlag_INTERNAL_INJURY ItemGemSecondAttackEffectTargetEffectFlag = "internal-injury"
	ItemGemSecondAttackEffectTargetEffectFlag_IMMEDIATELY_EXEC ItemGemSecondAttackEffectTargetEffectFlag = "immediately-exec"
	ItemGemSecondAttackEffectTargetEffectFlag_CONCENTRATION ItemGemSecondAttackEffectTargetEffectFlag = "concentration"
	ItemGemSecondAttackEffectTargetEffectFlag_INFINITY_SHOT ItemGemSecondAttackEffectTargetEffectFlag = "infinity-shot"
	ItemGemSecondAttackEffectTargetEffectFlag_DOWN ItemGemSecondAttackEffectTargetEffectFlag = "down"
	ItemGemSecondAttackEffectTargetEffectFlag_SWOON ItemGemSecondAttackEffectTargetEffectFlag = "swoon"
	ItemGemSecondAttackEffectTargetEffectFlag_DEFENCE ItemGemSecondAttackEffectTargetEffectFlag = "defence"
	ItemGemSecondAttackEffectTargetEffectFlag_KNEEL ItemGemSecondAttackEffectTargetEffectFlag = "kneel"
	ItemGemSecondAttackEffectTargetEffectFlag_PROVOCATION ItemGemSecondAttackEffectTargetEffectFlag = "provocation"
	ItemGemSecondAttackEffectTargetEffectFlag_MIDAIR_1 ItemGemSecondAttackEffectTargetEffectFlag = "midair-1"
	ItemGemSecondAttackEffectTargetEffectFlag_MIDAIR_2 ItemGemSecondAttackEffectTargetEffectFlag = "midair-2"
	ItemGemSecondAttackEffectTargetEffectFlag_MIDAIR_3 ItemGemSecondAttackEffectTargetEffectFlag = "midair-3"
	ItemGemSecondAttackEffectTargetEffectFlag_FROSTBITE ItemGemSecondAttackEffectTargetEffectFlag = "frostbite"
	ItemGemSecondAttackEffectTargetEffectFlag_MAGNETIC_SEAL ItemGemSecondAttackEffectTargetEffectFlag = "magnetic-seal"
	ItemGemSecondAttackEffectTargetEffectFlag_FAST_FREEZING ItemGemSecondAttackEffectTargetEffectFlag = "fast-freezing"
	ItemGemSecondAttackEffectTargetEffectFlag_RUPTURE ItemGemSecondAttackEffectTargetEffectFlag = "rupture"
	ItemGemSecondAttackEffectTargetEffectFlag_IMPREGNABILITY ItemGemSecondAttackEffectTargetEffectFlag = "impregnability"
	ItemGemSecondAttackEffectTargetEffectFlag_PRICKBLOOD ItemGemSecondAttackEffectTargetEffectFlag = "prickblood"
	ItemGemSecondAttackEffectTargetEffectFlag_WILDFIRE_1 ItemGemSecondAttackEffectTargetEffectFlag = "wildfire-1"
	ItemGemSecondAttackEffectTargetEffectFlag_WILDFIRE_2 ItemGemSecondAttackEffectTargetEffectFlag = "wildfire-2"
	ItemGemSecondAttackEffectTargetEffectFlag_WILDFIRE_3 ItemGemSecondAttackEffectTargetEffectFlag = "wildfire-3"
	ItemGemSecondAttackEffectTargetEffectFlag_HIDE ItemGemSecondAttackEffectTargetEffectFlag = "hide"
	ItemGemSecondAttackEffectTargetEffectFlag_BURROW ItemGemSecondAttackEffectTargetEffectFlag = "burrow"
	ItemGemSecondAttackEffectTargetEffectFlag_SMOKESCREEN ItemGemSecondAttackEffectTargetEffectFlag = "smokescreen"
	ItemGemSecondAttackEffectTargetEffectFlag_EMBERS ItemGemSecondAttackEffectTargetEffectFlag = "embers"
	ItemGemSecondAttackEffectTargetEffectFlag_POISON ItemGemSecondAttackEffectTargetEffectFlag = "poison"
	ItemGemSecondAttackEffectTargetEffectFlag_APPLIED_POISON ItemGemSecondAttackEffectTargetEffectFlag = "applied-poison"
	ItemGemSecondAttackEffectTargetEffectFlag_SPIDER_WEB ItemGemSecondAttackEffectTargetEffectFlag = "spider-web"
	ItemGemSecondAttackEffectTargetEffectFlag_TIME_BOMB ItemGemSecondAttackEffectTargetEffectFlag = "time-bomb"
	ItemGemSecondAttackEffectTargetEffectFlag_DEFENCE_BLOCK ItemGemSecondAttackEffectTargetEffectFlag = "defence-block"
	ItemGemSecondAttackEffectTargetEffectFlag_DASH_BLOCK ItemGemSecondAttackEffectTargetEffectFlag = "dash-block"
	ItemGemSecondAttackEffectTargetEffectFlag_DEXTERITY ItemGemSecondAttackEffectTargetEffectFlag = "dexterity"
	ItemGemSecondAttackEffectTargetEffectFlag_SOULBLADE_1 ItemGemSecondAttackEffectTargetEffectFlag = "soulblade-1"
	ItemGemSecondAttackEffectTargetEffectFlag_SOULBLADE_2 ItemGemSecondAttackEffectTargetEffectFlag = "soulblade-2"
	ItemGemSecondAttackEffectTargetEffectFlag_SOULBLADE_3 ItemGemSecondAttackEffectTargetEffectFlag = "soulblade-3"
	ItemGemSecondAttackEffectTargetEffectFlag_JOINT ItemGemSecondAttackEffectTargetEffectFlag = "joint"
	ItemGemSecondAttackEffectTargetEffectFlag_FLYDRAGON ItemGemSecondAttackEffectTargetEffectFlag = "flydragon"
	ItemGemSecondAttackEffectTargetEffectFlag_LANDDRAGON ItemGemSecondAttackEffectTargetEffectFlag = "landdragon"
	ItemGemSecondAttackEffectTargetEffectFlag_SILVERWEB_1 ItemGemSecondAttackEffectTargetEffectFlag = "silverweb-1"
	ItemGemSecondAttackEffectTargetEffectFlag_SILVERWEB_2 ItemGemSecondAttackEffectTargetEffectFlag = "silverweb-2"
	ItemGemSecondAttackEffectTargetEffectFlag_JUSTGUARD ItemGemSecondAttackEffectTargetEffectFlag = "justguard"
	ItemGemSecondAttackEffectTargetEffectFlag_FORCE_FLAG_1 ItemGemSecondAttackEffectTargetEffectFlag = "force-flag-1"
	ItemGemSecondAttackEffectTargetEffectFlag_FORCE_FLAG_2 ItemGemSecondAttackEffectTargetEffectFlag = "force-flag-2"
	ItemGemSecondAttackEffectTargetEffectFlag_FORCE_FLAG_3 ItemGemSecondAttackEffectTargetEffectFlag = "force-flag-3"
	ItemGemSecondAttackEffectTargetEffectFlag_CATCHSHIELD ItemGemSecondAttackEffectTargetEffectFlag = "catchshield"
	ItemGemSecondAttackEffectTargetEffectFlag_POUNDSHORT ItemGemSecondAttackEffectTargetEffectFlag = "poundshort"
	ItemGemSecondAttackEffectTargetEffectFlag_AXECHOPSHORT ItemGemSecondAttackEffectTargetEffectFlag = "axechopshort"
	ItemGemSecondAttackEffectTargetEffectFlag_SWINGSTRIKESHORT ItemGemSecondAttackEffectTargetEffectFlag = "swingstrikeshort"
	ItemGemSecondAttackEffectTargetEffectFlag_CHILBLAIN ItemGemSecondAttackEffectTargetEffectFlag = "chilblain"
	ItemGemSecondAttackEffectTargetEffectFlag_FRONTDOWN ItemGemSecondAttackEffectTargetEffectFlag = "frontdown"
	ItemGemSecondAttackEffectTargetEffectFlag_BLEEDING ItemGemSecondAttackEffectTargetEffectFlag = "bleeding"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_1 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-1"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_2 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-2"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_3 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-3"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_4 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-4"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_5 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-5"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_6 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-6"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_7 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-7"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_STATE_8 ItemGemSecondAttackEffectTargetEffectFlag = "npc-state-8"
	ItemGemSecondAttackEffectTargetEffectFlag_HARDWALL_BREAK ItemGemSecondAttackEffectTargetEffectFlag = "hardwall-break"
	ItemGemSecondAttackEffectTargetEffectFlag_REACT_LINK ItemGemSecondAttackEffectTargetEffectFlag = "react-link"
	ItemGemSecondAttackEffectTargetEffectFlag_COUNTER ItemGemSecondAttackEffectTargetEffectFlag = "counter"
	ItemGemSecondAttackEffectTargetEffectFlag_SHADOW ItemGemSecondAttackEffectTargetEffectFlag = "Shadow"
	ItemGemSecondAttackEffectTargetEffectFlag_SHURIKEN ItemGemSecondAttackEffectTargetEffectFlag = "Shuriken"
	ItemGemSecondAttackEffectTargetEffectFlag_INSTANTKICK ItemGemSecondAttackEffectTargetEffectFlag = "Instantkick"
	ItemGemSecondAttackEffectTargetEffectFlag_HYPERKICK ItemGemSecondAttackEffectTargetEffectFlag = "Hyperkick"
	ItemGemSecondAttackEffectTargetEffectFlag_SAVER ItemGemSecondAttackEffectTargetEffectFlag = "Saver"
	ItemGemSecondAttackEffectTargetEffectFlag_HEARTSTAB ItemGemSecondAttackEffectTargetEffectFlag = "HeartStab"
	ItemGemSecondAttackEffectTargetEffectFlag_LEAFDODGE ItemGemSecondAttackEffectTargetEffectFlag = "LeafDodge"
	ItemGemSecondAttackEffectTargetEffectFlag_DRAGONKICK ItemGemSecondAttackEffectTargetEffectFlag = "DragonKick"
	ItemGemSecondAttackEffectTargetEffectFlag_BURSTBLOW ItemGemSecondAttackEffectTargetEffectFlag = "BurstBlow"
	ItemGemSecondAttackEffectTargetEffectFlag_BLOOD ItemGemSecondAttackEffectTargetEffectFlag = "Blood"
	ItemGemSecondAttackEffectTargetEffectFlag_BLOODFULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "BloodFullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_POISON2 ItemGemSecondAttackEffectTargetEffectFlag = "Poison2"
	ItemGemSecondAttackEffectTargetEffectFlag_POISON2FULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "Poison2FullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_TANKINGDRAIN ItemGemSecondAttackEffectTargetEffectFlag = "TankingDrain"
	ItemGemSecondAttackEffectTargetEffectFlag_EMBERFULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "EmberFullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_POISONFULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "PoisonFullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREBIT ItemGemSecondAttackEffectTargetEffectFlag = "FireBit"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREBITFULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "FireBitFullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_ICEBIT ItemGemSecondAttackEffectTargetEffectFlag = "IceBit"
	ItemGemSecondAttackEffectTargetEffectFlag_HOLE ItemGemSecondAttackEffectTargetEffectFlag = "Hole"
	ItemGemSecondAttackEffectTargetEffectFlag_HOLEFULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "HoleFullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_BUBBLE ItemGemSecondAttackEffectTargetEffectFlag = "Bubble"
	ItemGemSecondAttackEffectTargetEffectFlag_SWALLOW ItemGemSecondAttackEffectTargetEffectFlag = "Swallow"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREBIT2 ItemGemSecondAttackEffectTargetEffectFlag = "FireBit2"
	ItemGemSecondAttackEffectTargetEffectFlag_ICEBIT2 ItemGemSecondAttackEffectTargetEffectFlag = "IceBit2"
	ItemGemSecondAttackEffectTargetEffectFlag_ICEBITFULLSTACK ItemGemSecondAttackEffectTargetEffectFlag = "IceBitFullStack"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREWALL1 ItemGemSecondAttackEffectTargetEffectFlag = "FireWall1"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREWALL2 ItemGemSecondAttackEffectTargetEffectFlag = "FireWall2"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREWALL3 ItemGemSecondAttackEffectTargetEffectFlag = "FireWall3"
	ItemGemSecondAttackEffectTargetEffectFlag_FIREWALL4 ItemGemSecondAttackEffectTargetEffectFlag = "FireWall4"
	ItemGemSecondAttackEffectTargetEffectFlag_HIGHKICK ItemGemSecondAttackEffectTargetEffectFlag = "HighKick"
	ItemGemSecondAttackEffectTargetEffectFlag_ABDOMEN ItemGemSecondAttackEffectTargetEffectFlag = "Abdomen"
	ItemGemSecondAttackEffectTargetEffectFlag_SHORTBURST ItemGemSecondAttackEffectTargetEffectFlag = "ShortBurst"
	ItemGemSecondAttackEffectTargetEffectFlag_MARTIALFULLHIT ItemGemSecondAttackEffectTargetEffectFlag = "MartialFullHit"
	ItemGemSecondAttackEffectTargetEffectFlag_SMASH ItemGemSecondAttackEffectTargetEffectFlag = "Smash"
	ItemGemSecondAttackEffectTargetEffectFlag_HOLE1 ItemGemSecondAttackEffectTargetEffectFlag = "Hole1"
	ItemGemSecondAttackEffectTargetEffectFlag_HOLE2 ItemGemSecondAttackEffectTargetEffectFlag = "Hole2"
	ItemGemSecondAttackEffectTargetEffectFlag_HOLE3 ItemGemSecondAttackEffectTargetEffectFlag = "Hole3"
	ItemGemSecondAttackEffectTargetEffectFlag_TARGETHOLE1 ItemGemSecondAttackEffectTargetEffectFlag = "TargetHole1"
	ItemGemSecondAttackEffectTargetEffectFlag_TARGETHOLE2 ItemGemSecondAttackEffectTargetEffectFlag = "TargetHole2"
	ItemGemSecondAttackEffectTargetEffectFlag_TARGETHOLE3 ItemGemSecondAttackEffectTargetEffectFlag = "TargetHole3"
	ItemGemSecondAttackEffectTargetEffectFlag_HORNET ItemGemSecondAttackEffectTargetEffectFlag = "Hornet"
	ItemGemSecondAttackEffectTargetEffectFlag_MORNINGGLORY ItemGemSecondAttackEffectTargetEffectFlag = "MorningGlory"
	ItemGemSecondAttackEffectTargetEffectFlag_CANNOT_RESURRECT ItemGemSecondAttackEffectTargetEffectFlag = "cannot-resurrect"
	ItemGemSecondAttackEffectTargetEffectFlag_ENABLE_GUILD_BATTLE_FIELD ItemGemSecondAttackEffectTargetEffectFlag = "enable-guild-battle-field"
	ItemGemSecondAttackEffectTargetEffectFlag_IMMUNE_LINK ItemGemSecondAttackEffectTargetEffectFlag = "Immune-link"
	ItemGemSecondAttackEffectTargetEffectFlag_GHOSTX0 ItemGemSecondAttackEffectTargetEffectFlag = "GhostX0"
	ItemGemSecondAttackEffectTargetEffectFlag_GHOSTX1 ItemGemSecondAttackEffectTargetEffectFlag = "GhostX1"
	ItemGemSecondAttackEffectTargetEffectFlag_GHOSTX2 ItemGemSecondAttackEffectTargetEffectFlag = "GhostX2"
	ItemGemSecondAttackEffectTargetEffectFlag_GHOSTX3 ItemGemSecondAttackEffectTargetEffectFlag = "GhostX3"
	ItemGemSecondAttackEffectTargetEffectFlag_THORNBUS ItemGemSecondAttackEffectTargetEffectFlag = "Thornbus"
	ItemGemSecondAttackEffectTargetEffectFlag_BLOODBURST ItemGemSecondAttackEffectTargetEffectFlag = "BloodBurst"
	ItemGemSecondAttackEffectTargetEffectFlag_ADVENTMARK1 ItemGemSecondAttackEffectTargetEffectFlag = "AdventMark1"
	ItemGemSecondAttackEffectTargetEffectFlag_ADVENTMARK2 ItemGemSecondAttackEffectTargetEffectFlag = "AdventMark2"
	ItemGemSecondAttackEffectTargetEffectFlag_HYPERMOVE ItemGemSecondAttackEffectTargetEffectFlag = "HyperMove"
	ItemGemSecondAttackEffectTargetEffectFlag_TALISMAN ItemGemSecondAttackEffectTargetEffectFlag = "Talisman"
	ItemGemSecondAttackEffectTargetEffectFlag_SPECTOR01 ItemGemSecondAttackEffectTargetEffectFlag = "Spector01"
	ItemGemSecondAttackEffectTargetEffectFlag_SPECTOR02 ItemGemSecondAttackEffectTargetEffectFlag = "Spector02"
	ItemGemSecondAttackEffectTargetEffectFlag_SPECTOR03 ItemGemSecondAttackEffectTargetEffectFlag = "Spector03"
	ItemGemSecondAttackEffectTargetEffectFlag_PHANTOMSOUL ItemGemSecondAttackEffectTargetEffectFlag = "Phantomsoul"
	ItemGemSecondAttackEffectTargetEffectFlag_BLUESKY ItemGemSecondAttackEffectTargetEffectFlag = "BlueSky"
	ItemGemSecondAttackEffectTargetEffectFlag_EGOAUTOPARRY ItemGemSecondAttackEffectTargetEffectFlag = "EgoAutoParry"
	ItemGemSecondAttackEffectTargetEffectFlag_PIERCE ItemGemSecondAttackEffectTargetEffectFlag = "Pierce"
	ItemGemSecondAttackEffectTargetEffectFlag_BURN ItemGemSecondAttackEffectTargetEffectFlag = "burn"
	ItemGemSecondAttackEffectTargetEffectFlag_ATTACKGLIDE ItemGemSecondAttackEffectTargetEffectFlag = "AttackGlide"
	ItemGemSecondAttackEffectTargetEffectFlag_SECONDGAUGESTOPPED ItemGemSecondAttackEffectTargetEffectFlag = "SecondGaugeStopped"
	ItemGemSecondAttackEffectTargetEffectFlag_BIGBOSSJUMP ItemGemSecondAttackEffectTargetEffectFlag = "BigBossJump"
	ItemGemSecondAttackEffectTargetEffectFlag_BIGBOSSSTATE_1 ItemGemSecondAttackEffectTargetEffectFlag = "BigBossState-1"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_1 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-1"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_2 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-2"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_3 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-3"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_4 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-4"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_5 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-5"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_6 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-6"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_7 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-7"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_8 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-8"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_9 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-9"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_10 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-10"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_11 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-11"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_12 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-12"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_13 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-13"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_14 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-14"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_15 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-15"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_16 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-16"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_17 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-17"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_18 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-18"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_19 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-19"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_20 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-20"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_21 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-21"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_22 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-22"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_23 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-23"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_24 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-24"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_25 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-25"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_26 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-26"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_27 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-27"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_28 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-28"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_29 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-29"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_30 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-30"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_31 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-31"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_32 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-32"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_33 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-33"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_34 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-34"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_35 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-35"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_36 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-36"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_37 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-37"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_38 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-38"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_39 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-39"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_40 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-40"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_41 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-41"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_42 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-42"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_43 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-43"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_44 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-44"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_45 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-45"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_46 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-46"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_47 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-47"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_48 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-48"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_49 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-49"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_50 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-50"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_51 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-51"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_52 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-52"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_53 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-53"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_54 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-54"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_55 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-55"
	ItemGemSecondAttackEffectTargetEffectFlag_JOBSKILLFLAG_56 ItemGemSecondAttackEffectTargetEffectFlag = "JobSkillFlag-56"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_1 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-1"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_2 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-2"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_3 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-3"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_4 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-4"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_5 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-5"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_6 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-6"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_7 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-7"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_8 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-8"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_9 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-9"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_10 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-10"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_11 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-11"
	ItemGemSecondAttackEffectTargetEffectFlag_NPC_SKILL_12 ItemGemSecondAttackEffectTargetEffectFlag = "npc-skill-12"
	ItemGemSecondAttackEffectTargetEffectFlag_STUN_MISS ItemGemSecondAttackEffectTargetEffectFlag = "stun-miss"
	ItemGemSecondAttackEffectTargetEffectFlag_DOWN_MISS ItemGemSecondAttackEffectTargetEffectFlag = "down-miss"
	ItemGemSecondAttackEffectTargetEffectFlag_STRUGGLE ItemGemSecondAttackEffectTargetEffectFlag = "Struggle"
	ItemGemSecondAttackEffectTargetEffectFlag_BOUTIQUEFREE ItemGemSecondAttackEffectTargetEffectFlag = "boutiquefree"
	ItemGemSecondAttackEffectTargetEffectFlag_TUMBLING_BLOCK ItemGemSecondAttackEffectTargetEffectFlag = "tumbling-block"
	ItemGemSecondAttackEffectTargetEffectFlag_PEACEAREA ItemGemSecondAttackEffectTargetEffectFlag = "PeaceArea"
	ItemGemSecondAttackEffectTargetEffectFlag_PERFECT_DODGED ItemGemSecondAttackEffectTargetEffectFlag = "perfect-dodged"
	ItemGemSecondAttackEffectTargetEffectFlag_KNEEL_MISS ItemGemSecondAttackEffectTargetEffectFlag = "kneel-miss"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_1 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-1"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_2 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-2"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_3 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-3"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_4 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-4"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_5 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-5"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_6 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-6"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_7 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-7"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_8 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-8"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_9 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-9"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_10 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-10"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_11 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-11"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_12 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-12"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_13 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-13"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_14 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-14"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_15 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-15"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_16 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-16"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_17 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-17"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_18 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-18"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_19 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-19"
	ItemGemSecondAttackEffectTargetEffectFlag_GLYPH_20 ItemGemSecondAttackEffectTargetEffectFlag = "glyph-20"
	ItemGemSecondAttackEffectTargetEffectFlag_BREAK_1 ItemGemSecondAttackEffectTargetEffectFlag = "Break-1"
	ItemGemSecondAttackEffectTargetEffectFlag_BREAK_2 ItemGemSecondAttackEffectTargetEffectFlag = "Break-2"
	ItemGemSecondAttackEffectTargetEffectFlag_BREAK_3 ItemGemSecondAttackEffectTargetEffectFlag = "Break-3"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_1 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-1"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_2 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-2"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_3 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-3"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_4 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-4"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_5 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-5"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_6 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-6"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_7 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-7"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_8 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-8"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_9 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-9"
	ItemGemSecondAttackEffectTargetEffectFlag_CONDITION_EVENT_10 ItemGemSecondAttackEffectTargetEffectFlag = "condition-event-10"
	ItemGemSecondAttackEffectTargetEffectFlag_LINKED ItemGemSecondAttackEffectTargetEffectFlag = "linked"
)

func (t *ItemGemSecondAttackEffectTargetEffectFlag) UnmarshalText(text []byte) error {
	*t = ItemGemSecondAttackEffectTargetEffectFlag(string(text))
	return nil
}


// ItemGemSecondAttackEffectCasterEffectFlag 枚举类型定义
type ItemGemSecondAttackEffectCasterEffectFlag string

const (
	ItemGemSecondAttackEffectCasterEffectFlag_NONE ItemGemSecondAttackEffectCasterEffectFlag = "none"
	ItemGemSecondAttackEffectCasterEffectFlag_STUN ItemGemSecondAttackEffectCasterEffectFlag = "stun"
	ItemGemSecondAttackEffectCasterEffectFlag_AIRDASH ItemGemSecondAttackEffectCasterEffectFlag = "airdash"
	ItemGemSecondAttackEffectCasterEffectFlag_KNOCKBACK ItemGemSecondAttackEffectCasterEffectFlag = "knockback"
	ItemGemSecondAttackEffectCasterEffectFlag_BIND_PHANTOM ItemGemSecondAttackEffectCasterEffectFlag = "bind-phantom"
	ItemGemSecondAttackEffectCasterEffectFlag_LINK ItemGemSecondAttackEffectCasterEffectFlag = "link"
	ItemGemSecondAttackEffectCasterEffectFlag_DETECTION ItemGemSecondAttackEffectCasterEffectFlag = "detection"
	ItemGemSecondAttackEffectCasterEffectFlag_INTERNAL_INJURY ItemGemSecondAttackEffectCasterEffectFlag = "internal-injury"
	ItemGemSecondAttackEffectCasterEffectFlag_IMMEDIATELY_EXEC ItemGemSecondAttackEffectCasterEffectFlag = "immediately-exec"
	ItemGemSecondAttackEffectCasterEffectFlag_CONCENTRATION ItemGemSecondAttackEffectCasterEffectFlag = "concentration"
	ItemGemSecondAttackEffectCasterEffectFlag_INFINITY_SHOT ItemGemSecondAttackEffectCasterEffectFlag = "infinity-shot"
	ItemGemSecondAttackEffectCasterEffectFlag_DOWN ItemGemSecondAttackEffectCasterEffectFlag = "down"
	ItemGemSecondAttackEffectCasterEffectFlag_SWOON ItemGemSecondAttackEffectCasterEffectFlag = "swoon"
	ItemGemSecondAttackEffectCasterEffectFlag_DEFENCE ItemGemSecondAttackEffectCasterEffectFlag = "defence"
	ItemGemSecondAttackEffectCasterEffectFlag_KNEEL ItemGemSecondAttackEffectCasterEffectFlag = "kneel"
	ItemGemSecondAttackEffectCasterEffectFlag_PROVOCATION ItemGemSecondAttackEffectCasterEffectFlag = "provocation"
	ItemGemSecondAttackEffectCasterEffectFlag_MIDAIR_1 ItemGemSecondAttackEffectCasterEffectFlag = "midair-1"
	ItemGemSecondAttackEffectCasterEffectFlag_MIDAIR_2 ItemGemSecondAttackEffectCasterEffectFlag = "midair-2"
	ItemGemSecondAttackEffectCasterEffectFlag_MIDAIR_3 ItemGemSecondAttackEffectCasterEffectFlag = "midair-3"
	ItemGemSecondAttackEffectCasterEffectFlag_FROSTBITE ItemGemSecondAttackEffectCasterEffectFlag = "frostbite"
	ItemGemSecondAttackEffectCasterEffectFlag_MAGNETIC_SEAL ItemGemSecondAttackEffectCasterEffectFlag = "magnetic-seal"
	ItemGemSecondAttackEffectCasterEffectFlag_FAST_FREEZING ItemGemSecondAttackEffectCasterEffectFlag = "fast-freezing"
	ItemGemSecondAttackEffectCasterEffectFlag_RUPTURE ItemGemSecondAttackEffectCasterEffectFlag = "rupture"
	ItemGemSecondAttackEffectCasterEffectFlag_IMPREGNABILITY ItemGemSecondAttackEffectCasterEffectFlag = "impregnability"
	ItemGemSecondAttackEffectCasterEffectFlag_PRICKBLOOD ItemGemSecondAttackEffectCasterEffectFlag = "prickblood"
	ItemGemSecondAttackEffectCasterEffectFlag_WILDFIRE_1 ItemGemSecondAttackEffectCasterEffectFlag = "wildfire-1"
	ItemGemSecondAttackEffectCasterEffectFlag_WILDFIRE_2 ItemGemSecondAttackEffectCasterEffectFlag = "wildfire-2"
	ItemGemSecondAttackEffectCasterEffectFlag_WILDFIRE_3 ItemGemSecondAttackEffectCasterEffectFlag = "wildfire-3"
	ItemGemSecondAttackEffectCasterEffectFlag_HIDE ItemGemSecondAttackEffectCasterEffectFlag = "hide"
	ItemGemSecondAttackEffectCasterEffectFlag_BURROW ItemGemSecondAttackEffectCasterEffectFlag = "burrow"
	ItemGemSecondAttackEffectCasterEffectFlag_SMOKESCREEN ItemGemSecondAttackEffectCasterEffectFlag = "smokescreen"
	ItemGemSecondAttackEffectCasterEffectFlag_EMBERS ItemGemSecondAttackEffectCasterEffectFlag = "embers"
	ItemGemSecondAttackEffectCasterEffectFlag_POISON ItemGemSecondAttackEffectCasterEffectFlag = "poison"
	ItemGemSecondAttackEffectCasterEffectFlag_APPLIED_POISON ItemGemSecondAttackEffectCasterEffectFlag = "applied-poison"
	ItemGemSecondAttackEffectCasterEffectFlag_SPIDER_WEB ItemGemSecondAttackEffectCasterEffectFlag = "spider-web"
	ItemGemSecondAttackEffectCasterEffectFlag_TIME_BOMB ItemGemSecondAttackEffectCasterEffectFlag = "time-bomb"
	ItemGemSecondAttackEffectCasterEffectFlag_DEFENCE_BLOCK ItemGemSecondAttackEffectCasterEffectFlag = "defence-block"
	ItemGemSecondAttackEffectCasterEffectFlag_DASH_BLOCK ItemGemSecondAttackEffectCasterEffectFlag = "dash-block"
	ItemGemSecondAttackEffectCasterEffectFlag_DEXTERITY ItemGemSecondAttackEffectCasterEffectFlag = "dexterity"
	ItemGemSecondAttackEffectCasterEffectFlag_SOULBLADE_1 ItemGemSecondAttackEffectCasterEffectFlag = "soulblade-1"
	ItemGemSecondAttackEffectCasterEffectFlag_SOULBLADE_2 ItemGemSecondAttackEffectCasterEffectFlag = "soulblade-2"
	ItemGemSecondAttackEffectCasterEffectFlag_SOULBLADE_3 ItemGemSecondAttackEffectCasterEffectFlag = "soulblade-3"
	ItemGemSecondAttackEffectCasterEffectFlag_JOINT ItemGemSecondAttackEffectCasterEffectFlag = "joint"
	ItemGemSecondAttackEffectCasterEffectFlag_FLYDRAGON ItemGemSecondAttackEffectCasterEffectFlag = "flydragon"
	ItemGemSecondAttackEffectCasterEffectFlag_LANDDRAGON ItemGemSecondAttackEffectCasterEffectFlag = "landdragon"
	ItemGemSecondAttackEffectCasterEffectFlag_SILVERWEB_1 ItemGemSecondAttackEffectCasterEffectFlag = "silverweb-1"
	ItemGemSecondAttackEffectCasterEffectFlag_SILVERWEB_2 ItemGemSecondAttackEffectCasterEffectFlag = "silverweb-2"
	ItemGemSecondAttackEffectCasterEffectFlag_JUSTGUARD ItemGemSecondAttackEffectCasterEffectFlag = "justguard"
	ItemGemSecondAttackEffectCasterEffectFlag_FORCE_FLAG_1 ItemGemSecondAttackEffectCasterEffectFlag = "force-flag-1"
	ItemGemSecondAttackEffectCasterEffectFlag_FORCE_FLAG_2 ItemGemSecondAttackEffectCasterEffectFlag = "force-flag-2"
	ItemGemSecondAttackEffectCasterEffectFlag_FORCE_FLAG_3 ItemGemSecondAttackEffectCasterEffectFlag = "force-flag-3"
	ItemGemSecondAttackEffectCasterEffectFlag_CATCHSHIELD ItemGemSecondAttackEffectCasterEffectFlag = "catchshield"
	ItemGemSecondAttackEffectCasterEffectFlag_POUNDSHORT ItemGemSecondAttackEffectCasterEffectFlag = "poundshort"
	ItemGemSecondAttackEffectCasterEffectFlag_AXECHOPSHORT ItemGemSecondAttackEffectCasterEffectFlag = "axechopshort"
	ItemGemSecondAttackEffectCasterEffectFlag_SWINGSTRIKESHORT ItemGemSecondAttackEffectCasterEffectFlag = "swingstrikeshort"
	ItemGemSecondAttackEffectCasterEffectFlag_CHILBLAIN ItemGemSecondAttackEffectCasterEffectFlag = "chilblain"
	ItemGemSecondAttackEffectCasterEffectFlag_FRONTDOWN ItemGemSecondAttackEffectCasterEffectFlag = "frontdown"
	ItemGemSecondAttackEffectCasterEffectFlag_BLEEDING ItemGemSecondAttackEffectCasterEffectFlag = "bleeding"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_1 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-1"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_2 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-2"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_3 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-3"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_4 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-4"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_5 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-5"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_6 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-6"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_7 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-7"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_STATE_8 ItemGemSecondAttackEffectCasterEffectFlag = "npc-state-8"
	ItemGemSecondAttackEffectCasterEffectFlag_HARDWALL_BREAK ItemGemSecondAttackEffectCasterEffectFlag = "hardwall-break"
	ItemGemSecondAttackEffectCasterEffectFlag_REACT_LINK ItemGemSecondAttackEffectCasterEffectFlag = "react-link"
	ItemGemSecondAttackEffectCasterEffectFlag_COUNTER ItemGemSecondAttackEffectCasterEffectFlag = "counter"
	ItemGemSecondAttackEffectCasterEffectFlag_SHADOW ItemGemSecondAttackEffectCasterEffectFlag = "Shadow"
	ItemGemSecondAttackEffectCasterEffectFlag_SHURIKEN ItemGemSecondAttackEffectCasterEffectFlag = "Shuriken"
	ItemGemSecondAttackEffectCasterEffectFlag_INSTANTKICK ItemGemSecondAttackEffectCasterEffectFlag = "Instantkick"
	ItemGemSecondAttackEffectCasterEffectFlag_HYPERKICK ItemGemSecondAttackEffectCasterEffectFlag = "Hyperkick"
	ItemGemSecondAttackEffectCasterEffectFlag_SAVER ItemGemSecondAttackEffectCasterEffectFlag = "Saver"
	ItemGemSecondAttackEffectCasterEffectFlag_HEARTSTAB ItemGemSecondAttackEffectCasterEffectFlag = "HeartStab"
	ItemGemSecondAttackEffectCasterEffectFlag_LEAFDODGE ItemGemSecondAttackEffectCasterEffectFlag = "LeafDodge"
	ItemGemSecondAttackEffectCasterEffectFlag_DRAGONKICK ItemGemSecondAttackEffectCasterEffectFlag = "DragonKick"
	ItemGemSecondAttackEffectCasterEffectFlag_BURSTBLOW ItemGemSecondAttackEffectCasterEffectFlag = "BurstBlow"
	ItemGemSecondAttackEffectCasterEffectFlag_BLOOD ItemGemSecondAttackEffectCasterEffectFlag = "Blood"
	ItemGemSecondAttackEffectCasterEffectFlag_BLOODFULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "BloodFullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_POISON2 ItemGemSecondAttackEffectCasterEffectFlag = "Poison2"
	ItemGemSecondAttackEffectCasterEffectFlag_POISON2FULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "Poison2FullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_TANKINGDRAIN ItemGemSecondAttackEffectCasterEffectFlag = "TankingDrain"
	ItemGemSecondAttackEffectCasterEffectFlag_EMBERFULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "EmberFullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_POISONFULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "PoisonFullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREBIT ItemGemSecondAttackEffectCasterEffectFlag = "FireBit"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREBITFULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "FireBitFullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_ICEBIT ItemGemSecondAttackEffectCasterEffectFlag = "IceBit"
	ItemGemSecondAttackEffectCasterEffectFlag_HOLE ItemGemSecondAttackEffectCasterEffectFlag = "Hole"
	ItemGemSecondAttackEffectCasterEffectFlag_HOLEFULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "HoleFullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_BUBBLE ItemGemSecondAttackEffectCasterEffectFlag = "Bubble"
	ItemGemSecondAttackEffectCasterEffectFlag_SWALLOW ItemGemSecondAttackEffectCasterEffectFlag = "Swallow"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREBIT2 ItemGemSecondAttackEffectCasterEffectFlag = "FireBit2"
	ItemGemSecondAttackEffectCasterEffectFlag_ICEBIT2 ItemGemSecondAttackEffectCasterEffectFlag = "IceBit2"
	ItemGemSecondAttackEffectCasterEffectFlag_ICEBITFULLSTACK ItemGemSecondAttackEffectCasterEffectFlag = "IceBitFullStack"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREWALL1 ItemGemSecondAttackEffectCasterEffectFlag = "FireWall1"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREWALL2 ItemGemSecondAttackEffectCasterEffectFlag = "FireWall2"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREWALL3 ItemGemSecondAttackEffectCasterEffectFlag = "FireWall3"
	ItemGemSecondAttackEffectCasterEffectFlag_FIREWALL4 ItemGemSecondAttackEffectCasterEffectFlag = "FireWall4"
	ItemGemSecondAttackEffectCasterEffectFlag_HIGHKICK ItemGemSecondAttackEffectCasterEffectFlag = "HighKick"
	ItemGemSecondAttackEffectCasterEffectFlag_ABDOMEN ItemGemSecondAttackEffectCasterEffectFlag = "Abdomen"
	ItemGemSecondAttackEffectCasterEffectFlag_SHORTBURST ItemGemSecondAttackEffectCasterEffectFlag = "ShortBurst"
	ItemGemSecondAttackEffectCasterEffectFlag_MARTIALFULLHIT ItemGemSecondAttackEffectCasterEffectFlag = "MartialFullHit"
	ItemGemSecondAttackEffectCasterEffectFlag_SMASH ItemGemSecondAttackEffectCasterEffectFlag = "Smash"
	ItemGemSecondAttackEffectCasterEffectFlag_HOLE1 ItemGemSecondAttackEffectCasterEffectFlag = "Hole1"
	ItemGemSecondAttackEffectCasterEffectFlag_HOLE2 ItemGemSecondAttackEffectCasterEffectFlag = "Hole2"
	ItemGemSecondAttackEffectCasterEffectFlag_HOLE3 ItemGemSecondAttackEffectCasterEffectFlag = "Hole3"
	ItemGemSecondAttackEffectCasterEffectFlag_TARGETHOLE1 ItemGemSecondAttackEffectCasterEffectFlag = "TargetHole1"
	ItemGemSecondAttackEffectCasterEffectFlag_TARGETHOLE2 ItemGemSecondAttackEffectCasterEffectFlag = "TargetHole2"
	ItemGemSecondAttackEffectCasterEffectFlag_TARGETHOLE3 ItemGemSecondAttackEffectCasterEffectFlag = "TargetHole3"
	ItemGemSecondAttackEffectCasterEffectFlag_HORNET ItemGemSecondAttackEffectCasterEffectFlag = "Hornet"
	ItemGemSecondAttackEffectCasterEffectFlag_MORNINGGLORY ItemGemSecondAttackEffectCasterEffectFlag = "MorningGlory"
	ItemGemSecondAttackEffectCasterEffectFlag_CANNOT_RESURRECT ItemGemSecondAttackEffectCasterEffectFlag = "cannot-resurrect"
	ItemGemSecondAttackEffectCasterEffectFlag_ENABLE_GUILD_BATTLE_FIELD ItemGemSecondAttackEffectCasterEffectFlag = "enable-guild-battle-field"
	ItemGemSecondAttackEffectCasterEffectFlag_IMMUNE_LINK ItemGemSecondAttackEffectCasterEffectFlag = "Immune-link"
	ItemGemSecondAttackEffectCasterEffectFlag_GHOSTX0 ItemGemSecondAttackEffectCasterEffectFlag = "GhostX0"
	ItemGemSecondAttackEffectCasterEffectFlag_GHOSTX1 ItemGemSecondAttackEffectCasterEffectFlag = "GhostX1"
	ItemGemSecondAttackEffectCasterEffectFlag_GHOSTX2 ItemGemSecondAttackEffectCasterEffectFlag = "GhostX2"
	ItemGemSecondAttackEffectCasterEffectFlag_GHOSTX3 ItemGemSecondAttackEffectCasterEffectFlag = "GhostX3"
	ItemGemSecondAttackEffectCasterEffectFlag_THORNBUS ItemGemSecondAttackEffectCasterEffectFlag = "Thornbus"
	ItemGemSecondAttackEffectCasterEffectFlag_BLOODBURST ItemGemSecondAttackEffectCasterEffectFlag = "BloodBurst"
	ItemGemSecondAttackEffectCasterEffectFlag_ADVENTMARK1 ItemGemSecondAttackEffectCasterEffectFlag = "AdventMark1"
	ItemGemSecondAttackEffectCasterEffectFlag_ADVENTMARK2 ItemGemSecondAttackEffectCasterEffectFlag = "AdventMark2"
	ItemGemSecondAttackEffectCasterEffectFlag_HYPERMOVE ItemGemSecondAttackEffectCasterEffectFlag = "HyperMove"
	ItemGemSecondAttackEffectCasterEffectFlag_TALISMAN ItemGemSecondAttackEffectCasterEffectFlag = "Talisman"
	ItemGemSecondAttackEffectCasterEffectFlag_SPECTOR01 ItemGemSecondAttackEffectCasterEffectFlag = "Spector01"
	ItemGemSecondAttackEffectCasterEffectFlag_SPECTOR02 ItemGemSecondAttackEffectCasterEffectFlag = "Spector02"
	ItemGemSecondAttackEffectCasterEffectFlag_SPECTOR03 ItemGemSecondAttackEffectCasterEffectFlag = "Spector03"
	ItemGemSecondAttackEffectCasterEffectFlag_PHANTOMSOUL ItemGemSecondAttackEffectCasterEffectFlag = "Phantomsoul"
	ItemGemSecondAttackEffectCasterEffectFlag_BLUESKY ItemGemSecondAttackEffectCasterEffectFlag = "BlueSky"
	ItemGemSecondAttackEffectCasterEffectFlag_EGOAUTOPARRY ItemGemSecondAttackEffectCasterEffectFlag = "EgoAutoParry"
	ItemGemSecondAttackEffectCasterEffectFlag_PIERCE ItemGemSecondAttackEffectCasterEffectFlag = "Pierce"
	ItemGemSecondAttackEffectCasterEffectFlag_BURN ItemGemSecondAttackEffectCasterEffectFlag = "burn"
	ItemGemSecondAttackEffectCasterEffectFlag_ATTACKGLIDE ItemGemSecondAttackEffectCasterEffectFlag = "AttackGlide"
	ItemGemSecondAttackEffectCasterEffectFlag_SECONDGAUGESTOPPED ItemGemSecondAttackEffectCasterEffectFlag = "SecondGaugeStopped"
	ItemGemSecondAttackEffectCasterEffectFlag_BIGBOSSJUMP ItemGemSecondAttackEffectCasterEffectFlag = "BigBossJump"
	ItemGemSecondAttackEffectCasterEffectFlag_BIGBOSSSTATE_1 ItemGemSecondAttackEffectCasterEffectFlag = "BigBossState-1"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_1 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-1"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_2 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-2"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_3 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-3"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_4 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-4"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_5 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-5"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_6 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-6"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_7 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-7"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_8 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-8"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_9 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-9"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_10 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-10"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_11 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-11"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_12 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-12"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_13 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-13"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_14 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-14"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_15 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-15"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_16 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-16"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_17 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-17"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_18 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-18"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_19 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-19"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_20 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-20"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_21 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-21"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_22 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-22"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_23 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-23"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_24 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-24"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_25 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-25"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_26 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-26"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_27 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-27"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_28 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-28"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_29 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-29"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_30 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-30"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_31 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-31"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_32 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-32"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_33 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-33"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_34 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-34"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_35 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-35"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_36 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-36"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_37 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-37"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_38 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-38"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_39 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-39"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_40 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-40"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_41 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-41"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_42 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-42"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_43 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-43"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_44 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-44"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_45 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-45"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_46 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-46"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_47 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-47"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_48 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-48"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_49 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-49"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_50 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-50"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_51 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-51"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_52 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-52"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_53 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-53"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_54 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-54"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_55 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-55"
	ItemGemSecondAttackEffectCasterEffectFlag_JOBSKILLFLAG_56 ItemGemSecondAttackEffectCasterEffectFlag = "JobSkillFlag-56"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_1 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-1"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_2 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-2"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_3 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-3"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_4 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-4"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_5 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-5"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_6 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-6"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_7 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-7"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_8 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-8"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_9 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-9"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_10 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-10"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_11 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-11"
	ItemGemSecondAttackEffectCasterEffectFlag_NPC_SKILL_12 ItemGemSecondAttackEffectCasterEffectFlag = "npc-skill-12"
	ItemGemSecondAttackEffectCasterEffectFlag_STUN_MISS ItemGemSecondAttackEffectCasterEffectFlag = "stun-miss"
	ItemGemSecondAttackEffectCasterEffectFlag_DOWN_MISS ItemGemSecondAttackEffectCasterEffectFlag = "down-miss"
	ItemGemSecondAttackEffectCasterEffectFlag_STRUGGLE ItemGemSecondAttackEffectCasterEffectFlag = "Struggle"
	ItemGemSecondAttackEffectCasterEffectFlag_BOUTIQUEFREE ItemGemSecondAttackEffectCasterEffectFlag = "boutiquefree"
	ItemGemSecondAttackEffectCasterEffectFlag_TUMBLING_BLOCK ItemGemSecondAttackEffectCasterEffectFlag = "tumbling-block"
	ItemGemSecondAttackEffectCasterEffectFlag_PEACEAREA ItemGemSecondAttackEffectCasterEffectFlag = "PeaceArea"
	ItemGemSecondAttackEffectCasterEffectFlag_PERFECT_DODGED ItemGemSecondAttackEffectCasterEffectFlag = "perfect-dodged"
	ItemGemSecondAttackEffectCasterEffectFlag_KNEEL_MISS ItemGemSecondAttackEffectCasterEffectFlag = "kneel-miss"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_1 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-1"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_2 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-2"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_3 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-3"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_4 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-4"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_5 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-5"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_6 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-6"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_7 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-7"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_8 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-8"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_9 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-9"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_10 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-10"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_11 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-11"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_12 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-12"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_13 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-13"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_14 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-14"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_15 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-15"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_16 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-16"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_17 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-17"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_18 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-18"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_19 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-19"
	ItemGemSecondAttackEffectCasterEffectFlag_GLYPH_20 ItemGemSecondAttackEffectCasterEffectFlag = "glyph-20"
	ItemGemSecondAttackEffectCasterEffectFlag_BREAK_1 ItemGemSecondAttackEffectCasterEffectFlag = "Break-1"
	ItemGemSecondAttackEffectCasterEffectFlag_BREAK_2 ItemGemSecondAttackEffectCasterEffectFlag = "Break-2"
	ItemGemSecondAttackEffectCasterEffectFlag_BREAK_3 ItemGemSecondAttackEffectCasterEffectFlag = "Break-3"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_1 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-1"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_2 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-2"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_3 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-3"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_4 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-4"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_5 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-5"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_6 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-6"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_7 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-7"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_8 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-8"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_9 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-9"
	ItemGemSecondAttackEffectCasterEffectFlag_CONDITION_EVENT_10 ItemGemSecondAttackEffectCasterEffectFlag = "condition-event-10"
	ItemGemSecondAttackEffectCasterEffectFlag_LINKED ItemGemSecondAttackEffectCasterEffectFlag = "linked"
)

func (t *ItemGemSecondAttackEffectCasterEffectFlag) UnmarshalText(text []byte) error {
	*t = ItemGemSecondAttackEffectCasterEffectFlag(string(text))
	return nil
}


// ItemAccessory 子结构
type ItemAccessory struct {
	AccessoryType                 ItemAccessoryAccessoryType `bns:"accessory-type;max:0;default:accessory" json:"accessory-type" xml:"accessory-type,attr"`
	NecessaryCostume              string `bns:"necessary-costume;max:0" json:"necessary-costume" xml:"necessary-costume,attr"`
	NecessaryCostumeBrand         string `bns:"necessary-costume-brand;max:0" json:"necessary-costume-brand" xml:"necessary-costume-brand,attr"`
	CannotEquipIdenticalPairs     bool `bns:"cannot-equip-identical-pairs;max:0;default:n" json:"cannot-equip-identical-pairs" xml:"cannot-equip-identical-pairs,attr"`
	GuildUsed                     bool `bns:"guild-used;max:0;default:n" json:"guild-used" xml:"guild-used,attr"`
	ClosetGroupId                 int32 `bns:"closet-group-id;min:-2147483647;default:0" json:"closet-group-id" xml:"closet-group-id,attr"`
	TalkSocial                    string `bns:"talk-social;max:0" json:"talk-social" xml:"talk-social,attr"`
	Skill3                        string `bns:"skill3;max:0" json:"skill3" xml:"skill3,attr"`
	CustomDressDesignState        ItemAccessoryCustomDressDesignState `bns:"custom-dress-design-state;max:0;default:none" json:"custom-dress-design-state" xml:"custom-dress-design-state,attr"`
	HiddenPowerAttach             int16 `bns:"hidden-power-attach;max:32767;default:0" json:"hidden-power-attach" xml:"hidden-power-attach,attr"`
	VehicleDetail                 string `bns:"vehicle-detail;max:0" json:"vehicle-detail" xml:"vehicle-detail,attr"`
	UnsealConsumeItem2            []string `bns:"unseal-consume-item2;repeat:4;max:0" json:"unseal-consume-item2" xml:"unseal-consume-item2,attr"`
	UnsealConsumeItem2StackCount  []int16 `bns:"unseal-consume-item2-stack-count;repeat:4;max:1000;default:0" json:"unseal-consume-item2-stack-count" xml:"unseal-consume-item2-stack-count,attr"`
	ChatUiIcon                    models.Icon `bns:"chat-ui-icon;max:32767" json:"chat-ui-icon" xml:"chat-ui-icon,attr"`
	ThumbnailFrameFx              string `bns:"thumbnail-frame-fx;max:256" json:"thumbnail-frame-fx" xml:"thumbnail-frame-fx,attr"`
	AppearanceItem                string `bns:"appearance-item;max:0" json:"appearance-item" xml:"appearance-item,attr"`
	EnchantGemSlotUsable          []bool `bns:"enchant-gem-slot-usable;repeat:3;max:0;default:n" json:"enchant-gem-slot-usable" xml:"enchant-gem-slot-usable,attr"`
	StarStoneSlotPropWeight       []int16 `bns:"star-stone-slot-prop-weight;repeat:9;max:10000;default:0" json:"star-stone-slot-prop-weight" xml:"star-stone-slot-prop-weight,attr"`
	InitStarStoneSlotCostGroup    string `bns:"init-star-stone-slot-cost-group;max:0" json:"init-star-stone-slot-cost-group" xml:"init-star-stone-slot-cost-group,attr"`
}

// ItemAccessoryAccessoryType 枚举类型定义
type ItemAccessoryAccessoryType string

const (
	ItemAccessoryAccessoryType_ACCESSORY ItemAccessoryAccessoryType = "accessory"
	ItemAccessoryAccessoryType_COSTUME_ATTACH ItemAccessoryAccessoryType = "costume-attach"
	ItemAccessoryAccessoryType_RING ItemAccessoryAccessoryType = "ring"
	ItemAccessoryAccessoryType_EARRING ItemAccessoryAccessoryType = "earring"
	ItemAccessoryAccessoryType_NECKLACE ItemAccessoryAccessoryType = "necklace"
	ItemAccessoryAccessoryType_BELT ItemAccessoryAccessoryType = "belt"
	ItemAccessoryAccessoryType_BRACELET ItemAccessoryAccessoryType = "bracelet"
	ItemAccessoryAccessoryType_SOUL ItemAccessoryAccessoryType = "soul"
	ItemAccessoryAccessoryType_SOUL_2 ItemAccessoryAccessoryType = "soul-2"
	ItemAccessoryAccessoryType_GLOVES ItemAccessoryAccessoryType = "gloves"
	ItemAccessoryAccessoryType_RUNE_1 ItemAccessoryAccessoryType = "rune-1"
	ItemAccessoryAccessoryType_RUNE_2 ItemAccessoryAccessoryType = "rune-2"
	ItemAccessoryAccessoryType_NOVA ItemAccessoryAccessoryType = "nova"
	ItemAccessoryAccessoryType_VEHICLE ItemAccessoryAccessoryType = "vehicle"
	ItemAccessoryAccessoryType_NORMAL_STATE_APPEARANCE ItemAccessoryAccessoryType = "normal-state-appearance"
	ItemAccessoryAccessoryType_IDLE_STATE_APPEARANCE ItemAccessoryAccessoryType = "idle-state-appearance"
	ItemAccessoryAccessoryType_CHATTING_SYMBOL ItemAccessoryAccessoryType = "chatting-symbol"
	ItemAccessoryAccessoryType_PORTRAIT_APPEARANCE ItemAccessoryAccessoryType = "portrait-appearance"
	ItemAccessoryAccessoryType_HYPERMOVE_APPEARANCE ItemAccessoryAccessoryType = "hypermove-appearance"
	ItemAccessoryAccessoryType_NAME_PLATE_APPEARANCE ItemAccessoryAccessoryType = "name-plate-appearance"
	ItemAccessoryAccessoryType_SPEECH_BUBBLE_APPEARANCE ItemAccessoryAccessoryType = "speech-bubble-appearance"
	ItemAccessoryAccessoryType_TALK_SOCIAL ItemAccessoryAccessoryType = "talk-social"
	ItemAccessoryAccessoryType_ARMLET_1 ItemAccessoryAccessoryType = "armlet-1"
	ItemAccessoryAccessoryType_ARMLET_2 ItemAccessoryAccessoryType = "armlet-2"
)

func (t *ItemAccessoryAccessoryType) UnmarshalText(text []byte) error {
	*t = ItemAccessoryAccessoryType(string(text))
	return nil
}


// ItemAccessoryCustomDressDesignState 枚举类型定义
type ItemAccessoryCustomDressDesignState string

const (
	ItemAccessoryCustomDressDesignState_NONE ItemAccessoryCustomDressDesignState = "none"
	ItemAccessoryCustomDressDesignState_DISABLED ItemAccessoryCustomDressDesignState = "disabled"
	ItemAccessoryCustomDressDesignState_ACTIVATED ItemAccessoryCustomDressDesignState = "activated"
)

func (t *ItemAccessoryCustomDressDesignState) UnmarshalText(text []byte) error {
	*t = ItemAccessoryCustomDressDesignState(string(text))
	return nil
}


// ItemEnchant 子结构
type ItemEnchant struct {
	EnchantType               ItemEnchantEnchantType `bns:"enchant-type;required:true;max:0" json:"enchant-type" xml:"enchant-type,attr"`
	TransientEnchantDuration  string `bns:"transient-enchant-duration;max:1800000;default:0" json:"transient-enchant-duration" xml:"transient-enchant-duration,attr"`
	TransientEhchantEffect    []string `bns:"transient-ehchant-effect;repeat:2;max:0" json:"transient-ehchant-effect" xml:"transient-ehchant-effect,attr"`
}

// ItemEnchantEnchantType 枚举类型定义
type ItemEnchantEnchantType string

const (
	ItemEnchantEnchantType_NONE ItemEnchantEnchantType = "none"
	ItemEnchantEnchantType_ENCHANT ItemEnchantEnchantType = "enchant"
	ItemEnchantEnchantType_TRANSIENT_ENCHANT ItemEnchantEnchantType = "transient-enchant"
)

func (t *ItemEnchantEnchantType) UnmarshalText(text []byte) error {
	*t = ItemEnchantEnchantType(string(text))
	return nil
}


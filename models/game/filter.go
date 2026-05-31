package game

import (
	"bnszs-data/models"
)

// Filter 模型
type Filter struct {
	models.Record
	Id                              int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Subject                         string `bns:"subject;max:0" json:"subject" xml:"subject,attr"`
	Target                          string `bns:"target;max:0" json:"target" xml:"target,attr"`
	Subject2                        string `bns:"subject2;max:0" json:"subject2" xml:"subject2,attr"`
	Target2                         string `bns:"target2;max:0" json:"target2" xml:"target2,attr"`
	Description                     string `bns:"description;max:0" json:"description" xml:"description,attr"`
	FilterRace                      FilterRace `bns:"race" json:"race" xml:"race"`
	FilterSex                       FilterSex `bns:"sex" json:"sex" xml:"sex"`
	FilterJob                       FilterJob `bns:"job" json:"job" xml:"job"`
	FilterJobStyle                  FilterJobStyle `bns:"job-style" json:"job-style" xml:"job-style"`
	FilterStance                    FilterStance `bns:"stance" json:"stance" xml:"stance"`
	FilterProp                      FilterProp `bns:"prop" json:"prop" xml:"prop"`
	FilterPropPercent               FilterPropPercent `bns:"prop-percent" json:"prop-percent" xml:"prop-percent"`
	FilterPropFlag                  FilterPropFlag `bns:"prop-flag" json:"prop-flag" xml:"prop-flag"`
	FilterEffectFlag                FilterEffectFlag `bns:"effect-flag" json:"effect-flag" xml:"effect-flag"`
	FilterFaction                   FilterFaction `bns:"faction" json:"faction" xml:"faction"`
	FilterActiveFaction             FilterActiveFaction `bns:"active-faction" json:"active-faction" xml:"active-faction"`
	FilterDeactivatedFaction        FilterDeactivatedFaction `bns:"deactivated-faction" json:"deactivated-faction" xml:"deactivated-faction"`
	FilterFactionReputation         FilterFactionReputation `bns:"faction-reputation" json:"faction-reputation" xml:"faction-reputation"`
	FilterFactionLevel              FilterFactionLevel `bns:"faction-level" json:"faction-level" xml:"faction-level"`
	FilterEffectAttribute           FilterEffectAttribute `bns:"effect-attribute" json:"effect-attribute" xml:"effect-attribute"`
	FilterPc                        FilterPc `bns:"pc" json:"pc" xml:"pc"`
	FilterWeaponType                FilterWeaponType `bns:"weapon-type" json:"weapon-type" xml:"weapon-type"`
	FilterPartyLeader               FilterPartyLeader `bns:"party-leader" json:"party-leader" xml:"party-leader"`
	FilterPartyMember               FilterPartyMember `bns:"party-member" json:"party-member" xml:"party-member"`
	FilterInventory                 FilterInventory `bns:"inventory" json:"inventory" xml:"inventory"`
	FilterFieldItem                 FilterFieldItem `bns:"field-item" json:"field-item" xml:"field-item"`
	FilterNpc                       FilterNpc `bns:"npc" json:"npc" xml:"npc"`
	FilterNotNpc                    FilterNotNpc `bns:"not-npc" json:"not-npc" xml:"not-npc"`
	FilterNpcId                     FilterNpcId `bns:"npc-id" json:"npc-id" xml:"npc-id"`
	FilterNpcConvoy                 FilterNpcConvoy `bns:"npc-convoy" json:"npc-convoy" xml:"npc-convoy"`
	FilterEnv                       FilterEnv `bns:"env" json:"env" xml:"env"`
	FilterEnvId                     FilterEnvId `bns:"env-id" json:"env-id" xml:"env-id"`
	FilterEnvState                  FilterEnvState `bns:"env-state" json:"env-state" xml:"env-state"`
	FilterEnvPrestate               FilterEnvPrestate `bns:"env-prestate" json:"env-prestate" xml:"env-prestate"`
	FilterEnvHpPercent              FilterEnvHpPercent `bns:"env-hp-percent" json:"env-hp-percent" xml:"env-hp-percent"`
	FilterSkill                     FilterSkill `bns:"skill" json:"skill" xml:"skill"`
	FilterSkillId                   FilterSkillId `bns:"skill-id" json:"skill-id" xml:"skill-id"`
	FilterSkill3                    FilterSkill3 `bns:"skill3" json:"skill3" xml:"skill3"`
	FilterSkill3Id                  FilterSkill3Id `bns:"skill3-id" json:"skill3-id" xml:"skill3-id"`
	FilterEffectId                  FilterEffectId `bns:"effect-id" json:"effect-id" xml:"effect-id"`
	FilterEffectStackCount          FilterEffectStackCount `bns:"effect-stack-count" json:"effect-stack-count" xml:"effect-stack-count"`
	FilterQuestComplete             FilterQuestComplete `bns:"quest-complete" json:"quest-complete" xml:"quest-complete"`
	FilterQuestNotComplete          FilterQuestNotComplete `bns:"quest-not-complete" json:"quest-not-complete" xml:"quest-not-complete"`
	FilterActSequence               FilterActSequence `bns:"act-sequence" json:"act-sequence" xml:"act-sequence"`
	FilterSummoned                  FilterSummoned `bns:"summoned" json:"summoned" xml:"summoned"`
	FilterNotSummoned               FilterNotSummoned `bns:"not-summoned" json:"not-summoned" xml:"not-summoned"`
	FilterLinkLaserTerminateReason  FilterLinkLaserTerminateReason `bns:"link-laser-terminate-reason" json:"link-laser-terminate-reason" xml:"link-laser-terminate-reason"`
	FilterContentQuotaCharge        FilterContentQuotaCharge `bns:"content-quota-charge" json:"content-quota-charge" xml:"content-quota-charge"`
	FilterCinematic                 FilterCinematic `bns:"cinematic" json:"cinematic" xml:"cinematic"`
	FilterDungeon                   FilterDungeon `bns:"dungeon" json:"dungeon" xml:"dungeon"`
}

// 指定表名
func (Filter) TableName() string {
	return "FilterData.xml"
}

// 指定版本
func (Filter) TableVersion() string {
	return "3.1"
}


// FilterRace 子结构
type FilterRace struct {
	Value   models.PropSeq `bns:"value;repeat:4;max:0;default:race-none" json:"value" xml:"value,attr"`
	Either  bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterSex 子结构
type FilterSex struct {
	Value   models.PropSeq `bns:"value;repeat:4;max:0;default:sex-none" json:"value" xml:"value,attr"`
	Either  bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterJob 子结构
type FilterJob struct {
	Value   models.PropSeq `bns:"value;repeat:4;max:0;default:job-none" json:"value" xml:"value,attr"`
	Either  bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterJobStyle 子结构
type FilterJobStyle struct {
	Count     int8 `bns:"count;min:1;max:4;default:1" json:"count" xml:"count,attr"`
	Job       models.JobSeq `bns:"job;repeat:4;max:0;default:job-none" json:"job" xml:"job,attr"`
	JobStyle  FilterJobStyleJobStyle `bns:"job-style;repeat:4;max:0;default:base-1" json:"job-style" xml:"job-style,attr"`
	Either    bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterJobStyleJobStyle 枚举类型定义
type FilterJobStyleJobStyle string

const (
	FilterJobStyleJobStyle_BASE_1 FilterJobStyleJobStyle = "base-1"
	FilterJobStyleJobStyle_BASE_2 FilterJobStyleJobStyle = "base-2"
	FilterJobStyleJobStyle_BASE_3 FilterJobStyleJobStyle = "base-3"
	FilterJobStyleJobStyle_BASE_4 FilterJobStyleJobStyle = "base-4"
	FilterJobStyleJobStyle_BASE_5 FilterJobStyleJobStyle = "base-5"
	FilterJobStyleJobStyle_ADVANCED_1 FilterJobStyleJobStyle = "advanced-1"
	FilterJobStyleJobStyle_ADVANCED_2 FilterJobStyleJobStyle = "advanced-2"
	FilterJobStyleJobStyle_ADVANCED_3 FilterJobStyleJobStyle = "advanced-3"
	FilterJobStyleJobStyle_ADVANCED_4 FilterJobStyleJobStyle = "advanced-4"
	FilterJobStyleJobStyle_ADVANCED_5 FilterJobStyleJobStyle = "advanced-5"
)

func (t *FilterJobStyleJobStyle) UnmarshalText(text []byte) error {
	*t = FilterJobStyleJobStyle(string(text))
	return nil
}


// FilterStance 子结构
type FilterStance struct {
	Value   models.PropSeq `bns:"value;repeat:4;max:0;default:stance-none" json:"value" xml:"value,attr"`
	Either  bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterProp 子结构
type FilterProp struct {
	Field  FilterPropField `bns:"field;required:true;max:0" json:"field" xml:"field,attr"`
	Op     FilterPropOp `bns:"op;required:true;max:0" json:"op" xml:"op,attr"`
	Value  int64 `bns:"value;required:true;min:-9223372036854775807;max:9223372036854775807" json:"value" xml:"value,attr"`
}

// FilterPropField 枚举类型定义
type FilterPropField string

const (
	FilterPropField_CREATURE_FIELD_NONE FilterPropField = "creature_field_none"
	FilterPropField_WORLD_ID FilterPropField = "world-id"
	FilterPropField_RACE FilterPropField = "race"
	FilterPropField_SEX FilterPropField = "sex"
	FilterPropField_JOB FilterPropField = "job"
	FilterPropField_JOB_SPECIALIZATION FilterPropField = "job-specialization"
	FilterPropField_APPEARANCE1 FilterPropField = "appearance1"
	FilterPropField_APPEARANCE2 FilterPropField = "appearance2"
	FilterPropField_APPEARANCE3 FilterPropField = "appearance3"
	FilterPropField_APPEARANCE4 FilterPropField = "appearance4"
	FilterPropField_APPEARANCE5 FilterPropField = "appearance5"
	FilterPropField_APPEARANCE6 FilterPropField = "appearance6"
	FilterPropField_APPEARANCE7 FilterPropField = "appearance7"
	FilterPropField_APPEARANCE8 FilterPropField = "appearance8"
	FilterPropField_APPEARANCE9 FilterPropField = "appearance9"
	FilterPropField_APPEARANCE10 FilterPropField = "appearance10"
	FilterPropField_APPEARANCE11 FilterPropField = "appearance11"
	FilterPropField_APPEARANCE12 FilterPropField = "appearance12"
	FilterPropField_APPEARANCE13 FilterPropField = "appearance13"
	FilterPropField_APPEARANCE14 FilterPropField = "appearance14"
	FilterPropField_APPEARANCE15 FilterPropField = "appearance15"
	FilterPropField_APPEARANCE16 FilterPropField = "appearance16"
	FilterPropField_APPEARANCE17 FilterPropField = "appearance17"
	FilterPropField_APPEARANCE18 FilterPropField = "appearance18"
	FilterPropField_APPEARANCE19 FilterPropField = "appearance19"
	FilterPropField_APPEARANCE20 FilterPropField = "appearance20"
	FilterPropField_APPEARANCE21 FilterPropField = "appearance21"
	FilterPropField_APPEARANCE22 FilterPropField = "appearance22"
	FilterPropField_APPEARANCE23 FilterPropField = "appearance23"
	FilterPropField_APPEARANCE24 FilterPropField = "appearance24"
	FilterPropField_APPEARANCE25 FilterPropField = "appearance25"
	FilterPropField_APPEARANCE26 FilterPropField = "appearance26"
	FilterPropField_APPEARANCE27 FilterPropField = "appearance27"
	FilterPropField_APPEARANCE28 FilterPropField = "appearance28"
	FilterPropField_APPEARANCE29 FilterPropField = "appearance29"
	FilterPropField_APPEARANCE30 FilterPropField = "appearance30"
	FilterPropField_APPEARANCE31 FilterPropField = "appearance31"
	FilterPropField_APPEARANCE32 FilterPropField = "appearance32"
	FilterPropField_APPEARANCE33 FilterPropField = "appearance33"
	FilterPropField_APPEARANCE34 FilterPropField = "appearance34"
	FilterPropField_APPEARANCE35 FilterPropField = "appearance35"
	FilterPropField_APPEARANCE36 FilterPropField = "appearance36"
	FilterPropField_APPEARANCE37 FilterPropField = "appearance37"
	FilterPropField_APPEARANCE38 FilterPropField = "appearance38"
	FilterPropField_APPEARANCE39 FilterPropField = "appearance39"
	FilterPropField_APPEARANCE40 FilterPropField = "appearance40"
	FilterPropField_APPEARANCE41 FilterPropField = "appearance41"
	FilterPropField_APPEARANCE42 FilterPropField = "appearance42"
	FilterPropField_APPEARANCE43 FilterPropField = "appearance43"
	FilterPropField_APPEARANCE44 FilterPropField = "appearance44"
	FilterPropField_APPEARANCE45 FilterPropField = "appearance45"
	FilterPropField_APPEARANCE46 FilterPropField = "appearance46"
	FilterPropField_APPEARANCE47 FilterPropField = "appearance47"
	FilterPropField_APPEARANCE48 FilterPropField = "appearance48"
	FilterPropField_APPEARANCE49 FilterPropField = "appearance49"
	FilterPropField_APPEARANCE50 FilterPropField = "appearance50"
	FilterPropField_APPEARANCE51 FilterPropField = "appearance51"
	FilterPropField_APPEARANCE52 FilterPropField = "appearance52"
	FilterPropField_APPEARANCE53 FilterPropField = "appearance53"
	FilterPropField_APPEARANCE54 FilterPropField = "appearance54"
	FilterPropField_APPEARANCE55 FilterPropField = "appearance55"
	FilterPropField_APPEARANCE56 FilterPropField = "appearance56"
	FilterPropField_APPEARANCE57 FilterPropField = "appearance57"
	FilterPropField_APPEARANCE58 FilterPropField = "appearance58"
	FilterPropField_APPEARANCE59 FilterPropField = "appearance59"
	FilterPropField_APPEARANCE60 FilterPropField = "appearance60"
	FilterPropField_APPEARANCE61 FilterPropField = "appearance61"
	FilterPropField_APPEARANCE62 FilterPropField = "appearance62"
	FilterPropField_APPEARANCE63 FilterPropField = "appearance63"
	FilterPropField_APPEARANCE64 FilterPropField = "appearance64"
	FilterPropField_APPEARANCE65 FilterPropField = "appearance65"
	FilterPropField_APPEARANCE66 FilterPropField = "appearance66"
	FilterPropField_APPEARANCE67 FilterPropField = "appearance67"
	FilterPropField_APPEARANCE68 FilterPropField = "appearance68"
	FilterPropField_APPEARANCE69 FilterPropField = "appearance69"
	FilterPropField_APPEARANCE70 FilterPropField = "appearance70"
	FilterPropField_APPEARANCE71 FilterPropField = "appearance71"
	FilterPropField_APPEARANCE72 FilterPropField = "appearance72"
	FilterPropField_APPEARANCE73 FilterPropField = "appearance73"
	FilterPropField_APPEARANCE74 FilterPropField = "appearance74"
	FilterPropField_APPEARANCE75 FilterPropField = "appearance75"
	FilterPropField_APPEARANCE76 FilterPropField = "appearance76"
	FilterPropField_APPEARANCE77 FilterPropField = "appearance77"
	FilterPropField_APPEARANCE78 FilterPropField = "appearance78"
	FilterPropField_APPEARANCE79 FilterPropField = "appearance79"
	FilterPropField_APPEARANCE80 FilterPropField = "appearance80"
	FilterPropField_APPEARANCE81 FilterPropField = "appearance81"
	FilterPropField_APPEARANCE82 FilterPropField = "appearance82"
	FilterPropField_APPEARANCE83 FilterPropField = "appearance83"
	FilterPropField_APPEARANCE84 FilterPropField = "appearance84"
	FilterPropField_APPEARANCE85 FilterPropField = "appearance85"
	FilterPropField_APPEARANCE86 FilterPropField = "appearance86"
	FilterPropField_APPEARANCE87 FilterPropField = "appearance87"
	FilterPropField_APPEARANCE88 FilterPropField = "appearance88"
	FilterPropField_APPEARANCE89 FilterPropField = "appearance89"
	FilterPropField_APPEARANCE90 FilterPropField = "appearance90"
	FilterPropField_APPEARANCE91 FilterPropField = "appearance91"
	FilterPropField_APPEARANCE92 FilterPropField = "appearance92"
	FilterPropField_APPEARANCE93 FilterPropField = "appearance93"
	FilterPropField_APPEARANCE94 FilterPropField = "appearance94"
	FilterPropField_APPEARANCE95 FilterPropField = "appearance95"
	FilterPropField_APPEARANCE96 FilterPropField = "appearance96"
	FilterPropField_NAME FilterPropField = "name"
	FilterPropField_GEO_ZONE FilterPropField = "geo-zone"
	FilterPropField_X FilterPropField = "x"
	FilterPropField_Y FilterPropField = "y"
	FilterPropField_Z FilterPropField = "z"
	FilterPropField_YAW FilterPropField = "yaw"
	FilterPropField_LEVEL FilterPropField = "level"
	FilterPropField_EXP FilterPropField = "exp"
	FilterPropField_MASTERY_LEVEL FilterPropField = "mastery-level"
	FilterPropField_MASTERY_EXP FilterPropField = "mastery-exp"
	FilterPropField_HP FilterPropField = "hp"
	FilterPropField_GUARD_GAUGE FilterPropField = "guard-gauge"
	FilterPropField_MONEY FilterPropField = "money"
	FilterPropField_MONEY_DIFF FilterPropField = "money-diff"
	FilterPropField_FACTION FilterPropField = "faction"
	FilterPropField_FACTION2 FilterPropField = "faction2"
	FilterPropField_GUILD_ID FilterPropField = "guild-id"
	FilterPropField_ACTIVATED_FACTION FilterPropField = "activated-faction"
	FilterPropField_FACTION_REPUTATION FilterPropField = "faction-reputation"
	FilterPropField_ACHIEVEMENT_ID FilterPropField = "achievement-id"
	FilterPropField_ACHIEVEMENT_STEP FilterPropField = "achievement-step"
	FilterPropField_ABILITY_ACHIEVEMENT_ID FilterPropField = "ability-achievement-id"
	FilterPropField_ABILITY_ACHIEVEMENT_STEP FilterPropField = "ability-achievement-step"
	FilterPropField_SP FilterPropField = "sp"
	FilterPropField_SP2 FilterPropField = "sp2"
	FilterPropField_STANCE FilterPropField = "stance"
	FilterPropField_LINK_TARGET FilterPropField = "link-target"
	FilterPropField_LINK_TYPE FilterPropField = "link-type"
	FilterPropField_LINK_STATE FilterPropField = "link-state"
	FilterPropField_LINK_STAGE FilterPropField = "link-stage"
	FilterPropField_TARGET FilterPropField = "target"
	FilterPropField_ACTION_TYPE FilterPropField = "action-type"
	FilterPropField_ACTION_TARGET FilterPropField = "action-target"
	FilterPropField_ADDITIONAL_HP FilterPropField = "additional-hp"
	FilterPropField_ADDITIONAL_HP2 FilterPropField = "additional-hp2"
	FilterPropField_ADDITIONAL_HP3 FilterPropField = "additional-hp3"
	FilterPropField_EFFECT_ATTRIBUTE FilterPropField = "effect-attribute"
	FilterPropField_EFFECT_ATTRIBUTE_2 FilterPropField = "effect-attribute-2"
	FilterPropField_EFFECT_ATTRIBUTE_3 FilterPropField = "effect-attribute-3"
	FilterPropField_IMMUNE_EFFECT_ATTRIBUTE FilterPropField = "immune-effect-attribute"
	FilterPropField_IMMUNE_EFFECT_ATTRIBUTE_2 FilterPropField = "immune-effect-attribute-2"
	FilterPropField_IMMUNE_EFFECT_ATTRIBUTE_3 FilterPropField = "immune-effect-attribute-3"
	FilterPropField_EFFECT_FLAG FilterPropField = "effect-flag"
	FilterPropField_EFFECT_FLAG_2 FilterPropField = "effect-flag-2"
	FilterPropField_EFFECT_FLAG_3 FilterPropField = "effect-flag-3"
	FilterPropField_EFFECT_FLAG_4 FilterPropField = "effect-flag-4"
	FilterPropField_FIELD_ITEM FilterPropField = "field-item"
	FilterPropField_SUMMONED FilterPropField = "summoned"
	FilterPropField_CONVOY_ID FilterPropField = "convoy-id"
	FilterPropField_TOP_CONTRIBUTION_GROUP_ID FilterPropField = "top-contribution-group-id"
	FilterPropField_INVENTORY_SIZE FilterPropField = "inventory-size"
	FilterPropField_DEPOSITORY_SIZE FilterPropField = "depository-size"
	FilterPropField_DEPOSITORY_2_SIZE FilterPropField = "depository-2-size"
	FilterPropField_WARDROBE_SIZE FilterPropField = "wardrobe-size"
	FilterPropField_PREMIUM_DEPOSITORY_SIZE FilterPropField = "premium-depository-size"
	FilterPropField_BUILDER_RIGHT FilterPropField = "builder-right"
	FilterPropField_SURVEY FilterPropField = "survey"
	FilterPropField_STYLE_SCORE FilterPropField = "style-score"
	FilterPropField_IMMUNE_BREAKER_ATTRIBUTE FilterPropField = "immune-breaker-attribute"
	FilterPropField_IMMUNE_BREAKER_COUNT FilterPropField = "immune-breaker-count"
	FilterPropField_FACTION_SCORE FilterPropField = "faction-score"
	FilterPropField_FACTION_KILLED_COUNT FilterPropField = "faction-killed-count"
	FilterPropField_COMBAT_SIDE FilterPropField = "combat-side"
	FilterPropField_DUEL_POINT FilterPropField = "duel-point"
	FilterPropField_PARTY_BATTLE_POINT FilterPropField = "party-battle-point"
	FilterPropField_FIELD_PLAY_POINT FilterPropField = "field-play-point"
	FilterPropField_LIFE_CONTENTS_POINT FilterPropField = "life-contents-point"
	FilterPropField_DUEL_GRADE FilterPropField = "duel-grade"
	FilterPropField_DUEL_GRADE_TYPE FilterPropField = "duel-grade-type"
	FilterPropField_DEAD FilterPropField = "dead"
	FilterPropField_GM_MODE FilterPropField = "gm-mode"
	FilterPropField_GRADE_LEVEL FilterPropField = "grade-level"
	FilterPropField_GRADE_BROADCAST_BENEFIT_1 FilterPropField = "grade-broadcast-benefit-1"
	FilterPropField_GRADE_BROADCAST_BENEFIT_2 FilterPropField = "grade-broadcast-benefit-2"
	FilterPropField_GRADE_BROADCAST_BENEFIT_3 FilterPropField = "grade-broadcast-benefit-3"
	FilterPropField_GRADE_BROADCAST_BENEFIT_4 FilterPropField = "grade-broadcast-benefit-4"
	FilterPropField_GRADE_BROADCAST_BENEFIT_5 FilterPropField = "grade-broadcast-benefit-5"
	FilterPropField_GRADE_BROADCAST_BENEFIT_6 FilterPropField = "grade-broadcast-benefit-6"
	FilterPropField_GRADE_BROADCAST_BENEFIT_7 FilterPropField = "grade-broadcast-benefit-7"
	FilterPropField_GRADE_BROADCAST_BENEFIT_8 FilterPropField = "grade-broadcast-benefit-8"
	FilterPropField_LOGOUT_TIME FilterPropField = "logout-time"
	FilterPropField_INSTANT_HEART_COUNT FilterPropField = "instant-heart-count"
	FilterPropField_HEART_COUNT FilterPropField = "heart-count"
	FilterPropField_SKILL_SCORE FilterPropField = "skill-score"
	FilterPropField_BOUND_RAID_DUNGEON_ID_1 FilterPropField = "bound-raid-dungeon-id-1"
	FilterPropField_BOUND_RAID_DUNGEON_ID_2 FilterPropField = "bound-raid-dungeon-id-2"
	FilterPropField_BOUND_RAID_DUNGEON_ID_3 FilterPropField = "bound-raid-dungeon-id-3"
	FilterPropField_BOUND_RAID_DUNGEON_ID_4 FilterPropField = "bound-raid-dungeon-id-4"
	FilterPropField_BOUND_RAID_DUNGEON_ID_5 FilterPropField = "bound-raid-dungeon-id-5"
	FilterPropField_BOUND_RAID_DUNGEON_ID_6 FilterPropField = "bound-raid-dungeon-id-6"
	FilterPropField_BOUND_RAID_DUNGEON_ID_7 FilterPropField = "bound-raid-dungeon-id-7"
	FilterPropField_BOUND_RAID_DUNGEON_ID_8 FilterPropField = "bound-raid-dungeon-id-8"
	FilterPropField_BOUND_RAID_DUNGEON_ID_9 FilterPropField = "bound-raid-dungeon-id-9"
	FilterPropField_BOUND_RAID_DUNGEON_ID_10 FilterPropField = "bound-raid-dungeon-id-10"
	FilterPropField_BOUND_RAID_DUNGEON_ID_11 FilterPropField = "bound-raid-dungeon-id-11"
	FilterPropField_BOUND_RAID_DUNGEON_ID_12 FilterPropField = "bound-raid-dungeon-id-12"
	FilterPropField_BOUND_RAID_DUNGEON_ID_13 FilterPropField = "bound-raid-dungeon-id-13"
	FilterPropField_BOUND_RAID_DUNGEON_ID_14 FilterPropField = "bound-raid-dungeon-id-14"
	FilterPropField_BOUND_RAID_DUNGEON_ID_15 FilterPropField = "bound-raid-dungeon-id-15"
	FilterPropField_BOUND_RAID_DUNGEON_ID_16 FilterPropField = "bound-raid-dungeon-id-16"
	FilterPropField_BOUND_RAID_DUNGEON_ID_17 FilterPropField = "bound-raid-dungeon-id-17"
	FilterPropField_BOSS_SECOND_GAUGE FilterPropField = "boss-second-gauge"
	FilterPropField_ACCUMULATED_DAMAGE_SLOT_TAO FilterPropField = "accumulated-damage-slot-tao"
	FilterPropField_ACCUMULATED_DAMAGE_SLOT_1 FilterPropField = "accumulated-damage-slot-1"
	FilterPropField_ACCUMULATED_DAMAGE_SLOT_2 FilterPropField = "accumulated-damage-slot-2"
	FilterPropField_ACCUMULATED_DAMAGE_SLOT_3 FilterPropField = "accumulated-damage-slot-3"
	FilterPropField_SKILL_SKIN_ID FilterPropField = "skill-skin-id"
	FilterPropField_PVP_MODE_COOLTIME FilterPropField = "pvp-mode-cooltime"
	FilterPropField_GHOST_TYPE FilterPropField = "ghost-type"
	FilterPropField_CHALLENGE_PARTY_ID FilterPropField = "challenge-party-id"
	FilterPropField_CHALLENGE_PARTY_OUT_TIME FilterPropField = "challenge-party-out-time"
	FilterPropField_ACQUIRED_SKILL_BUILD_UP_POINT FilterPropField = "acquired-skill-build-up-point"
	FilterPropField_USABLE_SKILL_BUILD_UP_POINT FilterPropField = "usable-skill-build-up-point"
	FilterPropField_JOB_STYLE FilterPropField = "job-style"
	FilterPropField_ACCOUNT_EXP_TO_ADD FilterPropField = "account-exp-to-add"
	FilterPropField_ACCOUNT_EXP_ADDED FilterPropField = "account-exp-added"
	FilterPropField_ACCOUNT_EXP_ADDED_TIME FilterPropField = "account-exp-added-time"
	FilterPropField_ACCOUNT_EXP_BY_PC FilterPropField = "account-exp-by-pc"
	FilterPropField_ACCOUNT_LEVEL FilterPropField = "account-level"
	FilterPropField_ACCOUNT_EXP FilterPropField = "account-exp"
	FilterPropField_ACCOUNT_EXP_QUOTA_PER_DAY FilterPropField = "account-exp-quota-per-day"
	FilterPropField_ACCOUNT_EXP_LAST_UPDATE_TIME FilterPropField = "account-exp-last-update-time"
	FilterPropField_ACTIVATED_BADGE_PAGE FilterPropField = "activated-badge-page"
	FilterPropField_EQUIP_BADGE_GEAR_SCORE FilterPropField = "equip-badge-gear-score"
	FilterPropField_COMBAT_MODE FilterPropField = "combat-mode"
	FilterPropField_FALLING FilterPropField = "falling"
	FilterPropField_CONVOY FilterPropField = "convoy"
	FilterPropField_ATTACKABLE FilterPropField = "attackable"
	FilterPropField_CASTING FilterPropField = "casting"
	FilterPropField_IMMUNE_BREAKER_DISABLE FilterPropField = "immune-breaker-disable"
	FilterPropField_NPC_INTERACTIVE FilterPropField = "npc-interactive"
	FilterPropField_NPC_TALKABLE FilterPropField = "npc-talkable"
	FilterPropField_SPECIAL_SKILL_GAUGE_FULL FilterPropField = "special-skill-gauge-full"
	FilterPropField_PVP_MODE FilterPropField = "pvp-mode"
	FilterPropField_BREAK_STATE FilterPropField = "break-state"
	FilterPropField_BREAK_GAUGE_BLOCK_STATE FilterPropField = "break-gauge-block-state"
	FilterPropField_PUBLIC_RESERVE_5 FilterPropField = "public-reserve-5"
	FilterPropField_PUBLIC_RESERVE_6 FilterPropField = "public-reserve-6"
	FilterPropField_PUBLIC_RESERVE_7 FilterPropField = "public-reserve-7"
	FilterPropField_PUBLIC_RESERVE_8 FilterPropField = "public-reserve-8"
	FilterPropField_DETECT_HIDING FilterPropField = "detect-hiding"
	FilterPropField_GUILD_INVITATION_REFUSAL FilterPropField = "guild-invitation-refusal"
	FilterPropField_PVP_SAFE_AREA FilterPropField = "pvp-safe-area"
	FilterPropField_ZONE_MOVE_STATE FilterPropField = "zone-move-state"
	FilterPropField_PRIVATE_RESERVE_5 FilterPropField = "private-reserve-5"
	FilterPropField_PRIVATE_RESERVE_6 FilterPropField = "private-reserve-6"
	FilterPropField_PRIVATE_RESERVE_7 FilterPropField = "private-reserve-7"
	FilterPropField_PRIVATE_RESERVE_8 FilterPropField = "private-reserve-8"
	FilterPropField_SLATE_PAGE FilterPropField = "slate-page"
	FilterPropField_GUILD_POINT FilterPropField = "guild-point"
	FilterPropField_ACTIVATED_VEHICLE_ID FilterPropField = "activated-vehicle-id"
	FilterPropField_BREAK_GAUGE FilterPropField = "break-gauge"
	FilterPropField_BREAK_STATE_COUNT FilterPropField = "break-state-count"
	FilterPropField_PERSONAL_RAID_DUNGEON_1_PROGRESS_STEP FilterPropField = "personal-raid-dungeon-1-progress-step"
	FilterPropField_PERSONAL_RAID_DUNGEON_1_EXPIRATION_TIME FilterPropField = "personal-raid-dungeon-1-expiration-time"
	FilterPropField_PERSONAL_RAID_DUNGEON_2_PROGRESS_STEP FilterPropField = "personal-raid-dungeon-2-progress-step"
	FilterPropField_PERSONAL_RAID_DUNGEON_2_EXPIRATION_TIME FilterPropField = "personal-raid-dungeon-2-expiration-time"
	FilterPropField_PERSONAL_RAID_DUNGEON_3_PROGRESS_STEP FilterPropField = "personal-raid-dungeon-3-progress-step"
	FilterPropField_PERSONAL_RAID_DUNGEON_3_EXPIRATION_TIME FilterPropField = "personal-raid-dungeon-3-expiration-time"
	FilterPropField_LOGIN_RESET_TIME FilterPropField = "login-reset-time"
	FilterPropField_ACTIVATED_GLYPH_PAGE FilterPropField = "activated-glyph-page"
	FilterPropField_ACTIVATED_CARD_COLLECTION_PAGE FilterPropField = "activated-card-collection-page"
	FilterPropField_BLUE_VIRTUAL_CURRENCY_QUOTA FilterPropField = "blue-virtual-currency-quota"
	FilterPropField_BLUE_VIRTUAL_CURRENCY_QUOTA_UPDATE_TIME FilterPropField = "blue-virtual-currency-quota-update-time"
	FilterPropField_BLUE_VIRTUAL_CURRENCY_ADDITIONAL_QUOTA FilterPropField = "blue-virtual-currency-additional-quota"
	FilterPropField_ACTIVATED_RELIC_PAGE FilterPropField = "activated-relic-page"
	FilterPropField_COMBAT_POWER FilterPropField = "combat-power"
	FilterPropField_MAX_COMBAT_POWER_VERSION FilterPropField = "max-combat-power-version"
	FilterPropField_MAX_COMBAT_POWER FilterPropField = "max-combat-power"
	FilterPropField_LEVEL_UP_REWARD FilterPropField = "level-up-reward"
	FilterPropField_MAX_HP FilterPropField = "max-hp"
	FilterPropField_MAX_HP_EQUIP FilterPropField = "max-hp-equip"
	FilterPropField_MAX_GUARD_GAUGE FilterPropField = "max-guard-gauge"
	FilterPropField_MAX_GUARD_GAUGE_EQUIP FilterPropField = "max-guard-gauge-equip"
	FilterPropField_MAX_SP FilterPropField = "max-sp"
	FilterPropField_MAX_SP2 FilterPropField = "max-sp2"
	FilterPropField_SPEED FilterPropField = "speed"
	FilterPropField_VEHICLE_SPEED FilterPropField = "vehicle-speed"
	FilterPropField_MODIFY_CAST_SPEED_PERCENT FilterPropField = "modify-cast-speed-percent"
	FilterPropField_HP_REGEN FilterPropField = "hp-regen"
	FilterPropField_HP_REGEN_EQUIP FilterPropField = "hp-regen-equip"
	FilterPropField_HP_REGEN_COMBAT FilterPropField = "hp-regen-combat"
	FilterPropField_HP_REGEN_COMBAT_EQUIP FilterPropField = "hp-regen-combat-equip"
	FilterPropField_ATTACK_HIT_BASE_PERCENT FilterPropField = "attack-hit-base-percent"
	FilterPropField_ATTACK_HIT_VALUE FilterPropField = "attack-hit-value"
	FilterPropField_ATTACK_HIT_VALUE_EQUIP FilterPropField = "attack-hit-value-equip"
	FilterPropField_ATTACK_PIERCE_BASE_PERCENT FilterPropField = "attack-pierce-base-percent"
	FilterPropField_ATTACK_PARRY_PIERCE_PERCENT FilterPropField = "attack-parry-pierce-percent"
	FilterPropField_ATTACK_PIERCE_VALUE FilterPropField = "attack-pierce-value"
	FilterPropField_ATTACK_PIERCE_VALUE_EQUIP FilterPropField = "attack-pierce-value-equip"
	FilterPropField_ATTACK_CRITICAL_BASE_PERCENT FilterPropField = "attack-critical-base-percent"
	FilterPropField_ATTACK_CRITICAL_DAMAGE_PERCENT FilterPropField = "attack-critical-damage-percent"
	FilterPropField_ATTACK_CRITICAL_VALUE FilterPropField = "attack-critical-value"
	FilterPropField_ATTACK_CRITICAL_VALUE_EQUIP FilterPropField = "attack-critical-value-equip"
	FilterPropField_ATTACK_CRITICAL_DAMAGE_VALUE FilterPropField = "attack-critical-damage-value"
	FilterPropField_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP FilterPropField = "attack-critical-damage-value-equip"
	FilterPropField_DEFEND_CRITICAL_BASE_PERCENT FilterPropField = "defend-critical-base-percent"
	FilterPropField_DEFEND_CRITICAL_DAMAGE_PERCENT FilterPropField = "defend-critical-damage-percent"
	FilterPropField_DEFEND_CRITICAL_VALUE FilterPropField = "defend-critical-value"
	FilterPropField_DEFEND_CRITICAL_VALUE_EQUIP FilterPropField = "defend-critical-value-equip"
	FilterPropField_DEFEND_BOUNCE_PERCENT FilterPropField = "defend-bounce-percent"
	FilterPropField_DEFEND_DODGE_BASE_PERCENT FilterPropField = "defend-dodge-base-percent"
	FilterPropField_DEFEND_DODGE_VALUE FilterPropField = "defend-dodge-value"
	FilterPropField_DEFEND_DODGE_VALUE_EQUIP FilterPropField = "defend-dodge-value-equip"
	FilterPropField_DEFEND_PARRY_BASE_PERCENT FilterPropField = "defend-parry-base-percent"
	FilterPropField_DEFEND_PARRY_VALUE FilterPropField = "defend-parry-value"
	FilterPropField_DEFEND_PARRY_VALUE_EQUIP FilterPropField = "defend-parry-value-equip"
	FilterPropField_DEFEND_PARRY_REDUCE_PERCENT FilterPropField = "defend-parry-reduce-percent"
	FilterPropField_DEFEND_PARRY_REDUCE_DIFF FilterPropField = "defend-parry-reduce-diff"
	FilterPropField_DEFEND_PERFECT_PARRY_BASE_PERCENT FilterPropField = "defend-perfect-parry-base-percent"
	FilterPropField_DEFEND_IMMUNE_BASE_PERCENT FilterPropField = "defend-immune-base-percent"
	FilterPropField_ATTACK_POWER_CREATURE_MIN FilterPropField = "attack-power-creature-min"
	FilterPropField_ATTACK_POWER_CREATURE_MAX FilterPropField = "attack-power-creature-max"
	FilterPropField_ATTACK_POWER_EQUIP_MIN FilterPropField = "attack-power-equip-min"
	FilterPropField_ATTACK_POWER_EQUIP_MAX FilterPropField = "attack-power-equip-max"
	FilterPropField_DEFEND_POWER_CREATURE_VALUE FilterPropField = "defend-power-creature-value"
	FilterPropField_DEFEND_POWER_EQUIP_VALUE FilterPropField = "defend-power-equip-value"
	FilterPropField_DEFEND_RESIST_POWER_CREATURE_VALUE FilterPropField = "defend-resist-power-creature-value"
	FilterPropField_DEFEND_RESIST_POWER_EQUIP_VALUE FilterPropField = "defend-resist-power-equip-value"
	FilterPropField_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT FilterPropField = "defend-physical-damage-reduce-percent"
	FilterPropField_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT FilterPropField = "defend-force-damage-reduce-percent"
	FilterPropField_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attack-damage-modify-percent"
	FilterPropField_ATTACK_DAMAGE_MODIFY_DIFF FilterPropField = "attack-damage-modify-diff"
	FilterPropField_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "defend-damage-modify-percent"
	FilterPropField_DEFEND_DAMAGE_MODIFY_DIFF FilterPropField = "defend-damage-modify-diff"
	FilterPropField_DEFEND_MISS_BASE_PERCENT FilterPropField = "defend-miss-base-percent"
	FilterPropField_ATTACK_STIFF_DURATION_BASE_PERCENT FilterPropField = "attack-stiff-duration-base-percent"
	FilterPropField_ATTACK_STIFF_DURATION_VALUE FilterPropField = "attack-stiff-duration-value"
	FilterPropField_DEFEND_STIFF_DURATION_BASE_PERCENT FilterPropField = "defend-stiff-duration-base-percent"
	FilterPropField_DEFEND_STIFF_DURATION_VALUE FilterPropField = "defend-stiff-duration-value"
	FilterPropField_CAST_DURATION_BASE_PERCENT FilterPropField = "cast-duration-base-percent"
	FilterPropField_CAST_DURATION_VALUE FilterPropField = "cast-duration-value"
	FilterPropField_ATTACK_CONCENTRATE_VALUE FilterPropField = "attack-concentrate-value"
	FilterPropField_ATTACK_CONCENTRATE_VALUE_EQUIP FilterPropField = "attack-concentrate-value-equip"
	FilterPropField_DEFEND_PERFECT_PARRY_REDUCE_PERCENT FilterPropField = "defend-perfect-parry-reduce-percent"
	FilterPropField_DEFEND_COUNTER_REDUCE_PERCENT FilterPropField = "defend-counter-reduce-percent"
	FilterPropField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN FilterPropField = "pve-boss-level-npc-attack-power-creature-min"
	FilterPropField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MAX FilterPropField = "pve-boss-level-npc-attack-power-creature-max"
	FilterPropField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN FilterPropField = "pve-boss-level-npc-attack-power-equip-min"
	FilterPropField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MAX FilterPropField = "pve-boss-level-npc-attack-power-equip-max"
	FilterPropField_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE FilterPropField = "pve-boss-level-npc-defend-power-creature-value"
	FilterPropField_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE FilterPropField = "pve-boss-level-npc-defend-power-equip-value"
	FilterPropField_PVP_ATTACK_POWER_CREATURE_MIN FilterPropField = "pvp-attack-power-creature-min"
	FilterPropField_PVP_ATTACK_POWER_CREATURE_MAX FilterPropField = "pvp-attack-power-creature-max"
	FilterPropField_PVP_ATTACK_POWER_EQUIP_MIN FilterPropField = "pvp-attack-power-equip-min"
	FilterPropField_PVP_ATTACK_POWER_EQUIP_MAX FilterPropField = "pvp-attack-power-equip-max"
	FilterPropField_PVP_DEFEND_POWER_CREATURE_VALUE FilterPropField = "pvp-defend-power-creature-value"
	FilterPropField_PVP_DEFEND_POWER_EQUIP_VALUE FilterPropField = "pvp-defend-power-equip-value"
	FilterPropField_JOB_ABILITY_1 FilterPropField = "job-ability-1"
	FilterPropField_JOB_ABILITY_2 FilterPropField = "job-ability-2"
	FilterPropField_HEAL_POWER_BASE_PERCENT FilterPropField = "heal-power-base-percent"
	FilterPropField_HEAL_POWER_VALUE FilterPropField = "heal-power-value"
	FilterPropField_HEAL_POWER_DIFF FilterPropField = "heal-power-diff"
	FilterPropField_AOE_DEFEND_BASE_PERCENT FilterPropField = "aoe-defend-base-percent"
	FilterPropField_AOE_DEFEND_POWER_VALUE FilterPropField = "aoe-defend-power-value"
	FilterPropField_ABNORMAL_ATTACK_BASE_PERCENT FilterPropField = "abnormal-attack-base-percent"
	FilterPropField_ABNORMAL_ATTACK_POWER_VALUE FilterPropField = "abnormal-attack-power-value"
	FilterPropField_ABNORMAL_ATTACK_POWER_VALUE_EQUIP FilterPropField = "abnormal-attack-power-value-equip"
	FilterPropField_ABNORMAL_DEFEND_BASE_PERCENT FilterPropField = "abnormal-defend-base-percent"
	FilterPropField_ABNORMAL_DEFEND_POWER_VALUE FilterPropField = "abnormal-defend-power-value"
	FilterPropField_HATE_BASE_PERCENT FilterPropField = "hate-base-percent"
	FilterPropField_HATE_POWER_CREATURE_VALUE FilterPropField = "hate-power-creature-value"
	FilterPropField_HATE_POWER_EQUIP_VALUE FilterPropField = "hate-power-equip-value"
	FilterPropField_ADDITIONAL_EXP_DIFF_BY_KILL FilterPropField = "additional-exp-diff-by-kill"
	FilterPropField_ADDITIONAL_EXP_PERCENT_BY_KILL FilterPropField = "additional-exp-percent-by-kill"
	FilterPropField_ADDITIONAL_MASTERY_EXP_DIFF_BY_KILL FilterPropField = "additional-mastery-exp-diff-by-kill"
	FilterPropField_ADDITIONAL_MASTERY_EXP_PERCENT_BY_KILL FilterPropField = "additional-mastery-exp-percent-by-kill"
	FilterPropField_ADDITIONAL_FACTION_SCORE_MAX_PERCENT FilterPropField = "additional-faction-score-max-percent"
	FilterPropField_ADDITIONAL_SEALED_DUNGEON_EXP_DIFF_BY_KILL FilterPropField = "additional-sealed-dungeon-exp-diff-by-kill"
	FilterPropField_ADDITIONAL_SEALED_DUNGEON_EXP_PERCENT_BY_KILL FilterPropField = "additional-sealed-dungeon-exp-percent-by-kill"
	FilterPropField_ATTACK_ATTRIBUTE_VALUE FilterPropField = "attack-attribute-value"
	FilterPropField_ATTACK_ATTRIBUTE_VALUE_EQUIP FilterPropField = "attack-attribute-value-equip"
	FilterPropField_ATTACK_ATTRIBUTE_BASE_PERCENT FilterPropField = "attack-attribute-base-percent"
	FilterPropField_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT FilterPropField = "defend-difficulty-type-damage-reduce-percent"
	FilterPropField_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-1-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-2-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-3-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-4-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-5-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-6-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-7-attack-damage-modify-percent"
	FilterPropField_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-1-defend-damage-modify-percent"
	FilterPropField_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-2-defend-damage-modify-percent"
	FilterPropField_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-3-defend-damage-modify-percent"
	FilterPropField_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-4-defend-damage-modify-percent"
	FilterPropField_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-5-defend-damage-modify-percent"
	FilterPropField_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-6-defend-damage-modify-percent"
	FilterPropField_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "race-type-7-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-1-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-2-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-3-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-4-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-5-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-6-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-7-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-8-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-9-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-10-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-11-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-12-attack-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-1-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-2-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-3-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-4-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-5-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-6-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-7-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-8-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-9-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-10-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-11-defend-damage-modify-percent"
	FilterPropField_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropField = "attribute-type-12-defend-damage-modify-percent"
	FilterPropField_DEFEND_CRITICAL_DAMAGE_VALUE FilterPropField = "defend-critical-damage-value"
	FilterPropField_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP FilterPropField = "defend-critical-damage-value-equip"
	FilterPropField_ATTACK_ABNORMAL_HIT_BASE_PERCENT FilterPropField = "attack-abnormal-hit-base-percent"
	FilterPropField_ATTACK_ABNORMAL_HIT_VALUE FilterPropField = "attack-abnormal-hit-value"
	FilterPropField_ATTACK_ABNORMAL_HIT_EQUIP_VALUE FilterPropField = "attack-abnormal-hit-equip-value"
	FilterPropField_DEFEND_ABNORMAL_RESISTANCE_BASE_PERCENT FilterPropField = "defend-abnormal-resistance-base-percent"
	FilterPropField_DEFEND_ABNORMAL_RESISTANCE_VALUE FilterPropField = "defend-abnormal-resistance-value"
	FilterPropField_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE FilterPropField = "defend-abnormal-resistance-equip-value"
	FilterPropField_INVISIBLE FilterPropField = "invisible"
	FilterPropField_BLOCK_MOVE FilterPropField = "block-move"
	FilterPropField_BLOCK_SKILL FilterPropField = "block-skill"
	FilterPropField_BLOCK_PHYSICAL_SKILL FilterPropField = "block-physical-skill"
	FilterPropField_BLOCK_FORCE_SKILL FilterPropField = "block-force-skill"
	FilterPropField_IMMUNE_DAMAGE FilterPropField = "immune-damage"
	FilterPropField_IMMUNE_DEATH FilterPropField = "immune-death"
	FilterPropField_IMMUNE_DEBUFF FilterPropField = "immune-debuff"
	FilterPropField_EXCEPTION_TARGET FilterPropField = "exception-target"
	FilterPropField_EXCEPTION_DETECT FilterPropField = "exception-detect"
	FilterPropField_EXCEPTION_HOSTILE_TARGET FilterPropField = "exception-hostile-target"
	FilterPropField_IMMUNE_CASTING_DELAY FilterPropField = "immune-casting-delay"
	FilterPropField_BLOCK_DODGE FilterPropField = "block-dodge"
	FilterPropField_BLOCK_BOUNCE FilterPropField = "block-bounce"
	FilterPropField_BLOCK_PARRY FilterPropField = "block-parry"
	FilterPropField_BLOCK_PERFECT_PARRY FilterPropField = "block-perfect-parry"
	FilterPropField_FRONT_PERFECT_PARRY FilterPropField = "front-perfect-parry"
	FilterPropField_BACK_PERFECT_PARRY FilterPropField = "back-perfect-parry"
	FilterPropField_FRONT_BOUNCE FilterPropField = "front-bounce"
	FilterPropField_BACK_BOUNCE FilterPropField = "back-bounce"
	FilterPropField_DEBUG_INVINCIBLE FilterPropField = "debug-invincible"
	FilterPropField_DEBUG_INVISIBLE FilterPropField = "debug-invisible"
	FilterPropField_ABNORMALITY_RESERVE_7 FilterPropField = "abnormality-reserve-7"
	FilterPropField_ABNORMALITY_RESERVE_8 FilterPropField = "abnormality-reserve-8"
	FilterPropField_EQUIP_HAND FilterPropField = "equip-hand"
	FilterPropField_EQUIP_HAND_LEVEL FilterPropField = "equip-hand-level"
	FilterPropField_EQUIP_HAND_APPEARANCE_ITEM FilterPropField = "equip-hand-appearance-item"
	FilterPropField_EQUIP_HAND_APPEARANCE_ITEM_LEVEL FilterPropField = "equip-hand-appearance-item-level"
	FilterPropField_EQUIP_HAND_ALT FilterPropField = "equip-hand-alt"
	FilterPropField_EQUIP_BODY FilterPropField = "equip-body"
	FilterPropField_EQUIP_BODY_GUILD_ID FilterPropField = "equip-body-guild-id"
	FilterPropField_EQUIP_BODY_CUSTOM1 FilterPropField = "equip-body-custom1"
	FilterPropField_EQUIP_BODY_CUSTOM2 FilterPropField = "equip-body-custom2"
	FilterPropField_EQUIP_BODY_CUSTOM3 FilterPropField = "equip-body-custom3"
	FilterPropField_EQUIP_BODY_CUSTOM4 FilterPropField = "equip-body-custom4"
	FilterPropField_EQUIP_BODY_CUSTOM5 FilterPropField = "equip-body-custom5"
	FilterPropField_EQUIP_BODY_CUSTOM6 FilterPropField = "equip-body-custom6"
	FilterPropField_EQUIP_BODY_CUSTOM7 FilterPropField = "equip-body-custom7"
	FilterPropField_EQUIP_BODY_CUSTOM8 FilterPropField = "equip-body-custom8"
	FilterPropField_EQUIP_EAR FilterPropField = "equip-ear"
	FilterPropField_EQUIP_EYE FilterPropField = "equip-eye"
	FilterPropField_EQUIP_EYE_CUSTOM1 FilterPropField = "equip-eye-custom1"
	FilterPropField_EQUIP_EYE_CUSTOM2 FilterPropField = "equip-eye-custom2"
	FilterPropField_EQUIP_EYE_CUSTOM3 FilterPropField = "equip-eye-custom3"
	FilterPropField_EQUIP_HEAD FilterPropField = "equip-head"
	FilterPropField_EQUIP_HEAD_CUSTOM1 FilterPropField = "equip-head-custom1"
	FilterPropField_EQUIP_HEAD_CUSTOM2 FilterPropField = "equip-head-custom2"
	FilterPropField_EQUIP_HEAD_CUSTOM3 FilterPropField = "equip-head-custom3"
	FilterPropField_EQUIP_BODY_ATTACH FilterPropField = "equip-body-attach"
	FilterPropField_EQUIP_BODY_ATTACH_CUSTOM1 FilterPropField = "equip-body-attach-custom1"
	FilterPropField_EQUIP_BODY_ATTACH_CUSTOM2 FilterPropField = "equip-body-attach-custom2"
	FilterPropField_EQUIP_BODY_ATTACH_CUSTOM3 FilterPropField = "equip-body-attach-custom3"
	FilterPropField_EQUIP_WEAPON_GEM FilterPropField = "equip-weapon-gem"
	FilterPropField_EQUIP_PET_1 FilterPropField = "equip-pet-1"
	FilterPropField_EQUIP_PET_1_APPEARANCE_ITEM FilterPropField = "equip-pet-1-appearance-item"
	FilterPropField_EQUIP_PET_2 FilterPropField = "equip-pet-2"
	FilterPropField_EQUIP_PET_2_APPEARANCE_ITEM FilterPropField = "equip-pet-2-appearance-item"
	FilterPropField_EQUIP_BADGE_APPEARANCE_ITEM FilterPropField = "equip-badge-appearance-item"
	FilterPropField_EQUIP_NORMAL_STATE_APPEARANCE FilterPropField = "equip-normal-state-appearance"
	FilterPropField_EQUIP_IDLE_STATE_APPEARANCE FilterPropField = "equip-idle-state-appearance"
	FilterPropField_EQUIP_HYPERMOVE_APPEARANCE FilterPropField = "equip-hypermove-appearance"
	FilterPropField_EQUIP_NAME_PLATE_APPEARANCE FilterPropField = "equip-name-plate-appearance"
	FilterPropField_EQUIP_SPEECH_BUBBLE_APPEARANCE FilterPropField = "equip-speech-bubble-appearance"
	FilterPropField_EQUIP_TALK_SOCIAL_ITEM FilterPropField = "equip-talk-social-item"
	FilterPropField_EQUIP_SOUL_GEM FilterPropField = "equip-soul-gem"
)

func (t *FilterPropField) UnmarshalText(text []byte) error {
	*t = FilterPropField(string(text))
	return nil
}


// FilterPropOp 枚举类型定义
type FilterPropOp string

const (
	FilterPropOp_EQ FilterPropOp = "eq"
	FilterPropOp_NEQ FilterPropOp = "neq"
	FilterPropOp_GT FilterPropOp = "gt"
	FilterPropOp_GE FilterPropOp = "ge"
	FilterPropOp_LT FilterPropOp = "lt"
	FilterPropOp_LE FilterPropOp = "le"
)

func (t *FilterPropOp) UnmarshalText(text []byte) error {
	*t = FilterPropOp(string(text))
	return nil
}


// FilterPropPercent 子结构
type FilterPropPercent struct {
	Field  FilterPropPercentField `bns:"field;required:true;max:0" json:"field" xml:"field,attr"`
	Op     FilterPropPercentOp `bns:"op;required:true;max:0" json:"op" xml:"op,attr"`
	Value  int8 `bns:"value;required:true;max:100" json:"value" xml:"value,attr"`
}

// FilterPropPercentField 枚举类型定义
type FilterPropPercentField string

const (
	FilterPropPercentField_CREATURE_FIELD_NONE FilterPropPercentField = "creature_field_none"
	FilterPropPercentField_WORLD_ID FilterPropPercentField = "world-id"
	FilterPropPercentField_RACE FilterPropPercentField = "race"
	FilterPropPercentField_SEX FilterPropPercentField = "sex"
	FilterPropPercentField_JOB FilterPropPercentField = "job"
	FilterPropPercentField_JOB_SPECIALIZATION FilterPropPercentField = "job-specialization"
	FilterPropPercentField_APPEARANCE1 FilterPropPercentField = "appearance1"
	FilterPropPercentField_APPEARANCE2 FilterPropPercentField = "appearance2"
	FilterPropPercentField_APPEARANCE3 FilterPropPercentField = "appearance3"
	FilterPropPercentField_APPEARANCE4 FilterPropPercentField = "appearance4"
	FilterPropPercentField_APPEARANCE5 FilterPropPercentField = "appearance5"
	FilterPropPercentField_APPEARANCE6 FilterPropPercentField = "appearance6"
	FilterPropPercentField_APPEARANCE7 FilterPropPercentField = "appearance7"
	FilterPropPercentField_APPEARANCE8 FilterPropPercentField = "appearance8"
	FilterPropPercentField_APPEARANCE9 FilterPropPercentField = "appearance9"
	FilterPropPercentField_APPEARANCE10 FilterPropPercentField = "appearance10"
	FilterPropPercentField_APPEARANCE11 FilterPropPercentField = "appearance11"
	FilterPropPercentField_APPEARANCE12 FilterPropPercentField = "appearance12"
	FilterPropPercentField_APPEARANCE13 FilterPropPercentField = "appearance13"
	FilterPropPercentField_APPEARANCE14 FilterPropPercentField = "appearance14"
	FilterPropPercentField_APPEARANCE15 FilterPropPercentField = "appearance15"
	FilterPropPercentField_APPEARANCE16 FilterPropPercentField = "appearance16"
	FilterPropPercentField_APPEARANCE17 FilterPropPercentField = "appearance17"
	FilterPropPercentField_APPEARANCE18 FilterPropPercentField = "appearance18"
	FilterPropPercentField_APPEARANCE19 FilterPropPercentField = "appearance19"
	FilterPropPercentField_APPEARANCE20 FilterPropPercentField = "appearance20"
	FilterPropPercentField_APPEARANCE21 FilterPropPercentField = "appearance21"
	FilterPropPercentField_APPEARANCE22 FilterPropPercentField = "appearance22"
	FilterPropPercentField_APPEARANCE23 FilterPropPercentField = "appearance23"
	FilterPropPercentField_APPEARANCE24 FilterPropPercentField = "appearance24"
	FilterPropPercentField_APPEARANCE25 FilterPropPercentField = "appearance25"
	FilterPropPercentField_APPEARANCE26 FilterPropPercentField = "appearance26"
	FilterPropPercentField_APPEARANCE27 FilterPropPercentField = "appearance27"
	FilterPropPercentField_APPEARANCE28 FilterPropPercentField = "appearance28"
	FilterPropPercentField_APPEARANCE29 FilterPropPercentField = "appearance29"
	FilterPropPercentField_APPEARANCE30 FilterPropPercentField = "appearance30"
	FilterPropPercentField_APPEARANCE31 FilterPropPercentField = "appearance31"
	FilterPropPercentField_APPEARANCE32 FilterPropPercentField = "appearance32"
	FilterPropPercentField_APPEARANCE33 FilterPropPercentField = "appearance33"
	FilterPropPercentField_APPEARANCE34 FilterPropPercentField = "appearance34"
	FilterPropPercentField_APPEARANCE35 FilterPropPercentField = "appearance35"
	FilterPropPercentField_APPEARANCE36 FilterPropPercentField = "appearance36"
	FilterPropPercentField_APPEARANCE37 FilterPropPercentField = "appearance37"
	FilterPropPercentField_APPEARANCE38 FilterPropPercentField = "appearance38"
	FilterPropPercentField_APPEARANCE39 FilterPropPercentField = "appearance39"
	FilterPropPercentField_APPEARANCE40 FilterPropPercentField = "appearance40"
	FilterPropPercentField_APPEARANCE41 FilterPropPercentField = "appearance41"
	FilterPropPercentField_APPEARANCE42 FilterPropPercentField = "appearance42"
	FilterPropPercentField_APPEARANCE43 FilterPropPercentField = "appearance43"
	FilterPropPercentField_APPEARANCE44 FilterPropPercentField = "appearance44"
	FilterPropPercentField_APPEARANCE45 FilterPropPercentField = "appearance45"
	FilterPropPercentField_APPEARANCE46 FilterPropPercentField = "appearance46"
	FilterPropPercentField_APPEARANCE47 FilterPropPercentField = "appearance47"
	FilterPropPercentField_APPEARANCE48 FilterPropPercentField = "appearance48"
	FilterPropPercentField_APPEARANCE49 FilterPropPercentField = "appearance49"
	FilterPropPercentField_APPEARANCE50 FilterPropPercentField = "appearance50"
	FilterPropPercentField_APPEARANCE51 FilterPropPercentField = "appearance51"
	FilterPropPercentField_APPEARANCE52 FilterPropPercentField = "appearance52"
	FilterPropPercentField_APPEARANCE53 FilterPropPercentField = "appearance53"
	FilterPropPercentField_APPEARANCE54 FilterPropPercentField = "appearance54"
	FilterPropPercentField_APPEARANCE55 FilterPropPercentField = "appearance55"
	FilterPropPercentField_APPEARANCE56 FilterPropPercentField = "appearance56"
	FilterPropPercentField_APPEARANCE57 FilterPropPercentField = "appearance57"
	FilterPropPercentField_APPEARANCE58 FilterPropPercentField = "appearance58"
	FilterPropPercentField_APPEARANCE59 FilterPropPercentField = "appearance59"
	FilterPropPercentField_APPEARANCE60 FilterPropPercentField = "appearance60"
	FilterPropPercentField_APPEARANCE61 FilterPropPercentField = "appearance61"
	FilterPropPercentField_APPEARANCE62 FilterPropPercentField = "appearance62"
	FilterPropPercentField_APPEARANCE63 FilterPropPercentField = "appearance63"
	FilterPropPercentField_APPEARANCE64 FilterPropPercentField = "appearance64"
	FilterPropPercentField_APPEARANCE65 FilterPropPercentField = "appearance65"
	FilterPropPercentField_APPEARANCE66 FilterPropPercentField = "appearance66"
	FilterPropPercentField_APPEARANCE67 FilterPropPercentField = "appearance67"
	FilterPropPercentField_APPEARANCE68 FilterPropPercentField = "appearance68"
	FilterPropPercentField_APPEARANCE69 FilterPropPercentField = "appearance69"
	FilterPropPercentField_APPEARANCE70 FilterPropPercentField = "appearance70"
	FilterPropPercentField_APPEARANCE71 FilterPropPercentField = "appearance71"
	FilterPropPercentField_APPEARANCE72 FilterPropPercentField = "appearance72"
	FilterPropPercentField_APPEARANCE73 FilterPropPercentField = "appearance73"
	FilterPropPercentField_APPEARANCE74 FilterPropPercentField = "appearance74"
	FilterPropPercentField_APPEARANCE75 FilterPropPercentField = "appearance75"
	FilterPropPercentField_APPEARANCE76 FilterPropPercentField = "appearance76"
	FilterPropPercentField_APPEARANCE77 FilterPropPercentField = "appearance77"
	FilterPropPercentField_APPEARANCE78 FilterPropPercentField = "appearance78"
	FilterPropPercentField_APPEARANCE79 FilterPropPercentField = "appearance79"
	FilterPropPercentField_APPEARANCE80 FilterPropPercentField = "appearance80"
	FilterPropPercentField_APPEARANCE81 FilterPropPercentField = "appearance81"
	FilterPropPercentField_APPEARANCE82 FilterPropPercentField = "appearance82"
	FilterPropPercentField_APPEARANCE83 FilterPropPercentField = "appearance83"
	FilterPropPercentField_APPEARANCE84 FilterPropPercentField = "appearance84"
	FilterPropPercentField_APPEARANCE85 FilterPropPercentField = "appearance85"
	FilterPropPercentField_APPEARANCE86 FilterPropPercentField = "appearance86"
	FilterPropPercentField_APPEARANCE87 FilterPropPercentField = "appearance87"
	FilterPropPercentField_APPEARANCE88 FilterPropPercentField = "appearance88"
	FilterPropPercentField_APPEARANCE89 FilterPropPercentField = "appearance89"
	FilterPropPercentField_APPEARANCE90 FilterPropPercentField = "appearance90"
	FilterPropPercentField_APPEARANCE91 FilterPropPercentField = "appearance91"
	FilterPropPercentField_APPEARANCE92 FilterPropPercentField = "appearance92"
	FilterPropPercentField_APPEARANCE93 FilterPropPercentField = "appearance93"
	FilterPropPercentField_APPEARANCE94 FilterPropPercentField = "appearance94"
	FilterPropPercentField_APPEARANCE95 FilterPropPercentField = "appearance95"
	FilterPropPercentField_APPEARANCE96 FilterPropPercentField = "appearance96"
	FilterPropPercentField_NAME FilterPropPercentField = "name"
	FilterPropPercentField_GEO_ZONE FilterPropPercentField = "geo-zone"
	FilterPropPercentField_X FilterPropPercentField = "x"
	FilterPropPercentField_Y FilterPropPercentField = "y"
	FilterPropPercentField_Z FilterPropPercentField = "z"
	FilterPropPercentField_YAW FilterPropPercentField = "yaw"
	FilterPropPercentField_LEVEL FilterPropPercentField = "level"
	FilterPropPercentField_EXP FilterPropPercentField = "exp"
	FilterPropPercentField_MASTERY_LEVEL FilterPropPercentField = "mastery-level"
	FilterPropPercentField_MASTERY_EXP FilterPropPercentField = "mastery-exp"
	FilterPropPercentField_HP FilterPropPercentField = "hp"
	FilterPropPercentField_GUARD_GAUGE FilterPropPercentField = "guard-gauge"
	FilterPropPercentField_MONEY FilterPropPercentField = "money"
	FilterPropPercentField_MONEY_DIFF FilterPropPercentField = "money-diff"
	FilterPropPercentField_FACTION FilterPropPercentField = "faction"
	FilterPropPercentField_FACTION2 FilterPropPercentField = "faction2"
	FilterPropPercentField_GUILD_ID FilterPropPercentField = "guild-id"
	FilterPropPercentField_ACTIVATED_FACTION FilterPropPercentField = "activated-faction"
	FilterPropPercentField_FACTION_REPUTATION FilterPropPercentField = "faction-reputation"
	FilterPropPercentField_ACHIEVEMENT_ID FilterPropPercentField = "achievement-id"
	FilterPropPercentField_ACHIEVEMENT_STEP FilterPropPercentField = "achievement-step"
	FilterPropPercentField_ABILITY_ACHIEVEMENT_ID FilterPropPercentField = "ability-achievement-id"
	FilterPropPercentField_ABILITY_ACHIEVEMENT_STEP FilterPropPercentField = "ability-achievement-step"
	FilterPropPercentField_SP FilterPropPercentField = "sp"
	FilterPropPercentField_SP2 FilterPropPercentField = "sp2"
	FilterPropPercentField_STANCE FilterPropPercentField = "stance"
	FilterPropPercentField_LINK_TARGET FilterPropPercentField = "link-target"
	FilterPropPercentField_LINK_TYPE FilterPropPercentField = "link-type"
	FilterPropPercentField_LINK_STATE FilterPropPercentField = "link-state"
	FilterPropPercentField_LINK_STAGE FilterPropPercentField = "link-stage"
	FilterPropPercentField_TARGET FilterPropPercentField = "target"
	FilterPropPercentField_ACTION_TYPE FilterPropPercentField = "action-type"
	FilterPropPercentField_ACTION_TARGET FilterPropPercentField = "action-target"
	FilterPropPercentField_ADDITIONAL_HP FilterPropPercentField = "additional-hp"
	FilterPropPercentField_ADDITIONAL_HP2 FilterPropPercentField = "additional-hp2"
	FilterPropPercentField_ADDITIONAL_HP3 FilterPropPercentField = "additional-hp3"
	FilterPropPercentField_EFFECT_ATTRIBUTE FilterPropPercentField = "effect-attribute"
	FilterPropPercentField_EFFECT_ATTRIBUTE_2 FilterPropPercentField = "effect-attribute-2"
	FilterPropPercentField_EFFECT_ATTRIBUTE_3 FilterPropPercentField = "effect-attribute-3"
	FilterPropPercentField_IMMUNE_EFFECT_ATTRIBUTE FilterPropPercentField = "immune-effect-attribute"
	FilterPropPercentField_IMMUNE_EFFECT_ATTRIBUTE_2 FilterPropPercentField = "immune-effect-attribute-2"
	FilterPropPercentField_IMMUNE_EFFECT_ATTRIBUTE_3 FilterPropPercentField = "immune-effect-attribute-3"
	FilterPropPercentField_EFFECT_FLAG FilterPropPercentField = "effect-flag"
	FilterPropPercentField_EFFECT_FLAG_2 FilterPropPercentField = "effect-flag-2"
	FilterPropPercentField_EFFECT_FLAG_3 FilterPropPercentField = "effect-flag-3"
	FilterPropPercentField_EFFECT_FLAG_4 FilterPropPercentField = "effect-flag-4"
	FilterPropPercentField_FIELD_ITEM FilterPropPercentField = "field-item"
	FilterPropPercentField_SUMMONED FilterPropPercentField = "summoned"
	FilterPropPercentField_CONVOY_ID FilterPropPercentField = "convoy-id"
	FilterPropPercentField_TOP_CONTRIBUTION_GROUP_ID FilterPropPercentField = "top-contribution-group-id"
	FilterPropPercentField_INVENTORY_SIZE FilterPropPercentField = "inventory-size"
	FilterPropPercentField_DEPOSITORY_SIZE FilterPropPercentField = "depository-size"
	FilterPropPercentField_DEPOSITORY_2_SIZE FilterPropPercentField = "depository-2-size"
	FilterPropPercentField_WARDROBE_SIZE FilterPropPercentField = "wardrobe-size"
	FilterPropPercentField_PREMIUM_DEPOSITORY_SIZE FilterPropPercentField = "premium-depository-size"
	FilterPropPercentField_BUILDER_RIGHT FilterPropPercentField = "builder-right"
	FilterPropPercentField_SURVEY FilterPropPercentField = "survey"
	FilterPropPercentField_STYLE_SCORE FilterPropPercentField = "style-score"
	FilterPropPercentField_IMMUNE_BREAKER_ATTRIBUTE FilterPropPercentField = "immune-breaker-attribute"
	FilterPropPercentField_IMMUNE_BREAKER_COUNT FilterPropPercentField = "immune-breaker-count"
	FilterPropPercentField_FACTION_SCORE FilterPropPercentField = "faction-score"
	FilterPropPercentField_FACTION_KILLED_COUNT FilterPropPercentField = "faction-killed-count"
	FilterPropPercentField_COMBAT_SIDE FilterPropPercentField = "combat-side"
	FilterPropPercentField_DUEL_POINT FilterPropPercentField = "duel-point"
	FilterPropPercentField_PARTY_BATTLE_POINT FilterPropPercentField = "party-battle-point"
	FilterPropPercentField_FIELD_PLAY_POINT FilterPropPercentField = "field-play-point"
	FilterPropPercentField_LIFE_CONTENTS_POINT FilterPropPercentField = "life-contents-point"
	FilterPropPercentField_DUEL_GRADE FilterPropPercentField = "duel-grade"
	FilterPropPercentField_DUEL_GRADE_TYPE FilterPropPercentField = "duel-grade-type"
	FilterPropPercentField_DEAD FilterPropPercentField = "dead"
	FilterPropPercentField_GM_MODE FilterPropPercentField = "gm-mode"
	FilterPropPercentField_GRADE_LEVEL FilterPropPercentField = "grade-level"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_1 FilterPropPercentField = "grade-broadcast-benefit-1"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_2 FilterPropPercentField = "grade-broadcast-benefit-2"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_3 FilterPropPercentField = "grade-broadcast-benefit-3"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_4 FilterPropPercentField = "grade-broadcast-benefit-4"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_5 FilterPropPercentField = "grade-broadcast-benefit-5"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_6 FilterPropPercentField = "grade-broadcast-benefit-6"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_7 FilterPropPercentField = "grade-broadcast-benefit-7"
	FilterPropPercentField_GRADE_BROADCAST_BENEFIT_8 FilterPropPercentField = "grade-broadcast-benefit-8"
	FilterPropPercentField_LOGOUT_TIME FilterPropPercentField = "logout-time"
	FilterPropPercentField_INSTANT_HEART_COUNT FilterPropPercentField = "instant-heart-count"
	FilterPropPercentField_HEART_COUNT FilterPropPercentField = "heart-count"
	FilterPropPercentField_SKILL_SCORE FilterPropPercentField = "skill-score"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_1 FilterPropPercentField = "bound-raid-dungeon-id-1"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_2 FilterPropPercentField = "bound-raid-dungeon-id-2"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_3 FilterPropPercentField = "bound-raid-dungeon-id-3"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_4 FilterPropPercentField = "bound-raid-dungeon-id-4"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_5 FilterPropPercentField = "bound-raid-dungeon-id-5"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_6 FilterPropPercentField = "bound-raid-dungeon-id-6"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_7 FilterPropPercentField = "bound-raid-dungeon-id-7"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_8 FilterPropPercentField = "bound-raid-dungeon-id-8"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_9 FilterPropPercentField = "bound-raid-dungeon-id-9"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_10 FilterPropPercentField = "bound-raid-dungeon-id-10"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_11 FilterPropPercentField = "bound-raid-dungeon-id-11"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_12 FilterPropPercentField = "bound-raid-dungeon-id-12"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_13 FilterPropPercentField = "bound-raid-dungeon-id-13"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_14 FilterPropPercentField = "bound-raid-dungeon-id-14"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_15 FilterPropPercentField = "bound-raid-dungeon-id-15"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_16 FilterPropPercentField = "bound-raid-dungeon-id-16"
	FilterPropPercentField_BOUND_RAID_DUNGEON_ID_17 FilterPropPercentField = "bound-raid-dungeon-id-17"
	FilterPropPercentField_BOSS_SECOND_GAUGE FilterPropPercentField = "boss-second-gauge"
	FilterPropPercentField_ACCUMULATED_DAMAGE_SLOT_TAO FilterPropPercentField = "accumulated-damage-slot-tao"
	FilterPropPercentField_ACCUMULATED_DAMAGE_SLOT_1 FilterPropPercentField = "accumulated-damage-slot-1"
	FilterPropPercentField_ACCUMULATED_DAMAGE_SLOT_2 FilterPropPercentField = "accumulated-damage-slot-2"
	FilterPropPercentField_ACCUMULATED_DAMAGE_SLOT_3 FilterPropPercentField = "accumulated-damage-slot-3"
	FilterPropPercentField_SKILL_SKIN_ID FilterPropPercentField = "skill-skin-id"
	FilterPropPercentField_PVP_MODE_COOLTIME FilterPropPercentField = "pvp-mode-cooltime"
	FilterPropPercentField_GHOST_TYPE FilterPropPercentField = "ghost-type"
	FilterPropPercentField_CHALLENGE_PARTY_ID FilterPropPercentField = "challenge-party-id"
	FilterPropPercentField_CHALLENGE_PARTY_OUT_TIME FilterPropPercentField = "challenge-party-out-time"
	FilterPropPercentField_ACQUIRED_SKILL_BUILD_UP_POINT FilterPropPercentField = "acquired-skill-build-up-point"
	FilterPropPercentField_USABLE_SKILL_BUILD_UP_POINT FilterPropPercentField = "usable-skill-build-up-point"
	FilterPropPercentField_JOB_STYLE FilterPropPercentField = "job-style"
	FilterPropPercentField_ACCOUNT_EXP_TO_ADD FilterPropPercentField = "account-exp-to-add"
	FilterPropPercentField_ACCOUNT_EXP_ADDED FilterPropPercentField = "account-exp-added"
	FilterPropPercentField_ACCOUNT_EXP_ADDED_TIME FilterPropPercentField = "account-exp-added-time"
	FilterPropPercentField_ACCOUNT_EXP_BY_PC FilterPropPercentField = "account-exp-by-pc"
	FilterPropPercentField_ACCOUNT_LEVEL FilterPropPercentField = "account-level"
	FilterPropPercentField_ACCOUNT_EXP FilterPropPercentField = "account-exp"
	FilterPropPercentField_ACCOUNT_EXP_QUOTA_PER_DAY FilterPropPercentField = "account-exp-quota-per-day"
	FilterPropPercentField_ACCOUNT_EXP_LAST_UPDATE_TIME FilterPropPercentField = "account-exp-last-update-time"
	FilterPropPercentField_ACTIVATED_BADGE_PAGE FilterPropPercentField = "activated-badge-page"
	FilterPropPercentField_EQUIP_BADGE_GEAR_SCORE FilterPropPercentField = "equip-badge-gear-score"
	FilterPropPercentField_COMBAT_MODE FilterPropPercentField = "combat-mode"
	FilterPropPercentField_FALLING FilterPropPercentField = "falling"
	FilterPropPercentField_CONVOY FilterPropPercentField = "convoy"
	FilterPropPercentField_ATTACKABLE FilterPropPercentField = "attackable"
	FilterPropPercentField_CASTING FilterPropPercentField = "casting"
	FilterPropPercentField_IMMUNE_BREAKER_DISABLE FilterPropPercentField = "immune-breaker-disable"
	FilterPropPercentField_NPC_INTERACTIVE FilterPropPercentField = "npc-interactive"
	FilterPropPercentField_NPC_TALKABLE FilterPropPercentField = "npc-talkable"
	FilterPropPercentField_SPECIAL_SKILL_GAUGE_FULL FilterPropPercentField = "special-skill-gauge-full"
	FilterPropPercentField_PVP_MODE FilterPropPercentField = "pvp-mode"
	FilterPropPercentField_BREAK_STATE FilterPropPercentField = "break-state"
	FilterPropPercentField_BREAK_GAUGE_BLOCK_STATE FilterPropPercentField = "break-gauge-block-state"
	FilterPropPercentField_PUBLIC_RESERVE_5 FilterPropPercentField = "public-reserve-5"
	FilterPropPercentField_PUBLIC_RESERVE_6 FilterPropPercentField = "public-reserve-6"
	FilterPropPercentField_PUBLIC_RESERVE_7 FilterPropPercentField = "public-reserve-7"
	FilterPropPercentField_PUBLIC_RESERVE_8 FilterPropPercentField = "public-reserve-8"
	FilterPropPercentField_DETECT_HIDING FilterPropPercentField = "detect-hiding"
	FilterPropPercentField_GUILD_INVITATION_REFUSAL FilterPropPercentField = "guild-invitation-refusal"
	FilterPropPercentField_PVP_SAFE_AREA FilterPropPercentField = "pvp-safe-area"
	FilterPropPercentField_ZONE_MOVE_STATE FilterPropPercentField = "zone-move-state"
	FilterPropPercentField_PRIVATE_RESERVE_5 FilterPropPercentField = "private-reserve-5"
	FilterPropPercentField_PRIVATE_RESERVE_6 FilterPropPercentField = "private-reserve-6"
	FilterPropPercentField_PRIVATE_RESERVE_7 FilterPropPercentField = "private-reserve-7"
	FilterPropPercentField_PRIVATE_RESERVE_8 FilterPropPercentField = "private-reserve-8"
	FilterPropPercentField_SLATE_PAGE FilterPropPercentField = "slate-page"
	FilterPropPercentField_GUILD_POINT FilterPropPercentField = "guild-point"
	FilterPropPercentField_ACTIVATED_VEHICLE_ID FilterPropPercentField = "activated-vehicle-id"
	FilterPropPercentField_BREAK_GAUGE FilterPropPercentField = "break-gauge"
	FilterPropPercentField_BREAK_STATE_COUNT FilterPropPercentField = "break-state-count"
	FilterPropPercentField_PERSONAL_RAID_DUNGEON_1_PROGRESS_STEP FilterPropPercentField = "personal-raid-dungeon-1-progress-step"
	FilterPropPercentField_PERSONAL_RAID_DUNGEON_1_EXPIRATION_TIME FilterPropPercentField = "personal-raid-dungeon-1-expiration-time"
	FilterPropPercentField_PERSONAL_RAID_DUNGEON_2_PROGRESS_STEP FilterPropPercentField = "personal-raid-dungeon-2-progress-step"
	FilterPropPercentField_PERSONAL_RAID_DUNGEON_2_EXPIRATION_TIME FilterPropPercentField = "personal-raid-dungeon-2-expiration-time"
	FilterPropPercentField_PERSONAL_RAID_DUNGEON_3_PROGRESS_STEP FilterPropPercentField = "personal-raid-dungeon-3-progress-step"
	FilterPropPercentField_PERSONAL_RAID_DUNGEON_3_EXPIRATION_TIME FilterPropPercentField = "personal-raid-dungeon-3-expiration-time"
	FilterPropPercentField_LOGIN_RESET_TIME FilterPropPercentField = "login-reset-time"
	FilterPropPercentField_ACTIVATED_GLYPH_PAGE FilterPropPercentField = "activated-glyph-page"
	FilterPropPercentField_ACTIVATED_CARD_COLLECTION_PAGE FilterPropPercentField = "activated-card-collection-page"
	FilterPropPercentField_BLUE_VIRTUAL_CURRENCY_QUOTA FilterPropPercentField = "blue-virtual-currency-quota"
	FilterPropPercentField_BLUE_VIRTUAL_CURRENCY_QUOTA_UPDATE_TIME FilterPropPercentField = "blue-virtual-currency-quota-update-time"
	FilterPropPercentField_BLUE_VIRTUAL_CURRENCY_ADDITIONAL_QUOTA FilterPropPercentField = "blue-virtual-currency-additional-quota"
	FilterPropPercentField_ACTIVATED_RELIC_PAGE FilterPropPercentField = "activated-relic-page"
	FilterPropPercentField_COMBAT_POWER FilterPropPercentField = "combat-power"
	FilterPropPercentField_MAX_COMBAT_POWER_VERSION FilterPropPercentField = "max-combat-power-version"
	FilterPropPercentField_MAX_COMBAT_POWER FilterPropPercentField = "max-combat-power"
	FilterPropPercentField_LEVEL_UP_REWARD FilterPropPercentField = "level-up-reward"
	FilterPropPercentField_MAX_HP FilterPropPercentField = "max-hp"
	FilterPropPercentField_MAX_HP_EQUIP FilterPropPercentField = "max-hp-equip"
	FilterPropPercentField_MAX_GUARD_GAUGE FilterPropPercentField = "max-guard-gauge"
	FilterPropPercentField_MAX_GUARD_GAUGE_EQUIP FilterPropPercentField = "max-guard-gauge-equip"
	FilterPropPercentField_MAX_SP FilterPropPercentField = "max-sp"
	FilterPropPercentField_MAX_SP2 FilterPropPercentField = "max-sp2"
	FilterPropPercentField_SPEED FilterPropPercentField = "speed"
	FilterPropPercentField_VEHICLE_SPEED FilterPropPercentField = "vehicle-speed"
	FilterPropPercentField_MODIFY_CAST_SPEED_PERCENT FilterPropPercentField = "modify-cast-speed-percent"
	FilterPropPercentField_HP_REGEN FilterPropPercentField = "hp-regen"
	FilterPropPercentField_HP_REGEN_EQUIP FilterPropPercentField = "hp-regen-equip"
	FilterPropPercentField_HP_REGEN_COMBAT FilterPropPercentField = "hp-regen-combat"
	FilterPropPercentField_HP_REGEN_COMBAT_EQUIP FilterPropPercentField = "hp-regen-combat-equip"
	FilterPropPercentField_ATTACK_HIT_BASE_PERCENT FilterPropPercentField = "attack-hit-base-percent"
	FilterPropPercentField_ATTACK_HIT_VALUE FilterPropPercentField = "attack-hit-value"
	FilterPropPercentField_ATTACK_HIT_VALUE_EQUIP FilterPropPercentField = "attack-hit-value-equip"
	FilterPropPercentField_ATTACK_PIERCE_BASE_PERCENT FilterPropPercentField = "attack-pierce-base-percent"
	FilterPropPercentField_ATTACK_PARRY_PIERCE_PERCENT FilterPropPercentField = "attack-parry-pierce-percent"
	FilterPropPercentField_ATTACK_PIERCE_VALUE FilterPropPercentField = "attack-pierce-value"
	FilterPropPercentField_ATTACK_PIERCE_VALUE_EQUIP FilterPropPercentField = "attack-pierce-value-equip"
	FilterPropPercentField_ATTACK_CRITICAL_BASE_PERCENT FilterPropPercentField = "attack-critical-base-percent"
	FilterPropPercentField_ATTACK_CRITICAL_DAMAGE_PERCENT FilterPropPercentField = "attack-critical-damage-percent"
	FilterPropPercentField_ATTACK_CRITICAL_VALUE FilterPropPercentField = "attack-critical-value"
	FilterPropPercentField_ATTACK_CRITICAL_VALUE_EQUIP FilterPropPercentField = "attack-critical-value-equip"
	FilterPropPercentField_ATTACK_CRITICAL_DAMAGE_VALUE FilterPropPercentField = "attack-critical-damage-value"
	FilterPropPercentField_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP FilterPropPercentField = "attack-critical-damage-value-equip"
	FilterPropPercentField_DEFEND_CRITICAL_BASE_PERCENT FilterPropPercentField = "defend-critical-base-percent"
	FilterPropPercentField_DEFEND_CRITICAL_DAMAGE_PERCENT FilterPropPercentField = "defend-critical-damage-percent"
	FilterPropPercentField_DEFEND_CRITICAL_VALUE FilterPropPercentField = "defend-critical-value"
	FilterPropPercentField_DEFEND_CRITICAL_VALUE_EQUIP FilterPropPercentField = "defend-critical-value-equip"
	FilterPropPercentField_DEFEND_BOUNCE_PERCENT FilterPropPercentField = "defend-bounce-percent"
	FilterPropPercentField_DEFEND_DODGE_BASE_PERCENT FilterPropPercentField = "defend-dodge-base-percent"
	FilterPropPercentField_DEFEND_DODGE_VALUE FilterPropPercentField = "defend-dodge-value"
	FilterPropPercentField_DEFEND_DODGE_VALUE_EQUIP FilterPropPercentField = "defend-dodge-value-equip"
	FilterPropPercentField_DEFEND_PARRY_BASE_PERCENT FilterPropPercentField = "defend-parry-base-percent"
	FilterPropPercentField_DEFEND_PARRY_VALUE FilterPropPercentField = "defend-parry-value"
	FilterPropPercentField_DEFEND_PARRY_VALUE_EQUIP FilterPropPercentField = "defend-parry-value-equip"
	FilterPropPercentField_DEFEND_PARRY_REDUCE_PERCENT FilterPropPercentField = "defend-parry-reduce-percent"
	FilterPropPercentField_DEFEND_PARRY_REDUCE_DIFF FilterPropPercentField = "defend-parry-reduce-diff"
	FilterPropPercentField_DEFEND_PERFECT_PARRY_BASE_PERCENT FilterPropPercentField = "defend-perfect-parry-base-percent"
	FilterPropPercentField_DEFEND_IMMUNE_BASE_PERCENT FilterPropPercentField = "defend-immune-base-percent"
	FilterPropPercentField_ATTACK_POWER_CREATURE_MIN FilterPropPercentField = "attack-power-creature-min"
	FilterPropPercentField_ATTACK_POWER_CREATURE_MAX FilterPropPercentField = "attack-power-creature-max"
	FilterPropPercentField_ATTACK_POWER_EQUIP_MIN FilterPropPercentField = "attack-power-equip-min"
	FilterPropPercentField_ATTACK_POWER_EQUIP_MAX FilterPropPercentField = "attack-power-equip-max"
	FilterPropPercentField_DEFEND_POWER_CREATURE_VALUE FilterPropPercentField = "defend-power-creature-value"
	FilterPropPercentField_DEFEND_POWER_EQUIP_VALUE FilterPropPercentField = "defend-power-equip-value"
	FilterPropPercentField_DEFEND_RESIST_POWER_CREATURE_VALUE FilterPropPercentField = "defend-resist-power-creature-value"
	FilterPropPercentField_DEFEND_RESIST_POWER_EQUIP_VALUE FilterPropPercentField = "defend-resist-power-equip-value"
	FilterPropPercentField_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT FilterPropPercentField = "defend-physical-damage-reduce-percent"
	FilterPropPercentField_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT FilterPropPercentField = "defend-force-damage-reduce-percent"
	FilterPropPercentField_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attack-damage-modify-percent"
	FilterPropPercentField_ATTACK_DAMAGE_MODIFY_DIFF FilterPropPercentField = "attack-damage-modify-diff"
	FilterPropPercentField_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "defend-damage-modify-percent"
	FilterPropPercentField_DEFEND_DAMAGE_MODIFY_DIFF FilterPropPercentField = "defend-damage-modify-diff"
	FilterPropPercentField_DEFEND_MISS_BASE_PERCENT FilterPropPercentField = "defend-miss-base-percent"
	FilterPropPercentField_ATTACK_STIFF_DURATION_BASE_PERCENT FilterPropPercentField = "attack-stiff-duration-base-percent"
	FilterPropPercentField_ATTACK_STIFF_DURATION_VALUE FilterPropPercentField = "attack-stiff-duration-value"
	FilterPropPercentField_DEFEND_STIFF_DURATION_BASE_PERCENT FilterPropPercentField = "defend-stiff-duration-base-percent"
	FilterPropPercentField_DEFEND_STIFF_DURATION_VALUE FilterPropPercentField = "defend-stiff-duration-value"
	FilterPropPercentField_CAST_DURATION_BASE_PERCENT FilterPropPercentField = "cast-duration-base-percent"
	FilterPropPercentField_CAST_DURATION_VALUE FilterPropPercentField = "cast-duration-value"
	FilterPropPercentField_ATTACK_CONCENTRATE_VALUE FilterPropPercentField = "attack-concentrate-value"
	FilterPropPercentField_ATTACK_CONCENTRATE_VALUE_EQUIP FilterPropPercentField = "attack-concentrate-value-equip"
	FilterPropPercentField_DEFEND_PERFECT_PARRY_REDUCE_PERCENT FilterPropPercentField = "defend-perfect-parry-reduce-percent"
	FilterPropPercentField_DEFEND_COUNTER_REDUCE_PERCENT FilterPropPercentField = "defend-counter-reduce-percent"
	FilterPropPercentField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN FilterPropPercentField = "pve-boss-level-npc-attack-power-creature-min"
	FilterPropPercentField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MAX FilterPropPercentField = "pve-boss-level-npc-attack-power-creature-max"
	FilterPropPercentField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN FilterPropPercentField = "pve-boss-level-npc-attack-power-equip-min"
	FilterPropPercentField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MAX FilterPropPercentField = "pve-boss-level-npc-attack-power-equip-max"
	FilterPropPercentField_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE FilterPropPercentField = "pve-boss-level-npc-defend-power-creature-value"
	FilterPropPercentField_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE FilterPropPercentField = "pve-boss-level-npc-defend-power-equip-value"
	FilterPropPercentField_PVP_ATTACK_POWER_CREATURE_MIN FilterPropPercentField = "pvp-attack-power-creature-min"
	FilterPropPercentField_PVP_ATTACK_POWER_CREATURE_MAX FilterPropPercentField = "pvp-attack-power-creature-max"
	FilterPropPercentField_PVP_ATTACK_POWER_EQUIP_MIN FilterPropPercentField = "pvp-attack-power-equip-min"
	FilterPropPercentField_PVP_ATTACK_POWER_EQUIP_MAX FilterPropPercentField = "pvp-attack-power-equip-max"
	FilterPropPercentField_PVP_DEFEND_POWER_CREATURE_VALUE FilterPropPercentField = "pvp-defend-power-creature-value"
	FilterPropPercentField_PVP_DEFEND_POWER_EQUIP_VALUE FilterPropPercentField = "pvp-defend-power-equip-value"
	FilterPropPercentField_JOB_ABILITY_1 FilterPropPercentField = "job-ability-1"
	FilterPropPercentField_JOB_ABILITY_2 FilterPropPercentField = "job-ability-2"
	FilterPropPercentField_HEAL_POWER_BASE_PERCENT FilterPropPercentField = "heal-power-base-percent"
	FilterPropPercentField_HEAL_POWER_VALUE FilterPropPercentField = "heal-power-value"
	FilterPropPercentField_HEAL_POWER_DIFF FilterPropPercentField = "heal-power-diff"
	FilterPropPercentField_AOE_DEFEND_BASE_PERCENT FilterPropPercentField = "aoe-defend-base-percent"
	FilterPropPercentField_AOE_DEFEND_POWER_VALUE FilterPropPercentField = "aoe-defend-power-value"
	FilterPropPercentField_ABNORMAL_ATTACK_BASE_PERCENT FilterPropPercentField = "abnormal-attack-base-percent"
	FilterPropPercentField_ABNORMAL_ATTACK_POWER_VALUE FilterPropPercentField = "abnormal-attack-power-value"
	FilterPropPercentField_ABNORMAL_ATTACK_POWER_VALUE_EQUIP FilterPropPercentField = "abnormal-attack-power-value-equip"
	FilterPropPercentField_ABNORMAL_DEFEND_BASE_PERCENT FilterPropPercentField = "abnormal-defend-base-percent"
	FilterPropPercentField_ABNORMAL_DEFEND_POWER_VALUE FilterPropPercentField = "abnormal-defend-power-value"
	FilterPropPercentField_HATE_BASE_PERCENT FilterPropPercentField = "hate-base-percent"
	FilterPropPercentField_HATE_POWER_CREATURE_VALUE FilterPropPercentField = "hate-power-creature-value"
	FilterPropPercentField_HATE_POWER_EQUIP_VALUE FilterPropPercentField = "hate-power-equip-value"
	FilterPropPercentField_ADDITIONAL_EXP_DIFF_BY_KILL FilterPropPercentField = "additional-exp-diff-by-kill"
	FilterPropPercentField_ADDITIONAL_EXP_PERCENT_BY_KILL FilterPropPercentField = "additional-exp-percent-by-kill"
	FilterPropPercentField_ADDITIONAL_MASTERY_EXP_DIFF_BY_KILL FilterPropPercentField = "additional-mastery-exp-diff-by-kill"
	FilterPropPercentField_ADDITIONAL_MASTERY_EXP_PERCENT_BY_KILL FilterPropPercentField = "additional-mastery-exp-percent-by-kill"
	FilterPropPercentField_ADDITIONAL_FACTION_SCORE_MAX_PERCENT FilterPropPercentField = "additional-faction-score-max-percent"
	FilterPropPercentField_ADDITIONAL_SEALED_DUNGEON_EXP_DIFF_BY_KILL FilterPropPercentField = "additional-sealed-dungeon-exp-diff-by-kill"
	FilterPropPercentField_ADDITIONAL_SEALED_DUNGEON_EXP_PERCENT_BY_KILL FilterPropPercentField = "additional-sealed-dungeon-exp-percent-by-kill"
	FilterPropPercentField_ATTACK_ATTRIBUTE_VALUE FilterPropPercentField = "attack-attribute-value"
	FilterPropPercentField_ATTACK_ATTRIBUTE_VALUE_EQUIP FilterPropPercentField = "attack-attribute-value-equip"
	FilterPropPercentField_ATTACK_ATTRIBUTE_BASE_PERCENT FilterPropPercentField = "attack-attribute-base-percent"
	FilterPropPercentField_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT FilterPropPercentField = "defend-difficulty-type-damage-reduce-percent"
	FilterPropPercentField_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-1-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-2-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-3-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-4-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-5-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-6-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-7-attack-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-1-defend-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-2-defend-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-3-defend-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-4-defend-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-5-defend-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-6-defend-damage-modify-percent"
	FilterPropPercentField_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "race-type-7-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-1-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-2-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-3-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-4-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-5-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-6-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-7-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-8-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-9-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-10-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-11-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-12-attack-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-1-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-2-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-3-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-4-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-5-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-6-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-7-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-8-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-9-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-10-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-11-defend-damage-modify-percent"
	FilterPropPercentField_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropPercentField = "attribute-type-12-defend-damage-modify-percent"
	FilterPropPercentField_DEFEND_CRITICAL_DAMAGE_VALUE FilterPropPercentField = "defend-critical-damage-value"
	FilterPropPercentField_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP FilterPropPercentField = "defend-critical-damage-value-equip"
	FilterPropPercentField_ATTACK_ABNORMAL_HIT_BASE_PERCENT FilterPropPercentField = "attack-abnormal-hit-base-percent"
	FilterPropPercentField_ATTACK_ABNORMAL_HIT_VALUE FilterPropPercentField = "attack-abnormal-hit-value"
	FilterPropPercentField_ATTACK_ABNORMAL_HIT_EQUIP_VALUE FilterPropPercentField = "attack-abnormal-hit-equip-value"
	FilterPropPercentField_DEFEND_ABNORMAL_RESISTANCE_BASE_PERCENT FilterPropPercentField = "defend-abnormal-resistance-base-percent"
	FilterPropPercentField_DEFEND_ABNORMAL_RESISTANCE_VALUE FilterPropPercentField = "defend-abnormal-resistance-value"
	FilterPropPercentField_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE FilterPropPercentField = "defend-abnormal-resistance-equip-value"
	FilterPropPercentField_INVISIBLE FilterPropPercentField = "invisible"
	FilterPropPercentField_BLOCK_MOVE FilterPropPercentField = "block-move"
	FilterPropPercentField_BLOCK_SKILL FilterPropPercentField = "block-skill"
	FilterPropPercentField_BLOCK_PHYSICAL_SKILL FilterPropPercentField = "block-physical-skill"
	FilterPropPercentField_BLOCK_FORCE_SKILL FilterPropPercentField = "block-force-skill"
	FilterPropPercentField_IMMUNE_DAMAGE FilterPropPercentField = "immune-damage"
	FilterPropPercentField_IMMUNE_DEATH FilterPropPercentField = "immune-death"
	FilterPropPercentField_IMMUNE_DEBUFF FilterPropPercentField = "immune-debuff"
	FilterPropPercentField_EXCEPTION_TARGET FilterPropPercentField = "exception-target"
	FilterPropPercentField_EXCEPTION_DETECT FilterPropPercentField = "exception-detect"
	FilterPropPercentField_EXCEPTION_HOSTILE_TARGET FilterPropPercentField = "exception-hostile-target"
	FilterPropPercentField_IMMUNE_CASTING_DELAY FilterPropPercentField = "immune-casting-delay"
	FilterPropPercentField_BLOCK_DODGE FilterPropPercentField = "block-dodge"
	FilterPropPercentField_BLOCK_BOUNCE FilterPropPercentField = "block-bounce"
	FilterPropPercentField_BLOCK_PARRY FilterPropPercentField = "block-parry"
	FilterPropPercentField_BLOCK_PERFECT_PARRY FilterPropPercentField = "block-perfect-parry"
	FilterPropPercentField_FRONT_PERFECT_PARRY FilterPropPercentField = "front-perfect-parry"
	FilterPropPercentField_BACK_PERFECT_PARRY FilterPropPercentField = "back-perfect-parry"
	FilterPropPercentField_FRONT_BOUNCE FilterPropPercentField = "front-bounce"
	FilterPropPercentField_BACK_BOUNCE FilterPropPercentField = "back-bounce"
	FilterPropPercentField_DEBUG_INVINCIBLE FilterPropPercentField = "debug-invincible"
	FilterPropPercentField_DEBUG_INVISIBLE FilterPropPercentField = "debug-invisible"
	FilterPropPercentField_ABNORMALITY_RESERVE_7 FilterPropPercentField = "abnormality-reserve-7"
	FilterPropPercentField_ABNORMALITY_RESERVE_8 FilterPropPercentField = "abnormality-reserve-8"
	FilterPropPercentField_EQUIP_HAND FilterPropPercentField = "equip-hand"
	FilterPropPercentField_EQUIP_HAND_LEVEL FilterPropPercentField = "equip-hand-level"
	FilterPropPercentField_EQUIP_HAND_APPEARANCE_ITEM FilterPropPercentField = "equip-hand-appearance-item"
	FilterPropPercentField_EQUIP_HAND_APPEARANCE_ITEM_LEVEL FilterPropPercentField = "equip-hand-appearance-item-level"
	FilterPropPercentField_EQUIP_HAND_ALT FilterPropPercentField = "equip-hand-alt"
	FilterPropPercentField_EQUIP_BODY FilterPropPercentField = "equip-body"
	FilterPropPercentField_EQUIP_BODY_GUILD_ID FilterPropPercentField = "equip-body-guild-id"
	FilterPropPercentField_EQUIP_BODY_CUSTOM1 FilterPropPercentField = "equip-body-custom1"
	FilterPropPercentField_EQUIP_BODY_CUSTOM2 FilterPropPercentField = "equip-body-custom2"
	FilterPropPercentField_EQUIP_BODY_CUSTOM3 FilterPropPercentField = "equip-body-custom3"
	FilterPropPercentField_EQUIP_BODY_CUSTOM4 FilterPropPercentField = "equip-body-custom4"
	FilterPropPercentField_EQUIP_BODY_CUSTOM5 FilterPropPercentField = "equip-body-custom5"
	FilterPropPercentField_EQUIP_BODY_CUSTOM6 FilterPropPercentField = "equip-body-custom6"
	FilterPropPercentField_EQUIP_BODY_CUSTOM7 FilterPropPercentField = "equip-body-custom7"
	FilterPropPercentField_EQUIP_BODY_CUSTOM8 FilterPropPercentField = "equip-body-custom8"
	FilterPropPercentField_EQUIP_EAR FilterPropPercentField = "equip-ear"
	FilterPropPercentField_EQUIP_EYE FilterPropPercentField = "equip-eye"
	FilterPropPercentField_EQUIP_EYE_CUSTOM1 FilterPropPercentField = "equip-eye-custom1"
	FilterPropPercentField_EQUIP_EYE_CUSTOM2 FilterPropPercentField = "equip-eye-custom2"
	FilterPropPercentField_EQUIP_EYE_CUSTOM3 FilterPropPercentField = "equip-eye-custom3"
	FilterPropPercentField_EQUIP_HEAD FilterPropPercentField = "equip-head"
	FilterPropPercentField_EQUIP_HEAD_CUSTOM1 FilterPropPercentField = "equip-head-custom1"
	FilterPropPercentField_EQUIP_HEAD_CUSTOM2 FilterPropPercentField = "equip-head-custom2"
	FilterPropPercentField_EQUIP_HEAD_CUSTOM3 FilterPropPercentField = "equip-head-custom3"
	FilterPropPercentField_EQUIP_BODY_ATTACH FilterPropPercentField = "equip-body-attach"
	FilterPropPercentField_EQUIP_BODY_ATTACH_CUSTOM1 FilterPropPercentField = "equip-body-attach-custom1"
	FilterPropPercentField_EQUIP_BODY_ATTACH_CUSTOM2 FilterPropPercentField = "equip-body-attach-custom2"
	FilterPropPercentField_EQUIP_BODY_ATTACH_CUSTOM3 FilterPropPercentField = "equip-body-attach-custom3"
	FilterPropPercentField_EQUIP_WEAPON_GEM FilterPropPercentField = "equip-weapon-gem"
	FilterPropPercentField_EQUIP_PET_1 FilterPropPercentField = "equip-pet-1"
	FilterPropPercentField_EQUIP_PET_1_APPEARANCE_ITEM FilterPropPercentField = "equip-pet-1-appearance-item"
	FilterPropPercentField_EQUIP_PET_2 FilterPropPercentField = "equip-pet-2"
	FilterPropPercentField_EQUIP_PET_2_APPEARANCE_ITEM FilterPropPercentField = "equip-pet-2-appearance-item"
	FilterPropPercentField_EQUIP_BADGE_APPEARANCE_ITEM FilterPropPercentField = "equip-badge-appearance-item"
	FilterPropPercentField_EQUIP_NORMAL_STATE_APPEARANCE FilterPropPercentField = "equip-normal-state-appearance"
	FilterPropPercentField_EQUIP_IDLE_STATE_APPEARANCE FilterPropPercentField = "equip-idle-state-appearance"
	FilterPropPercentField_EQUIP_HYPERMOVE_APPEARANCE FilterPropPercentField = "equip-hypermove-appearance"
	FilterPropPercentField_EQUIP_NAME_PLATE_APPEARANCE FilterPropPercentField = "equip-name-plate-appearance"
	FilterPropPercentField_EQUIP_SPEECH_BUBBLE_APPEARANCE FilterPropPercentField = "equip-speech-bubble-appearance"
	FilterPropPercentField_EQUIP_TALK_SOCIAL_ITEM FilterPropPercentField = "equip-talk-social-item"
	FilterPropPercentField_EQUIP_SOUL_GEM FilterPropPercentField = "equip-soul-gem"
)

func (t *FilterPropPercentField) UnmarshalText(text []byte) error {
	*t = FilterPropPercentField(string(text))
	return nil
}


// FilterPropPercentOp 枚举类型定义
type FilterPropPercentOp string

const (
	FilterPropPercentOp_EQ FilterPropPercentOp = "eq"
	FilterPropPercentOp_NEQ FilterPropPercentOp = "neq"
	FilterPropPercentOp_GT FilterPropPercentOp = "gt"
	FilterPropPercentOp_GE FilterPropPercentOp = "ge"
	FilterPropPercentOp_LT FilterPropPercentOp = "lt"
	FilterPropPercentOp_LE FilterPropPercentOp = "le"
)

func (t *FilterPropPercentOp) UnmarshalText(text []byte) error {
	*t = FilterPropPercentOp(string(text))
	return nil
}


// FilterPropFlag 子结构
type FilterPropFlag struct {
	Field  FilterPropFlagField `bns:"field;required:true;max:0" json:"field" xml:"field,attr"`
	Flag   bool `bns:"flag;required:true;max:0" json:"flag" xml:"flag,attr"`
}

// FilterPropFlagField 枚举类型定义
type FilterPropFlagField string

const (
	FilterPropFlagField_CREATURE_FIELD_NONE FilterPropFlagField = "creature_field_none"
	FilterPropFlagField_WORLD_ID FilterPropFlagField = "world-id"
	FilterPropFlagField_RACE FilterPropFlagField = "race"
	FilterPropFlagField_SEX FilterPropFlagField = "sex"
	FilterPropFlagField_JOB FilterPropFlagField = "job"
	FilterPropFlagField_JOB_SPECIALIZATION FilterPropFlagField = "job-specialization"
	FilterPropFlagField_APPEARANCE1 FilterPropFlagField = "appearance1"
	FilterPropFlagField_APPEARANCE2 FilterPropFlagField = "appearance2"
	FilterPropFlagField_APPEARANCE3 FilterPropFlagField = "appearance3"
	FilterPropFlagField_APPEARANCE4 FilterPropFlagField = "appearance4"
	FilterPropFlagField_APPEARANCE5 FilterPropFlagField = "appearance5"
	FilterPropFlagField_APPEARANCE6 FilterPropFlagField = "appearance6"
	FilterPropFlagField_APPEARANCE7 FilterPropFlagField = "appearance7"
	FilterPropFlagField_APPEARANCE8 FilterPropFlagField = "appearance8"
	FilterPropFlagField_APPEARANCE9 FilterPropFlagField = "appearance9"
	FilterPropFlagField_APPEARANCE10 FilterPropFlagField = "appearance10"
	FilterPropFlagField_APPEARANCE11 FilterPropFlagField = "appearance11"
	FilterPropFlagField_APPEARANCE12 FilterPropFlagField = "appearance12"
	FilterPropFlagField_APPEARANCE13 FilterPropFlagField = "appearance13"
	FilterPropFlagField_APPEARANCE14 FilterPropFlagField = "appearance14"
	FilterPropFlagField_APPEARANCE15 FilterPropFlagField = "appearance15"
	FilterPropFlagField_APPEARANCE16 FilterPropFlagField = "appearance16"
	FilterPropFlagField_APPEARANCE17 FilterPropFlagField = "appearance17"
	FilterPropFlagField_APPEARANCE18 FilterPropFlagField = "appearance18"
	FilterPropFlagField_APPEARANCE19 FilterPropFlagField = "appearance19"
	FilterPropFlagField_APPEARANCE20 FilterPropFlagField = "appearance20"
	FilterPropFlagField_APPEARANCE21 FilterPropFlagField = "appearance21"
	FilterPropFlagField_APPEARANCE22 FilterPropFlagField = "appearance22"
	FilterPropFlagField_APPEARANCE23 FilterPropFlagField = "appearance23"
	FilterPropFlagField_APPEARANCE24 FilterPropFlagField = "appearance24"
	FilterPropFlagField_APPEARANCE25 FilterPropFlagField = "appearance25"
	FilterPropFlagField_APPEARANCE26 FilterPropFlagField = "appearance26"
	FilterPropFlagField_APPEARANCE27 FilterPropFlagField = "appearance27"
	FilterPropFlagField_APPEARANCE28 FilterPropFlagField = "appearance28"
	FilterPropFlagField_APPEARANCE29 FilterPropFlagField = "appearance29"
	FilterPropFlagField_APPEARANCE30 FilterPropFlagField = "appearance30"
	FilterPropFlagField_APPEARANCE31 FilterPropFlagField = "appearance31"
	FilterPropFlagField_APPEARANCE32 FilterPropFlagField = "appearance32"
	FilterPropFlagField_APPEARANCE33 FilterPropFlagField = "appearance33"
	FilterPropFlagField_APPEARANCE34 FilterPropFlagField = "appearance34"
	FilterPropFlagField_APPEARANCE35 FilterPropFlagField = "appearance35"
	FilterPropFlagField_APPEARANCE36 FilterPropFlagField = "appearance36"
	FilterPropFlagField_APPEARANCE37 FilterPropFlagField = "appearance37"
	FilterPropFlagField_APPEARANCE38 FilterPropFlagField = "appearance38"
	FilterPropFlagField_APPEARANCE39 FilterPropFlagField = "appearance39"
	FilterPropFlagField_APPEARANCE40 FilterPropFlagField = "appearance40"
	FilterPropFlagField_APPEARANCE41 FilterPropFlagField = "appearance41"
	FilterPropFlagField_APPEARANCE42 FilterPropFlagField = "appearance42"
	FilterPropFlagField_APPEARANCE43 FilterPropFlagField = "appearance43"
	FilterPropFlagField_APPEARANCE44 FilterPropFlagField = "appearance44"
	FilterPropFlagField_APPEARANCE45 FilterPropFlagField = "appearance45"
	FilterPropFlagField_APPEARANCE46 FilterPropFlagField = "appearance46"
	FilterPropFlagField_APPEARANCE47 FilterPropFlagField = "appearance47"
	FilterPropFlagField_APPEARANCE48 FilterPropFlagField = "appearance48"
	FilterPropFlagField_APPEARANCE49 FilterPropFlagField = "appearance49"
	FilterPropFlagField_APPEARANCE50 FilterPropFlagField = "appearance50"
	FilterPropFlagField_APPEARANCE51 FilterPropFlagField = "appearance51"
	FilterPropFlagField_APPEARANCE52 FilterPropFlagField = "appearance52"
	FilterPropFlagField_APPEARANCE53 FilterPropFlagField = "appearance53"
	FilterPropFlagField_APPEARANCE54 FilterPropFlagField = "appearance54"
	FilterPropFlagField_APPEARANCE55 FilterPropFlagField = "appearance55"
	FilterPropFlagField_APPEARANCE56 FilterPropFlagField = "appearance56"
	FilterPropFlagField_APPEARANCE57 FilterPropFlagField = "appearance57"
	FilterPropFlagField_APPEARANCE58 FilterPropFlagField = "appearance58"
	FilterPropFlagField_APPEARANCE59 FilterPropFlagField = "appearance59"
	FilterPropFlagField_APPEARANCE60 FilterPropFlagField = "appearance60"
	FilterPropFlagField_APPEARANCE61 FilterPropFlagField = "appearance61"
	FilterPropFlagField_APPEARANCE62 FilterPropFlagField = "appearance62"
	FilterPropFlagField_APPEARANCE63 FilterPropFlagField = "appearance63"
	FilterPropFlagField_APPEARANCE64 FilterPropFlagField = "appearance64"
	FilterPropFlagField_APPEARANCE65 FilterPropFlagField = "appearance65"
	FilterPropFlagField_APPEARANCE66 FilterPropFlagField = "appearance66"
	FilterPropFlagField_APPEARANCE67 FilterPropFlagField = "appearance67"
	FilterPropFlagField_APPEARANCE68 FilterPropFlagField = "appearance68"
	FilterPropFlagField_APPEARANCE69 FilterPropFlagField = "appearance69"
	FilterPropFlagField_APPEARANCE70 FilterPropFlagField = "appearance70"
	FilterPropFlagField_APPEARANCE71 FilterPropFlagField = "appearance71"
	FilterPropFlagField_APPEARANCE72 FilterPropFlagField = "appearance72"
	FilterPropFlagField_APPEARANCE73 FilterPropFlagField = "appearance73"
	FilterPropFlagField_APPEARANCE74 FilterPropFlagField = "appearance74"
	FilterPropFlagField_APPEARANCE75 FilterPropFlagField = "appearance75"
	FilterPropFlagField_APPEARANCE76 FilterPropFlagField = "appearance76"
	FilterPropFlagField_APPEARANCE77 FilterPropFlagField = "appearance77"
	FilterPropFlagField_APPEARANCE78 FilterPropFlagField = "appearance78"
	FilterPropFlagField_APPEARANCE79 FilterPropFlagField = "appearance79"
	FilterPropFlagField_APPEARANCE80 FilterPropFlagField = "appearance80"
	FilterPropFlagField_APPEARANCE81 FilterPropFlagField = "appearance81"
	FilterPropFlagField_APPEARANCE82 FilterPropFlagField = "appearance82"
	FilterPropFlagField_APPEARANCE83 FilterPropFlagField = "appearance83"
	FilterPropFlagField_APPEARANCE84 FilterPropFlagField = "appearance84"
	FilterPropFlagField_APPEARANCE85 FilterPropFlagField = "appearance85"
	FilterPropFlagField_APPEARANCE86 FilterPropFlagField = "appearance86"
	FilterPropFlagField_APPEARANCE87 FilterPropFlagField = "appearance87"
	FilterPropFlagField_APPEARANCE88 FilterPropFlagField = "appearance88"
	FilterPropFlagField_APPEARANCE89 FilterPropFlagField = "appearance89"
	FilterPropFlagField_APPEARANCE90 FilterPropFlagField = "appearance90"
	FilterPropFlagField_APPEARANCE91 FilterPropFlagField = "appearance91"
	FilterPropFlagField_APPEARANCE92 FilterPropFlagField = "appearance92"
	FilterPropFlagField_APPEARANCE93 FilterPropFlagField = "appearance93"
	FilterPropFlagField_APPEARANCE94 FilterPropFlagField = "appearance94"
	FilterPropFlagField_APPEARANCE95 FilterPropFlagField = "appearance95"
	FilterPropFlagField_APPEARANCE96 FilterPropFlagField = "appearance96"
	FilterPropFlagField_NAME FilterPropFlagField = "name"
	FilterPropFlagField_GEO_ZONE FilterPropFlagField = "geo-zone"
	FilterPropFlagField_X FilterPropFlagField = "x"
	FilterPropFlagField_Y FilterPropFlagField = "y"
	FilterPropFlagField_Z FilterPropFlagField = "z"
	FilterPropFlagField_YAW FilterPropFlagField = "yaw"
	FilterPropFlagField_LEVEL FilterPropFlagField = "level"
	FilterPropFlagField_EXP FilterPropFlagField = "exp"
	FilterPropFlagField_MASTERY_LEVEL FilterPropFlagField = "mastery-level"
	FilterPropFlagField_MASTERY_EXP FilterPropFlagField = "mastery-exp"
	FilterPropFlagField_HP FilterPropFlagField = "hp"
	FilterPropFlagField_GUARD_GAUGE FilterPropFlagField = "guard-gauge"
	FilterPropFlagField_MONEY FilterPropFlagField = "money"
	FilterPropFlagField_MONEY_DIFF FilterPropFlagField = "money-diff"
	FilterPropFlagField_FACTION FilterPropFlagField = "faction"
	FilterPropFlagField_FACTION2 FilterPropFlagField = "faction2"
	FilterPropFlagField_GUILD_ID FilterPropFlagField = "guild-id"
	FilterPropFlagField_ACTIVATED_FACTION FilterPropFlagField = "activated-faction"
	FilterPropFlagField_FACTION_REPUTATION FilterPropFlagField = "faction-reputation"
	FilterPropFlagField_ACHIEVEMENT_ID FilterPropFlagField = "achievement-id"
	FilterPropFlagField_ACHIEVEMENT_STEP FilterPropFlagField = "achievement-step"
	FilterPropFlagField_ABILITY_ACHIEVEMENT_ID FilterPropFlagField = "ability-achievement-id"
	FilterPropFlagField_ABILITY_ACHIEVEMENT_STEP FilterPropFlagField = "ability-achievement-step"
	FilterPropFlagField_SP FilterPropFlagField = "sp"
	FilterPropFlagField_SP2 FilterPropFlagField = "sp2"
	FilterPropFlagField_STANCE FilterPropFlagField = "stance"
	FilterPropFlagField_LINK_TARGET FilterPropFlagField = "link-target"
	FilterPropFlagField_LINK_TYPE FilterPropFlagField = "link-type"
	FilterPropFlagField_LINK_STATE FilterPropFlagField = "link-state"
	FilterPropFlagField_LINK_STAGE FilterPropFlagField = "link-stage"
	FilterPropFlagField_TARGET FilterPropFlagField = "target"
	FilterPropFlagField_ACTION_TYPE FilterPropFlagField = "action-type"
	FilterPropFlagField_ACTION_TARGET FilterPropFlagField = "action-target"
	FilterPropFlagField_ADDITIONAL_HP FilterPropFlagField = "additional-hp"
	FilterPropFlagField_ADDITIONAL_HP2 FilterPropFlagField = "additional-hp2"
	FilterPropFlagField_ADDITIONAL_HP3 FilterPropFlagField = "additional-hp3"
	FilterPropFlagField_EFFECT_ATTRIBUTE FilterPropFlagField = "effect-attribute"
	FilterPropFlagField_EFFECT_ATTRIBUTE_2 FilterPropFlagField = "effect-attribute-2"
	FilterPropFlagField_EFFECT_ATTRIBUTE_3 FilterPropFlagField = "effect-attribute-3"
	FilterPropFlagField_IMMUNE_EFFECT_ATTRIBUTE FilterPropFlagField = "immune-effect-attribute"
	FilterPropFlagField_IMMUNE_EFFECT_ATTRIBUTE_2 FilterPropFlagField = "immune-effect-attribute-2"
	FilterPropFlagField_IMMUNE_EFFECT_ATTRIBUTE_3 FilterPropFlagField = "immune-effect-attribute-3"
	FilterPropFlagField_EFFECT_FLAG FilterPropFlagField = "effect-flag"
	FilterPropFlagField_EFFECT_FLAG_2 FilterPropFlagField = "effect-flag-2"
	FilterPropFlagField_EFFECT_FLAG_3 FilterPropFlagField = "effect-flag-3"
	FilterPropFlagField_EFFECT_FLAG_4 FilterPropFlagField = "effect-flag-4"
	FilterPropFlagField_FIELD_ITEM FilterPropFlagField = "field-item"
	FilterPropFlagField_SUMMONED FilterPropFlagField = "summoned"
	FilterPropFlagField_CONVOY_ID FilterPropFlagField = "convoy-id"
	FilterPropFlagField_TOP_CONTRIBUTION_GROUP_ID FilterPropFlagField = "top-contribution-group-id"
	FilterPropFlagField_INVENTORY_SIZE FilterPropFlagField = "inventory-size"
	FilterPropFlagField_DEPOSITORY_SIZE FilterPropFlagField = "depository-size"
	FilterPropFlagField_DEPOSITORY_2_SIZE FilterPropFlagField = "depository-2-size"
	FilterPropFlagField_WARDROBE_SIZE FilterPropFlagField = "wardrobe-size"
	FilterPropFlagField_PREMIUM_DEPOSITORY_SIZE FilterPropFlagField = "premium-depository-size"
	FilterPropFlagField_BUILDER_RIGHT FilterPropFlagField = "builder-right"
	FilterPropFlagField_SURVEY FilterPropFlagField = "survey"
	FilterPropFlagField_STYLE_SCORE FilterPropFlagField = "style-score"
	FilterPropFlagField_IMMUNE_BREAKER_ATTRIBUTE FilterPropFlagField = "immune-breaker-attribute"
	FilterPropFlagField_IMMUNE_BREAKER_COUNT FilterPropFlagField = "immune-breaker-count"
	FilterPropFlagField_FACTION_SCORE FilterPropFlagField = "faction-score"
	FilterPropFlagField_FACTION_KILLED_COUNT FilterPropFlagField = "faction-killed-count"
	FilterPropFlagField_COMBAT_SIDE FilterPropFlagField = "combat-side"
	FilterPropFlagField_DUEL_POINT FilterPropFlagField = "duel-point"
	FilterPropFlagField_PARTY_BATTLE_POINT FilterPropFlagField = "party-battle-point"
	FilterPropFlagField_FIELD_PLAY_POINT FilterPropFlagField = "field-play-point"
	FilterPropFlagField_LIFE_CONTENTS_POINT FilterPropFlagField = "life-contents-point"
	FilterPropFlagField_DUEL_GRADE FilterPropFlagField = "duel-grade"
	FilterPropFlagField_DUEL_GRADE_TYPE FilterPropFlagField = "duel-grade-type"
	FilterPropFlagField_DEAD FilterPropFlagField = "dead"
	FilterPropFlagField_GM_MODE FilterPropFlagField = "gm-mode"
	FilterPropFlagField_GRADE_LEVEL FilterPropFlagField = "grade-level"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_1 FilterPropFlagField = "grade-broadcast-benefit-1"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_2 FilterPropFlagField = "grade-broadcast-benefit-2"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_3 FilterPropFlagField = "grade-broadcast-benefit-3"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_4 FilterPropFlagField = "grade-broadcast-benefit-4"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_5 FilterPropFlagField = "grade-broadcast-benefit-5"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_6 FilterPropFlagField = "grade-broadcast-benefit-6"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_7 FilterPropFlagField = "grade-broadcast-benefit-7"
	FilterPropFlagField_GRADE_BROADCAST_BENEFIT_8 FilterPropFlagField = "grade-broadcast-benefit-8"
	FilterPropFlagField_LOGOUT_TIME FilterPropFlagField = "logout-time"
	FilterPropFlagField_INSTANT_HEART_COUNT FilterPropFlagField = "instant-heart-count"
	FilterPropFlagField_HEART_COUNT FilterPropFlagField = "heart-count"
	FilterPropFlagField_SKILL_SCORE FilterPropFlagField = "skill-score"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_1 FilterPropFlagField = "bound-raid-dungeon-id-1"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_2 FilterPropFlagField = "bound-raid-dungeon-id-2"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_3 FilterPropFlagField = "bound-raid-dungeon-id-3"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_4 FilterPropFlagField = "bound-raid-dungeon-id-4"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_5 FilterPropFlagField = "bound-raid-dungeon-id-5"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_6 FilterPropFlagField = "bound-raid-dungeon-id-6"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_7 FilterPropFlagField = "bound-raid-dungeon-id-7"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_8 FilterPropFlagField = "bound-raid-dungeon-id-8"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_9 FilterPropFlagField = "bound-raid-dungeon-id-9"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_10 FilterPropFlagField = "bound-raid-dungeon-id-10"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_11 FilterPropFlagField = "bound-raid-dungeon-id-11"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_12 FilterPropFlagField = "bound-raid-dungeon-id-12"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_13 FilterPropFlagField = "bound-raid-dungeon-id-13"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_14 FilterPropFlagField = "bound-raid-dungeon-id-14"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_15 FilterPropFlagField = "bound-raid-dungeon-id-15"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_16 FilterPropFlagField = "bound-raid-dungeon-id-16"
	FilterPropFlagField_BOUND_RAID_DUNGEON_ID_17 FilterPropFlagField = "bound-raid-dungeon-id-17"
	FilterPropFlagField_BOSS_SECOND_GAUGE FilterPropFlagField = "boss-second-gauge"
	FilterPropFlagField_ACCUMULATED_DAMAGE_SLOT_TAO FilterPropFlagField = "accumulated-damage-slot-tao"
	FilterPropFlagField_ACCUMULATED_DAMAGE_SLOT_1 FilterPropFlagField = "accumulated-damage-slot-1"
	FilterPropFlagField_ACCUMULATED_DAMAGE_SLOT_2 FilterPropFlagField = "accumulated-damage-slot-2"
	FilterPropFlagField_ACCUMULATED_DAMAGE_SLOT_3 FilterPropFlagField = "accumulated-damage-slot-3"
	FilterPropFlagField_SKILL_SKIN_ID FilterPropFlagField = "skill-skin-id"
	FilterPropFlagField_PVP_MODE_COOLTIME FilterPropFlagField = "pvp-mode-cooltime"
	FilterPropFlagField_GHOST_TYPE FilterPropFlagField = "ghost-type"
	FilterPropFlagField_CHALLENGE_PARTY_ID FilterPropFlagField = "challenge-party-id"
	FilterPropFlagField_CHALLENGE_PARTY_OUT_TIME FilterPropFlagField = "challenge-party-out-time"
	FilterPropFlagField_ACQUIRED_SKILL_BUILD_UP_POINT FilterPropFlagField = "acquired-skill-build-up-point"
	FilterPropFlagField_USABLE_SKILL_BUILD_UP_POINT FilterPropFlagField = "usable-skill-build-up-point"
	FilterPropFlagField_JOB_STYLE FilterPropFlagField = "job-style"
	FilterPropFlagField_ACCOUNT_EXP_TO_ADD FilterPropFlagField = "account-exp-to-add"
	FilterPropFlagField_ACCOUNT_EXP_ADDED FilterPropFlagField = "account-exp-added"
	FilterPropFlagField_ACCOUNT_EXP_ADDED_TIME FilterPropFlagField = "account-exp-added-time"
	FilterPropFlagField_ACCOUNT_EXP_BY_PC FilterPropFlagField = "account-exp-by-pc"
	FilterPropFlagField_ACCOUNT_LEVEL FilterPropFlagField = "account-level"
	FilterPropFlagField_ACCOUNT_EXP FilterPropFlagField = "account-exp"
	FilterPropFlagField_ACCOUNT_EXP_QUOTA_PER_DAY FilterPropFlagField = "account-exp-quota-per-day"
	FilterPropFlagField_ACCOUNT_EXP_LAST_UPDATE_TIME FilterPropFlagField = "account-exp-last-update-time"
	FilterPropFlagField_ACTIVATED_BADGE_PAGE FilterPropFlagField = "activated-badge-page"
	FilterPropFlagField_EQUIP_BADGE_GEAR_SCORE FilterPropFlagField = "equip-badge-gear-score"
	FilterPropFlagField_COMBAT_MODE FilterPropFlagField = "combat-mode"
	FilterPropFlagField_FALLING FilterPropFlagField = "falling"
	FilterPropFlagField_CONVOY FilterPropFlagField = "convoy"
	FilterPropFlagField_ATTACKABLE FilterPropFlagField = "attackable"
	FilterPropFlagField_CASTING FilterPropFlagField = "casting"
	FilterPropFlagField_IMMUNE_BREAKER_DISABLE FilterPropFlagField = "immune-breaker-disable"
	FilterPropFlagField_NPC_INTERACTIVE FilterPropFlagField = "npc-interactive"
	FilterPropFlagField_NPC_TALKABLE FilterPropFlagField = "npc-talkable"
	FilterPropFlagField_SPECIAL_SKILL_GAUGE_FULL FilterPropFlagField = "special-skill-gauge-full"
	FilterPropFlagField_PVP_MODE FilterPropFlagField = "pvp-mode"
	FilterPropFlagField_BREAK_STATE FilterPropFlagField = "break-state"
	FilterPropFlagField_BREAK_GAUGE_BLOCK_STATE FilterPropFlagField = "break-gauge-block-state"
	FilterPropFlagField_PUBLIC_RESERVE_5 FilterPropFlagField = "public-reserve-5"
	FilterPropFlagField_PUBLIC_RESERVE_6 FilterPropFlagField = "public-reserve-6"
	FilterPropFlagField_PUBLIC_RESERVE_7 FilterPropFlagField = "public-reserve-7"
	FilterPropFlagField_PUBLIC_RESERVE_8 FilterPropFlagField = "public-reserve-8"
	FilterPropFlagField_DETECT_HIDING FilterPropFlagField = "detect-hiding"
	FilterPropFlagField_GUILD_INVITATION_REFUSAL FilterPropFlagField = "guild-invitation-refusal"
	FilterPropFlagField_PVP_SAFE_AREA FilterPropFlagField = "pvp-safe-area"
	FilterPropFlagField_ZONE_MOVE_STATE FilterPropFlagField = "zone-move-state"
	FilterPropFlagField_PRIVATE_RESERVE_5 FilterPropFlagField = "private-reserve-5"
	FilterPropFlagField_PRIVATE_RESERVE_6 FilterPropFlagField = "private-reserve-6"
	FilterPropFlagField_PRIVATE_RESERVE_7 FilterPropFlagField = "private-reserve-7"
	FilterPropFlagField_PRIVATE_RESERVE_8 FilterPropFlagField = "private-reserve-8"
	FilterPropFlagField_SLATE_PAGE FilterPropFlagField = "slate-page"
	FilterPropFlagField_GUILD_POINT FilterPropFlagField = "guild-point"
	FilterPropFlagField_ACTIVATED_VEHICLE_ID FilterPropFlagField = "activated-vehicle-id"
	FilterPropFlagField_BREAK_GAUGE FilterPropFlagField = "break-gauge"
	FilterPropFlagField_BREAK_STATE_COUNT FilterPropFlagField = "break-state-count"
	FilterPropFlagField_PERSONAL_RAID_DUNGEON_1_PROGRESS_STEP FilterPropFlagField = "personal-raid-dungeon-1-progress-step"
	FilterPropFlagField_PERSONAL_RAID_DUNGEON_1_EXPIRATION_TIME FilterPropFlagField = "personal-raid-dungeon-1-expiration-time"
	FilterPropFlagField_PERSONAL_RAID_DUNGEON_2_PROGRESS_STEP FilterPropFlagField = "personal-raid-dungeon-2-progress-step"
	FilterPropFlagField_PERSONAL_RAID_DUNGEON_2_EXPIRATION_TIME FilterPropFlagField = "personal-raid-dungeon-2-expiration-time"
	FilterPropFlagField_PERSONAL_RAID_DUNGEON_3_PROGRESS_STEP FilterPropFlagField = "personal-raid-dungeon-3-progress-step"
	FilterPropFlagField_PERSONAL_RAID_DUNGEON_3_EXPIRATION_TIME FilterPropFlagField = "personal-raid-dungeon-3-expiration-time"
	FilterPropFlagField_LOGIN_RESET_TIME FilterPropFlagField = "login-reset-time"
	FilterPropFlagField_ACTIVATED_GLYPH_PAGE FilterPropFlagField = "activated-glyph-page"
	FilterPropFlagField_ACTIVATED_CARD_COLLECTION_PAGE FilterPropFlagField = "activated-card-collection-page"
	FilterPropFlagField_BLUE_VIRTUAL_CURRENCY_QUOTA FilterPropFlagField = "blue-virtual-currency-quota"
	FilterPropFlagField_BLUE_VIRTUAL_CURRENCY_QUOTA_UPDATE_TIME FilterPropFlagField = "blue-virtual-currency-quota-update-time"
	FilterPropFlagField_BLUE_VIRTUAL_CURRENCY_ADDITIONAL_QUOTA FilterPropFlagField = "blue-virtual-currency-additional-quota"
	FilterPropFlagField_ACTIVATED_RELIC_PAGE FilterPropFlagField = "activated-relic-page"
	FilterPropFlagField_COMBAT_POWER FilterPropFlagField = "combat-power"
	FilterPropFlagField_MAX_COMBAT_POWER_VERSION FilterPropFlagField = "max-combat-power-version"
	FilterPropFlagField_MAX_COMBAT_POWER FilterPropFlagField = "max-combat-power"
	FilterPropFlagField_LEVEL_UP_REWARD FilterPropFlagField = "level-up-reward"
	FilterPropFlagField_MAX_HP FilterPropFlagField = "max-hp"
	FilterPropFlagField_MAX_HP_EQUIP FilterPropFlagField = "max-hp-equip"
	FilterPropFlagField_MAX_GUARD_GAUGE FilterPropFlagField = "max-guard-gauge"
	FilterPropFlagField_MAX_GUARD_GAUGE_EQUIP FilterPropFlagField = "max-guard-gauge-equip"
	FilterPropFlagField_MAX_SP FilterPropFlagField = "max-sp"
	FilterPropFlagField_MAX_SP2 FilterPropFlagField = "max-sp2"
	FilterPropFlagField_SPEED FilterPropFlagField = "speed"
	FilterPropFlagField_VEHICLE_SPEED FilterPropFlagField = "vehicle-speed"
	FilterPropFlagField_MODIFY_CAST_SPEED_PERCENT FilterPropFlagField = "modify-cast-speed-percent"
	FilterPropFlagField_HP_REGEN FilterPropFlagField = "hp-regen"
	FilterPropFlagField_HP_REGEN_EQUIP FilterPropFlagField = "hp-regen-equip"
	FilterPropFlagField_HP_REGEN_COMBAT FilterPropFlagField = "hp-regen-combat"
	FilterPropFlagField_HP_REGEN_COMBAT_EQUIP FilterPropFlagField = "hp-regen-combat-equip"
	FilterPropFlagField_ATTACK_HIT_BASE_PERCENT FilterPropFlagField = "attack-hit-base-percent"
	FilterPropFlagField_ATTACK_HIT_VALUE FilterPropFlagField = "attack-hit-value"
	FilterPropFlagField_ATTACK_HIT_VALUE_EQUIP FilterPropFlagField = "attack-hit-value-equip"
	FilterPropFlagField_ATTACK_PIERCE_BASE_PERCENT FilterPropFlagField = "attack-pierce-base-percent"
	FilterPropFlagField_ATTACK_PARRY_PIERCE_PERCENT FilterPropFlagField = "attack-parry-pierce-percent"
	FilterPropFlagField_ATTACK_PIERCE_VALUE FilterPropFlagField = "attack-pierce-value"
	FilterPropFlagField_ATTACK_PIERCE_VALUE_EQUIP FilterPropFlagField = "attack-pierce-value-equip"
	FilterPropFlagField_ATTACK_CRITICAL_BASE_PERCENT FilterPropFlagField = "attack-critical-base-percent"
	FilterPropFlagField_ATTACK_CRITICAL_DAMAGE_PERCENT FilterPropFlagField = "attack-critical-damage-percent"
	FilterPropFlagField_ATTACK_CRITICAL_VALUE FilterPropFlagField = "attack-critical-value"
	FilterPropFlagField_ATTACK_CRITICAL_VALUE_EQUIP FilterPropFlagField = "attack-critical-value-equip"
	FilterPropFlagField_ATTACK_CRITICAL_DAMAGE_VALUE FilterPropFlagField = "attack-critical-damage-value"
	FilterPropFlagField_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP FilterPropFlagField = "attack-critical-damage-value-equip"
	FilterPropFlagField_DEFEND_CRITICAL_BASE_PERCENT FilterPropFlagField = "defend-critical-base-percent"
	FilterPropFlagField_DEFEND_CRITICAL_DAMAGE_PERCENT FilterPropFlagField = "defend-critical-damage-percent"
	FilterPropFlagField_DEFEND_CRITICAL_VALUE FilterPropFlagField = "defend-critical-value"
	FilterPropFlagField_DEFEND_CRITICAL_VALUE_EQUIP FilterPropFlagField = "defend-critical-value-equip"
	FilterPropFlagField_DEFEND_BOUNCE_PERCENT FilterPropFlagField = "defend-bounce-percent"
	FilterPropFlagField_DEFEND_DODGE_BASE_PERCENT FilterPropFlagField = "defend-dodge-base-percent"
	FilterPropFlagField_DEFEND_DODGE_VALUE FilterPropFlagField = "defend-dodge-value"
	FilterPropFlagField_DEFEND_DODGE_VALUE_EQUIP FilterPropFlagField = "defend-dodge-value-equip"
	FilterPropFlagField_DEFEND_PARRY_BASE_PERCENT FilterPropFlagField = "defend-parry-base-percent"
	FilterPropFlagField_DEFEND_PARRY_VALUE FilterPropFlagField = "defend-parry-value"
	FilterPropFlagField_DEFEND_PARRY_VALUE_EQUIP FilterPropFlagField = "defend-parry-value-equip"
	FilterPropFlagField_DEFEND_PARRY_REDUCE_PERCENT FilterPropFlagField = "defend-parry-reduce-percent"
	FilterPropFlagField_DEFEND_PARRY_REDUCE_DIFF FilterPropFlagField = "defend-parry-reduce-diff"
	FilterPropFlagField_DEFEND_PERFECT_PARRY_BASE_PERCENT FilterPropFlagField = "defend-perfect-parry-base-percent"
	FilterPropFlagField_DEFEND_IMMUNE_BASE_PERCENT FilterPropFlagField = "defend-immune-base-percent"
	FilterPropFlagField_ATTACK_POWER_CREATURE_MIN FilterPropFlagField = "attack-power-creature-min"
	FilterPropFlagField_ATTACK_POWER_CREATURE_MAX FilterPropFlagField = "attack-power-creature-max"
	FilterPropFlagField_ATTACK_POWER_EQUIP_MIN FilterPropFlagField = "attack-power-equip-min"
	FilterPropFlagField_ATTACK_POWER_EQUIP_MAX FilterPropFlagField = "attack-power-equip-max"
	FilterPropFlagField_DEFEND_POWER_CREATURE_VALUE FilterPropFlagField = "defend-power-creature-value"
	FilterPropFlagField_DEFEND_POWER_EQUIP_VALUE FilterPropFlagField = "defend-power-equip-value"
	FilterPropFlagField_DEFEND_RESIST_POWER_CREATURE_VALUE FilterPropFlagField = "defend-resist-power-creature-value"
	FilterPropFlagField_DEFEND_RESIST_POWER_EQUIP_VALUE FilterPropFlagField = "defend-resist-power-equip-value"
	FilterPropFlagField_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT FilterPropFlagField = "defend-physical-damage-reduce-percent"
	FilterPropFlagField_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT FilterPropFlagField = "defend-force-damage-reduce-percent"
	FilterPropFlagField_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attack-damage-modify-percent"
	FilterPropFlagField_ATTACK_DAMAGE_MODIFY_DIFF FilterPropFlagField = "attack-damage-modify-diff"
	FilterPropFlagField_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "defend-damage-modify-percent"
	FilterPropFlagField_DEFEND_DAMAGE_MODIFY_DIFF FilterPropFlagField = "defend-damage-modify-diff"
	FilterPropFlagField_DEFEND_MISS_BASE_PERCENT FilterPropFlagField = "defend-miss-base-percent"
	FilterPropFlagField_ATTACK_STIFF_DURATION_BASE_PERCENT FilterPropFlagField = "attack-stiff-duration-base-percent"
	FilterPropFlagField_ATTACK_STIFF_DURATION_VALUE FilterPropFlagField = "attack-stiff-duration-value"
	FilterPropFlagField_DEFEND_STIFF_DURATION_BASE_PERCENT FilterPropFlagField = "defend-stiff-duration-base-percent"
	FilterPropFlagField_DEFEND_STIFF_DURATION_VALUE FilterPropFlagField = "defend-stiff-duration-value"
	FilterPropFlagField_CAST_DURATION_BASE_PERCENT FilterPropFlagField = "cast-duration-base-percent"
	FilterPropFlagField_CAST_DURATION_VALUE FilterPropFlagField = "cast-duration-value"
	FilterPropFlagField_ATTACK_CONCENTRATE_VALUE FilterPropFlagField = "attack-concentrate-value"
	FilterPropFlagField_ATTACK_CONCENTRATE_VALUE_EQUIP FilterPropFlagField = "attack-concentrate-value-equip"
	FilterPropFlagField_DEFEND_PERFECT_PARRY_REDUCE_PERCENT FilterPropFlagField = "defend-perfect-parry-reduce-percent"
	FilterPropFlagField_DEFEND_COUNTER_REDUCE_PERCENT FilterPropFlagField = "defend-counter-reduce-percent"
	FilterPropFlagField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN FilterPropFlagField = "pve-boss-level-npc-attack-power-creature-min"
	FilterPropFlagField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MAX FilterPropFlagField = "pve-boss-level-npc-attack-power-creature-max"
	FilterPropFlagField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN FilterPropFlagField = "pve-boss-level-npc-attack-power-equip-min"
	FilterPropFlagField_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MAX FilterPropFlagField = "pve-boss-level-npc-attack-power-equip-max"
	FilterPropFlagField_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE FilterPropFlagField = "pve-boss-level-npc-defend-power-creature-value"
	FilterPropFlagField_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE FilterPropFlagField = "pve-boss-level-npc-defend-power-equip-value"
	FilterPropFlagField_PVP_ATTACK_POWER_CREATURE_MIN FilterPropFlagField = "pvp-attack-power-creature-min"
	FilterPropFlagField_PVP_ATTACK_POWER_CREATURE_MAX FilterPropFlagField = "pvp-attack-power-creature-max"
	FilterPropFlagField_PVP_ATTACK_POWER_EQUIP_MIN FilterPropFlagField = "pvp-attack-power-equip-min"
	FilterPropFlagField_PVP_ATTACK_POWER_EQUIP_MAX FilterPropFlagField = "pvp-attack-power-equip-max"
	FilterPropFlagField_PVP_DEFEND_POWER_CREATURE_VALUE FilterPropFlagField = "pvp-defend-power-creature-value"
	FilterPropFlagField_PVP_DEFEND_POWER_EQUIP_VALUE FilterPropFlagField = "pvp-defend-power-equip-value"
	FilterPropFlagField_JOB_ABILITY_1 FilterPropFlagField = "job-ability-1"
	FilterPropFlagField_JOB_ABILITY_2 FilterPropFlagField = "job-ability-2"
	FilterPropFlagField_HEAL_POWER_BASE_PERCENT FilterPropFlagField = "heal-power-base-percent"
	FilterPropFlagField_HEAL_POWER_VALUE FilterPropFlagField = "heal-power-value"
	FilterPropFlagField_HEAL_POWER_DIFF FilterPropFlagField = "heal-power-diff"
	FilterPropFlagField_AOE_DEFEND_BASE_PERCENT FilterPropFlagField = "aoe-defend-base-percent"
	FilterPropFlagField_AOE_DEFEND_POWER_VALUE FilterPropFlagField = "aoe-defend-power-value"
	FilterPropFlagField_ABNORMAL_ATTACK_BASE_PERCENT FilterPropFlagField = "abnormal-attack-base-percent"
	FilterPropFlagField_ABNORMAL_ATTACK_POWER_VALUE FilterPropFlagField = "abnormal-attack-power-value"
	FilterPropFlagField_ABNORMAL_ATTACK_POWER_VALUE_EQUIP FilterPropFlagField = "abnormal-attack-power-value-equip"
	FilterPropFlagField_ABNORMAL_DEFEND_BASE_PERCENT FilterPropFlagField = "abnormal-defend-base-percent"
	FilterPropFlagField_ABNORMAL_DEFEND_POWER_VALUE FilterPropFlagField = "abnormal-defend-power-value"
	FilterPropFlagField_HATE_BASE_PERCENT FilterPropFlagField = "hate-base-percent"
	FilterPropFlagField_HATE_POWER_CREATURE_VALUE FilterPropFlagField = "hate-power-creature-value"
	FilterPropFlagField_HATE_POWER_EQUIP_VALUE FilterPropFlagField = "hate-power-equip-value"
	FilterPropFlagField_ADDITIONAL_EXP_DIFF_BY_KILL FilterPropFlagField = "additional-exp-diff-by-kill"
	FilterPropFlagField_ADDITIONAL_EXP_PERCENT_BY_KILL FilterPropFlagField = "additional-exp-percent-by-kill"
	FilterPropFlagField_ADDITIONAL_MASTERY_EXP_DIFF_BY_KILL FilterPropFlagField = "additional-mastery-exp-diff-by-kill"
	FilterPropFlagField_ADDITIONAL_MASTERY_EXP_PERCENT_BY_KILL FilterPropFlagField = "additional-mastery-exp-percent-by-kill"
	FilterPropFlagField_ADDITIONAL_FACTION_SCORE_MAX_PERCENT FilterPropFlagField = "additional-faction-score-max-percent"
	FilterPropFlagField_ADDITIONAL_SEALED_DUNGEON_EXP_DIFF_BY_KILL FilterPropFlagField = "additional-sealed-dungeon-exp-diff-by-kill"
	FilterPropFlagField_ADDITIONAL_SEALED_DUNGEON_EXP_PERCENT_BY_KILL FilterPropFlagField = "additional-sealed-dungeon-exp-percent-by-kill"
	FilterPropFlagField_ATTACK_ATTRIBUTE_VALUE FilterPropFlagField = "attack-attribute-value"
	FilterPropFlagField_ATTACK_ATTRIBUTE_VALUE_EQUIP FilterPropFlagField = "attack-attribute-value-equip"
	FilterPropFlagField_ATTACK_ATTRIBUTE_BASE_PERCENT FilterPropFlagField = "attack-attribute-base-percent"
	FilterPropFlagField_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT FilterPropFlagField = "defend-difficulty-type-damage-reduce-percent"
	FilterPropFlagField_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-1-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-2-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-3-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-4-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-5-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-6-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-7-attack-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-1-defend-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-2-defend-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-3-defend-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-4-defend-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-5-defend-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-6-defend-damage-modify-percent"
	FilterPropFlagField_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "race-type-7-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-1-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-2-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-3-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-4-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-5-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-6-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-7-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-8-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-9-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-10-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-11-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-12-attack-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-1-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-2-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-3-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-4-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-5-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-6-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-7-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-8-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-9-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-10-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-11-defend-damage-modify-percent"
	FilterPropFlagField_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT FilterPropFlagField = "attribute-type-12-defend-damage-modify-percent"
	FilterPropFlagField_DEFEND_CRITICAL_DAMAGE_VALUE FilterPropFlagField = "defend-critical-damage-value"
	FilterPropFlagField_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP FilterPropFlagField = "defend-critical-damage-value-equip"
	FilterPropFlagField_ATTACK_ABNORMAL_HIT_BASE_PERCENT FilterPropFlagField = "attack-abnormal-hit-base-percent"
	FilterPropFlagField_ATTACK_ABNORMAL_HIT_VALUE FilterPropFlagField = "attack-abnormal-hit-value"
	FilterPropFlagField_ATTACK_ABNORMAL_HIT_EQUIP_VALUE FilterPropFlagField = "attack-abnormal-hit-equip-value"
	FilterPropFlagField_DEFEND_ABNORMAL_RESISTANCE_BASE_PERCENT FilterPropFlagField = "defend-abnormal-resistance-base-percent"
	FilterPropFlagField_DEFEND_ABNORMAL_RESISTANCE_VALUE FilterPropFlagField = "defend-abnormal-resistance-value"
	FilterPropFlagField_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE FilterPropFlagField = "defend-abnormal-resistance-equip-value"
	FilterPropFlagField_INVISIBLE FilterPropFlagField = "invisible"
	FilterPropFlagField_BLOCK_MOVE FilterPropFlagField = "block-move"
	FilterPropFlagField_BLOCK_SKILL FilterPropFlagField = "block-skill"
	FilterPropFlagField_BLOCK_PHYSICAL_SKILL FilterPropFlagField = "block-physical-skill"
	FilterPropFlagField_BLOCK_FORCE_SKILL FilterPropFlagField = "block-force-skill"
	FilterPropFlagField_IMMUNE_DAMAGE FilterPropFlagField = "immune-damage"
	FilterPropFlagField_IMMUNE_DEATH FilterPropFlagField = "immune-death"
	FilterPropFlagField_IMMUNE_DEBUFF FilterPropFlagField = "immune-debuff"
	FilterPropFlagField_EXCEPTION_TARGET FilterPropFlagField = "exception-target"
	FilterPropFlagField_EXCEPTION_DETECT FilterPropFlagField = "exception-detect"
	FilterPropFlagField_EXCEPTION_HOSTILE_TARGET FilterPropFlagField = "exception-hostile-target"
	FilterPropFlagField_IMMUNE_CASTING_DELAY FilterPropFlagField = "immune-casting-delay"
	FilterPropFlagField_BLOCK_DODGE FilterPropFlagField = "block-dodge"
	FilterPropFlagField_BLOCK_BOUNCE FilterPropFlagField = "block-bounce"
	FilterPropFlagField_BLOCK_PARRY FilterPropFlagField = "block-parry"
	FilterPropFlagField_BLOCK_PERFECT_PARRY FilterPropFlagField = "block-perfect-parry"
	FilterPropFlagField_FRONT_PERFECT_PARRY FilterPropFlagField = "front-perfect-parry"
	FilterPropFlagField_BACK_PERFECT_PARRY FilterPropFlagField = "back-perfect-parry"
	FilterPropFlagField_FRONT_BOUNCE FilterPropFlagField = "front-bounce"
	FilterPropFlagField_BACK_BOUNCE FilterPropFlagField = "back-bounce"
	FilterPropFlagField_DEBUG_INVINCIBLE FilterPropFlagField = "debug-invincible"
	FilterPropFlagField_DEBUG_INVISIBLE FilterPropFlagField = "debug-invisible"
	FilterPropFlagField_ABNORMALITY_RESERVE_7 FilterPropFlagField = "abnormality-reserve-7"
	FilterPropFlagField_ABNORMALITY_RESERVE_8 FilterPropFlagField = "abnormality-reserve-8"
	FilterPropFlagField_EQUIP_HAND FilterPropFlagField = "equip-hand"
	FilterPropFlagField_EQUIP_HAND_LEVEL FilterPropFlagField = "equip-hand-level"
	FilterPropFlagField_EQUIP_HAND_APPEARANCE_ITEM FilterPropFlagField = "equip-hand-appearance-item"
	FilterPropFlagField_EQUIP_HAND_APPEARANCE_ITEM_LEVEL FilterPropFlagField = "equip-hand-appearance-item-level"
	FilterPropFlagField_EQUIP_HAND_ALT FilterPropFlagField = "equip-hand-alt"
	FilterPropFlagField_EQUIP_BODY FilterPropFlagField = "equip-body"
	FilterPropFlagField_EQUIP_BODY_GUILD_ID FilterPropFlagField = "equip-body-guild-id"
	FilterPropFlagField_EQUIP_BODY_CUSTOM1 FilterPropFlagField = "equip-body-custom1"
	FilterPropFlagField_EQUIP_BODY_CUSTOM2 FilterPropFlagField = "equip-body-custom2"
	FilterPropFlagField_EQUIP_BODY_CUSTOM3 FilterPropFlagField = "equip-body-custom3"
	FilterPropFlagField_EQUIP_BODY_CUSTOM4 FilterPropFlagField = "equip-body-custom4"
	FilterPropFlagField_EQUIP_BODY_CUSTOM5 FilterPropFlagField = "equip-body-custom5"
	FilterPropFlagField_EQUIP_BODY_CUSTOM6 FilterPropFlagField = "equip-body-custom6"
	FilterPropFlagField_EQUIP_BODY_CUSTOM7 FilterPropFlagField = "equip-body-custom7"
	FilterPropFlagField_EQUIP_BODY_CUSTOM8 FilterPropFlagField = "equip-body-custom8"
	FilterPropFlagField_EQUIP_EAR FilterPropFlagField = "equip-ear"
	FilterPropFlagField_EQUIP_EYE FilterPropFlagField = "equip-eye"
	FilterPropFlagField_EQUIP_EYE_CUSTOM1 FilterPropFlagField = "equip-eye-custom1"
	FilterPropFlagField_EQUIP_EYE_CUSTOM2 FilterPropFlagField = "equip-eye-custom2"
	FilterPropFlagField_EQUIP_EYE_CUSTOM3 FilterPropFlagField = "equip-eye-custom3"
	FilterPropFlagField_EQUIP_HEAD FilterPropFlagField = "equip-head"
	FilterPropFlagField_EQUIP_HEAD_CUSTOM1 FilterPropFlagField = "equip-head-custom1"
	FilterPropFlagField_EQUIP_HEAD_CUSTOM2 FilterPropFlagField = "equip-head-custom2"
	FilterPropFlagField_EQUIP_HEAD_CUSTOM3 FilterPropFlagField = "equip-head-custom3"
	FilterPropFlagField_EQUIP_BODY_ATTACH FilterPropFlagField = "equip-body-attach"
	FilterPropFlagField_EQUIP_BODY_ATTACH_CUSTOM1 FilterPropFlagField = "equip-body-attach-custom1"
	FilterPropFlagField_EQUIP_BODY_ATTACH_CUSTOM2 FilterPropFlagField = "equip-body-attach-custom2"
	FilterPropFlagField_EQUIP_BODY_ATTACH_CUSTOM3 FilterPropFlagField = "equip-body-attach-custom3"
	FilterPropFlagField_EQUIP_WEAPON_GEM FilterPropFlagField = "equip-weapon-gem"
	FilterPropFlagField_EQUIP_PET_1 FilterPropFlagField = "equip-pet-1"
	FilterPropFlagField_EQUIP_PET_1_APPEARANCE_ITEM FilterPropFlagField = "equip-pet-1-appearance-item"
	FilterPropFlagField_EQUIP_PET_2 FilterPropFlagField = "equip-pet-2"
	FilterPropFlagField_EQUIP_PET_2_APPEARANCE_ITEM FilterPropFlagField = "equip-pet-2-appearance-item"
	FilterPropFlagField_EQUIP_BADGE_APPEARANCE_ITEM FilterPropFlagField = "equip-badge-appearance-item"
	FilterPropFlagField_EQUIP_NORMAL_STATE_APPEARANCE FilterPropFlagField = "equip-normal-state-appearance"
	FilterPropFlagField_EQUIP_IDLE_STATE_APPEARANCE FilterPropFlagField = "equip-idle-state-appearance"
	FilterPropFlagField_EQUIP_HYPERMOVE_APPEARANCE FilterPropFlagField = "equip-hypermove-appearance"
	FilterPropFlagField_EQUIP_NAME_PLATE_APPEARANCE FilterPropFlagField = "equip-name-plate-appearance"
	FilterPropFlagField_EQUIP_SPEECH_BUBBLE_APPEARANCE FilterPropFlagField = "equip-speech-bubble-appearance"
	FilterPropFlagField_EQUIP_TALK_SOCIAL_ITEM FilterPropFlagField = "equip-talk-social-item"
	FilterPropFlagField_EQUIP_SOUL_GEM FilterPropFlagField = "equip-soul-gem"
)

func (t *FilterPropFlagField) UnmarshalText(text []byte) error {
	*t = FilterPropFlagField(string(text))
	return nil
}


// FilterEffectFlag 子结构
type FilterEffectFlag struct {
	Flagtype  FilterEffectFlagFlagtype `bns:"flagtype;required:true;max:0" json:"flagtype" xml:"flagtype,attr"`
	Flag      bool `bns:"flag;required:true;max:0" json:"flag" xml:"flag,attr"`
}

// FilterEffectFlagFlagtype 枚举类型定义
type FilterEffectFlagFlagtype string

const (
	FilterEffectFlagFlagtype_NONE FilterEffectFlagFlagtype = "none"
	FilterEffectFlagFlagtype_STUN FilterEffectFlagFlagtype = "stun"
	FilterEffectFlagFlagtype_AIRDASH FilterEffectFlagFlagtype = "airdash"
	FilterEffectFlagFlagtype_KNOCKBACK FilterEffectFlagFlagtype = "knockback"
	FilterEffectFlagFlagtype_BIND_PHANTOM FilterEffectFlagFlagtype = "bind-phantom"
	FilterEffectFlagFlagtype_LINK FilterEffectFlagFlagtype = "link"
	FilterEffectFlagFlagtype_DETECTION FilterEffectFlagFlagtype = "detection"
	FilterEffectFlagFlagtype_INTERNAL_INJURY FilterEffectFlagFlagtype = "internal-injury"
	FilterEffectFlagFlagtype_IMMEDIATELY_EXEC FilterEffectFlagFlagtype = "immediately-exec"
	FilterEffectFlagFlagtype_CONCENTRATION FilterEffectFlagFlagtype = "concentration"
	FilterEffectFlagFlagtype_INFINITY_SHOT FilterEffectFlagFlagtype = "infinity-shot"
	FilterEffectFlagFlagtype_DOWN FilterEffectFlagFlagtype = "down"
	FilterEffectFlagFlagtype_SWOON FilterEffectFlagFlagtype = "swoon"
	FilterEffectFlagFlagtype_DEFENCE FilterEffectFlagFlagtype = "defence"
	FilterEffectFlagFlagtype_KNEEL FilterEffectFlagFlagtype = "kneel"
	FilterEffectFlagFlagtype_PROVOCATION FilterEffectFlagFlagtype = "provocation"
	FilterEffectFlagFlagtype_MIDAIR_1 FilterEffectFlagFlagtype = "midair-1"
	FilterEffectFlagFlagtype_MIDAIR_2 FilterEffectFlagFlagtype = "midair-2"
	FilterEffectFlagFlagtype_MIDAIR_3 FilterEffectFlagFlagtype = "midair-3"
	FilterEffectFlagFlagtype_FROSTBITE FilterEffectFlagFlagtype = "frostbite"
	FilterEffectFlagFlagtype_MAGNETIC_SEAL FilterEffectFlagFlagtype = "magnetic-seal"
	FilterEffectFlagFlagtype_FAST_FREEZING FilterEffectFlagFlagtype = "fast-freezing"
	FilterEffectFlagFlagtype_RUPTURE FilterEffectFlagFlagtype = "rupture"
	FilterEffectFlagFlagtype_IMPREGNABILITY FilterEffectFlagFlagtype = "impregnability"
	FilterEffectFlagFlagtype_PRICKBLOOD FilterEffectFlagFlagtype = "prickblood"
	FilterEffectFlagFlagtype_WILDFIRE_1 FilterEffectFlagFlagtype = "wildfire-1"
	FilterEffectFlagFlagtype_WILDFIRE_2 FilterEffectFlagFlagtype = "wildfire-2"
	FilterEffectFlagFlagtype_WILDFIRE_3 FilterEffectFlagFlagtype = "wildfire-3"
	FilterEffectFlagFlagtype_HIDE FilterEffectFlagFlagtype = "hide"
	FilterEffectFlagFlagtype_BURROW FilterEffectFlagFlagtype = "burrow"
	FilterEffectFlagFlagtype_SMOKESCREEN FilterEffectFlagFlagtype = "smokescreen"
	FilterEffectFlagFlagtype_EMBERS FilterEffectFlagFlagtype = "embers"
	FilterEffectFlagFlagtype_POISON FilterEffectFlagFlagtype = "poison"
	FilterEffectFlagFlagtype_APPLIED_POISON FilterEffectFlagFlagtype = "applied-poison"
	FilterEffectFlagFlagtype_SPIDER_WEB FilterEffectFlagFlagtype = "spider-web"
	FilterEffectFlagFlagtype_TIME_BOMB FilterEffectFlagFlagtype = "time-bomb"
	FilterEffectFlagFlagtype_DEFENCE_BLOCK FilterEffectFlagFlagtype = "defence-block"
	FilterEffectFlagFlagtype_DASH_BLOCK FilterEffectFlagFlagtype = "dash-block"
	FilterEffectFlagFlagtype_DEXTERITY FilterEffectFlagFlagtype = "dexterity"
	FilterEffectFlagFlagtype_SOULBLADE_1 FilterEffectFlagFlagtype = "soulblade-1"
	FilterEffectFlagFlagtype_SOULBLADE_2 FilterEffectFlagFlagtype = "soulblade-2"
	FilterEffectFlagFlagtype_SOULBLADE_3 FilterEffectFlagFlagtype = "soulblade-3"
	FilterEffectFlagFlagtype_JOINT FilterEffectFlagFlagtype = "joint"
	FilterEffectFlagFlagtype_FLYDRAGON FilterEffectFlagFlagtype = "flydragon"
	FilterEffectFlagFlagtype_LANDDRAGON FilterEffectFlagFlagtype = "landdragon"
	FilterEffectFlagFlagtype_SILVERWEB_1 FilterEffectFlagFlagtype = "silverweb-1"
	FilterEffectFlagFlagtype_SILVERWEB_2 FilterEffectFlagFlagtype = "silverweb-2"
	FilterEffectFlagFlagtype_JUSTGUARD FilterEffectFlagFlagtype = "justguard"
	FilterEffectFlagFlagtype_FORCE_FLAG_1 FilterEffectFlagFlagtype = "force-flag-1"
	FilterEffectFlagFlagtype_FORCE_FLAG_2 FilterEffectFlagFlagtype = "force-flag-2"
	FilterEffectFlagFlagtype_FORCE_FLAG_3 FilterEffectFlagFlagtype = "force-flag-3"
	FilterEffectFlagFlagtype_CATCHSHIELD FilterEffectFlagFlagtype = "catchshield"
	FilterEffectFlagFlagtype_POUNDSHORT FilterEffectFlagFlagtype = "poundshort"
	FilterEffectFlagFlagtype_AXECHOPSHORT FilterEffectFlagFlagtype = "axechopshort"
	FilterEffectFlagFlagtype_SWINGSTRIKESHORT FilterEffectFlagFlagtype = "swingstrikeshort"
	FilterEffectFlagFlagtype_CHILBLAIN FilterEffectFlagFlagtype = "chilblain"
	FilterEffectFlagFlagtype_FRONTDOWN FilterEffectFlagFlagtype = "frontdown"
	FilterEffectFlagFlagtype_BLEEDING FilterEffectFlagFlagtype = "bleeding"
	FilterEffectFlagFlagtype_NPC_STATE_1 FilterEffectFlagFlagtype = "npc-state-1"
	FilterEffectFlagFlagtype_NPC_STATE_2 FilterEffectFlagFlagtype = "npc-state-2"
	FilterEffectFlagFlagtype_NPC_STATE_3 FilterEffectFlagFlagtype = "npc-state-3"
	FilterEffectFlagFlagtype_NPC_STATE_4 FilterEffectFlagFlagtype = "npc-state-4"
	FilterEffectFlagFlagtype_NPC_STATE_5 FilterEffectFlagFlagtype = "npc-state-5"
	FilterEffectFlagFlagtype_NPC_STATE_6 FilterEffectFlagFlagtype = "npc-state-6"
	FilterEffectFlagFlagtype_NPC_STATE_7 FilterEffectFlagFlagtype = "npc-state-7"
	FilterEffectFlagFlagtype_NPC_STATE_8 FilterEffectFlagFlagtype = "npc-state-8"
	FilterEffectFlagFlagtype_HARDWALL_BREAK FilterEffectFlagFlagtype = "hardwall-break"
	FilterEffectFlagFlagtype_REACT_LINK FilterEffectFlagFlagtype = "react-link"
	FilterEffectFlagFlagtype_COUNTER FilterEffectFlagFlagtype = "counter"
	FilterEffectFlagFlagtype_SHADOW FilterEffectFlagFlagtype = "Shadow"
	FilterEffectFlagFlagtype_SHURIKEN FilterEffectFlagFlagtype = "Shuriken"
	FilterEffectFlagFlagtype_INSTANTKICK FilterEffectFlagFlagtype = "Instantkick"
	FilterEffectFlagFlagtype_HYPERKICK FilterEffectFlagFlagtype = "Hyperkick"
	FilterEffectFlagFlagtype_SAVER FilterEffectFlagFlagtype = "Saver"
	FilterEffectFlagFlagtype_HEARTSTAB FilterEffectFlagFlagtype = "HeartStab"
	FilterEffectFlagFlagtype_LEAFDODGE FilterEffectFlagFlagtype = "LeafDodge"
	FilterEffectFlagFlagtype_DRAGONKICK FilterEffectFlagFlagtype = "DragonKick"
	FilterEffectFlagFlagtype_BURSTBLOW FilterEffectFlagFlagtype = "BurstBlow"
	FilterEffectFlagFlagtype_BLOOD FilterEffectFlagFlagtype = "Blood"
	FilterEffectFlagFlagtype_BLOODFULLSTACK FilterEffectFlagFlagtype = "BloodFullStack"
	FilterEffectFlagFlagtype_POISON2 FilterEffectFlagFlagtype = "Poison2"
	FilterEffectFlagFlagtype_POISON2FULLSTACK FilterEffectFlagFlagtype = "Poison2FullStack"
	FilterEffectFlagFlagtype_TANKINGDRAIN FilterEffectFlagFlagtype = "TankingDrain"
	FilterEffectFlagFlagtype_EMBERFULLSTACK FilterEffectFlagFlagtype = "EmberFullStack"
	FilterEffectFlagFlagtype_POISONFULLSTACK FilterEffectFlagFlagtype = "PoisonFullStack"
	FilterEffectFlagFlagtype_FIREBIT FilterEffectFlagFlagtype = "FireBit"
	FilterEffectFlagFlagtype_FIREBITFULLSTACK FilterEffectFlagFlagtype = "FireBitFullStack"
	FilterEffectFlagFlagtype_ICEBIT FilterEffectFlagFlagtype = "IceBit"
	FilterEffectFlagFlagtype_HOLE FilterEffectFlagFlagtype = "Hole"
	FilterEffectFlagFlagtype_HOLEFULLSTACK FilterEffectFlagFlagtype = "HoleFullStack"
	FilterEffectFlagFlagtype_BUBBLE FilterEffectFlagFlagtype = "Bubble"
	FilterEffectFlagFlagtype_SWALLOW FilterEffectFlagFlagtype = "Swallow"
	FilterEffectFlagFlagtype_FIREBIT2 FilterEffectFlagFlagtype = "FireBit2"
	FilterEffectFlagFlagtype_ICEBIT2 FilterEffectFlagFlagtype = "IceBit2"
	FilterEffectFlagFlagtype_ICEBITFULLSTACK FilterEffectFlagFlagtype = "IceBitFullStack"
	FilterEffectFlagFlagtype_FIREWALL1 FilterEffectFlagFlagtype = "FireWall1"
	FilterEffectFlagFlagtype_FIREWALL2 FilterEffectFlagFlagtype = "FireWall2"
	FilterEffectFlagFlagtype_FIREWALL3 FilterEffectFlagFlagtype = "FireWall3"
	FilterEffectFlagFlagtype_FIREWALL4 FilterEffectFlagFlagtype = "FireWall4"
	FilterEffectFlagFlagtype_HIGHKICK FilterEffectFlagFlagtype = "HighKick"
	FilterEffectFlagFlagtype_ABDOMEN FilterEffectFlagFlagtype = "Abdomen"
	FilterEffectFlagFlagtype_SHORTBURST FilterEffectFlagFlagtype = "ShortBurst"
	FilterEffectFlagFlagtype_MARTIALFULLHIT FilterEffectFlagFlagtype = "MartialFullHit"
	FilterEffectFlagFlagtype_SMASH FilterEffectFlagFlagtype = "Smash"
	FilterEffectFlagFlagtype_HOLE1 FilterEffectFlagFlagtype = "Hole1"
	FilterEffectFlagFlagtype_HOLE2 FilterEffectFlagFlagtype = "Hole2"
	FilterEffectFlagFlagtype_HOLE3 FilterEffectFlagFlagtype = "Hole3"
	FilterEffectFlagFlagtype_TARGETHOLE1 FilterEffectFlagFlagtype = "TargetHole1"
	FilterEffectFlagFlagtype_TARGETHOLE2 FilterEffectFlagFlagtype = "TargetHole2"
	FilterEffectFlagFlagtype_TARGETHOLE3 FilterEffectFlagFlagtype = "TargetHole3"
	FilterEffectFlagFlagtype_HORNET FilterEffectFlagFlagtype = "Hornet"
	FilterEffectFlagFlagtype_MORNINGGLORY FilterEffectFlagFlagtype = "MorningGlory"
	FilterEffectFlagFlagtype_CANNOT_RESURRECT FilterEffectFlagFlagtype = "cannot-resurrect"
	FilterEffectFlagFlagtype_ENABLE_GUILD_BATTLE_FIELD FilterEffectFlagFlagtype = "enable-guild-battle-field"
	FilterEffectFlagFlagtype_IMMUNE_LINK FilterEffectFlagFlagtype = "Immune-link"
	FilterEffectFlagFlagtype_GHOSTX0 FilterEffectFlagFlagtype = "GhostX0"
	FilterEffectFlagFlagtype_GHOSTX1 FilterEffectFlagFlagtype = "GhostX1"
	FilterEffectFlagFlagtype_GHOSTX2 FilterEffectFlagFlagtype = "GhostX2"
	FilterEffectFlagFlagtype_GHOSTX3 FilterEffectFlagFlagtype = "GhostX3"
	FilterEffectFlagFlagtype_THORNBUS FilterEffectFlagFlagtype = "Thornbus"
	FilterEffectFlagFlagtype_BLOODBURST FilterEffectFlagFlagtype = "BloodBurst"
	FilterEffectFlagFlagtype_ADVENTMARK1 FilterEffectFlagFlagtype = "AdventMark1"
	FilterEffectFlagFlagtype_ADVENTMARK2 FilterEffectFlagFlagtype = "AdventMark2"
	FilterEffectFlagFlagtype_HYPERMOVE FilterEffectFlagFlagtype = "HyperMove"
	FilterEffectFlagFlagtype_TALISMAN FilterEffectFlagFlagtype = "Talisman"
	FilterEffectFlagFlagtype_SPECTOR01 FilterEffectFlagFlagtype = "Spector01"
	FilterEffectFlagFlagtype_SPECTOR02 FilterEffectFlagFlagtype = "Spector02"
	FilterEffectFlagFlagtype_SPECTOR03 FilterEffectFlagFlagtype = "Spector03"
	FilterEffectFlagFlagtype_PHANTOMSOUL FilterEffectFlagFlagtype = "Phantomsoul"
	FilterEffectFlagFlagtype_BLUESKY FilterEffectFlagFlagtype = "BlueSky"
	FilterEffectFlagFlagtype_EGOAUTOPARRY FilterEffectFlagFlagtype = "EgoAutoParry"
	FilterEffectFlagFlagtype_PIERCE FilterEffectFlagFlagtype = "Pierce"
	FilterEffectFlagFlagtype_BURN FilterEffectFlagFlagtype = "burn"
	FilterEffectFlagFlagtype_ATTACKGLIDE FilterEffectFlagFlagtype = "AttackGlide"
	FilterEffectFlagFlagtype_SECONDGAUGESTOPPED FilterEffectFlagFlagtype = "SecondGaugeStopped"
	FilterEffectFlagFlagtype_BIGBOSSJUMP FilterEffectFlagFlagtype = "BigBossJump"
	FilterEffectFlagFlagtype_BIGBOSSSTATE_1 FilterEffectFlagFlagtype = "BigBossState-1"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_1 FilterEffectFlagFlagtype = "JobSkillFlag-1"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_2 FilterEffectFlagFlagtype = "JobSkillFlag-2"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_3 FilterEffectFlagFlagtype = "JobSkillFlag-3"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_4 FilterEffectFlagFlagtype = "JobSkillFlag-4"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_5 FilterEffectFlagFlagtype = "JobSkillFlag-5"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_6 FilterEffectFlagFlagtype = "JobSkillFlag-6"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_7 FilterEffectFlagFlagtype = "JobSkillFlag-7"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_8 FilterEffectFlagFlagtype = "JobSkillFlag-8"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_9 FilterEffectFlagFlagtype = "JobSkillFlag-9"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_10 FilterEffectFlagFlagtype = "JobSkillFlag-10"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_11 FilterEffectFlagFlagtype = "JobSkillFlag-11"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_12 FilterEffectFlagFlagtype = "JobSkillFlag-12"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_13 FilterEffectFlagFlagtype = "JobSkillFlag-13"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_14 FilterEffectFlagFlagtype = "JobSkillFlag-14"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_15 FilterEffectFlagFlagtype = "JobSkillFlag-15"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_16 FilterEffectFlagFlagtype = "JobSkillFlag-16"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_17 FilterEffectFlagFlagtype = "JobSkillFlag-17"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_18 FilterEffectFlagFlagtype = "JobSkillFlag-18"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_19 FilterEffectFlagFlagtype = "JobSkillFlag-19"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_20 FilterEffectFlagFlagtype = "JobSkillFlag-20"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_21 FilterEffectFlagFlagtype = "JobSkillFlag-21"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_22 FilterEffectFlagFlagtype = "JobSkillFlag-22"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_23 FilterEffectFlagFlagtype = "JobSkillFlag-23"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_24 FilterEffectFlagFlagtype = "JobSkillFlag-24"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_25 FilterEffectFlagFlagtype = "JobSkillFlag-25"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_26 FilterEffectFlagFlagtype = "JobSkillFlag-26"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_27 FilterEffectFlagFlagtype = "JobSkillFlag-27"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_28 FilterEffectFlagFlagtype = "JobSkillFlag-28"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_29 FilterEffectFlagFlagtype = "JobSkillFlag-29"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_30 FilterEffectFlagFlagtype = "JobSkillFlag-30"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_31 FilterEffectFlagFlagtype = "JobSkillFlag-31"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_32 FilterEffectFlagFlagtype = "JobSkillFlag-32"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_33 FilterEffectFlagFlagtype = "JobSkillFlag-33"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_34 FilterEffectFlagFlagtype = "JobSkillFlag-34"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_35 FilterEffectFlagFlagtype = "JobSkillFlag-35"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_36 FilterEffectFlagFlagtype = "JobSkillFlag-36"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_37 FilterEffectFlagFlagtype = "JobSkillFlag-37"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_38 FilterEffectFlagFlagtype = "JobSkillFlag-38"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_39 FilterEffectFlagFlagtype = "JobSkillFlag-39"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_40 FilterEffectFlagFlagtype = "JobSkillFlag-40"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_41 FilterEffectFlagFlagtype = "JobSkillFlag-41"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_42 FilterEffectFlagFlagtype = "JobSkillFlag-42"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_43 FilterEffectFlagFlagtype = "JobSkillFlag-43"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_44 FilterEffectFlagFlagtype = "JobSkillFlag-44"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_45 FilterEffectFlagFlagtype = "JobSkillFlag-45"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_46 FilterEffectFlagFlagtype = "JobSkillFlag-46"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_47 FilterEffectFlagFlagtype = "JobSkillFlag-47"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_48 FilterEffectFlagFlagtype = "JobSkillFlag-48"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_49 FilterEffectFlagFlagtype = "JobSkillFlag-49"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_50 FilterEffectFlagFlagtype = "JobSkillFlag-50"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_51 FilterEffectFlagFlagtype = "JobSkillFlag-51"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_52 FilterEffectFlagFlagtype = "JobSkillFlag-52"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_53 FilterEffectFlagFlagtype = "JobSkillFlag-53"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_54 FilterEffectFlagFlagtype = "JobSkillFlag-54"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_55 FilterEffectFlagFlagtype = "JobSkillFlag-55"
	FilterEffectFlagFlagtype_JOBSKILLFLAG_56 FilterEffectFlagFlagtype = "JobSkillFlag-56"
	FilterEffectFlagFlagtype_NPC_SKILL_1 FilterEffectFlagFlagtype = "npc-skill-1"
	FilterEffectFlagFlagtype_NPC_SKILL_2 FilterEffectFlagFlagtype = "npc-skill-2"
	FilterEffectFlagFlagtype_NPC_SKILL_3 FilterEffectFlagFlagtype = "npc-skill-3"
	FilterEffectFlagFlagtype_NPC_SKILL_4 FilterEffectFlagFlagtype = "npc-skill-4"
	FilterEffectFlagFlagtype_NPC_SKILL_5 FilterEffectFlagFlagtype = "npc-skill-5"
	FilterEffectFlagFlagtype_NPC_SKILL_6 FilterEffectFlagFlagtype = "npc-skill-6"
	FilterEffectFlagFlagtype_NPC_SKILL_7 FilterEffectFlagFlagtype = "npc-skill-7"
	FilterEffectFlagFlagtype_NPC_SKILL_8 FilterEffectFlagFlagtype = "npc-skill-8"
	FilterEffectFlagFlagtype_NPC_SKILL_9 FilterEffectFlagFlagtype = "npc-skill-9"
	FilterEffectFlagFlagtype_NPC_SKILL_10 FilterEffectFlagFlagtype = "npc-skill-10"
	FilterEffectFlagFlagtype_NPC_SKILL_11 FilterEffectFlagFlagtype = "npc-skill-11"
	FilterEffectFlagFlagtype_NPC_SKILL_12 FilterEffectFlagFlagtype = "npc-skill-12"
	FilterEffectFlagFlagtype_STUN_MISS FilterEffectFlagFlagtype = "stun-miss"
	FilterEffectFlagFlagtype_DOWN_MISS FilterEffectFlagFlagtype = "down-miss"
	FilterEffectFlagFlagtype_STRUGGLE FilterEffectFlagFlagtype = "Struggle"
	FilterEffectFlagFlagtype_BOUTIQUEFREE FilterEffectFlagFlagtype = "boutiquefree"
	FilterEffectFlagFlagtype_TUMBLING_BLOCK FilterEffectFlagFlagtype = "tumbling-block"
	FilterEffectFlagFlagtype_PEACEAREA FilterEffectFlagFlagtype = "PeaceArea"
	FilterEffectFlagFlagtype_PERFECT_DODGED FilterEffectFlagFlagtype = "perfect-dodged"
	FilterEffectFlagFlagtype_KNEEL_MISS FilterEffectFlagFlagtype = "kneel-miss"
	FilterEffectFlagFlagtype_GLYPH_1 FilterEffectFlagFlagtype = "glyph-1"
	FilterEffectFlagFlagtype_GLYPH_2 FilterEffectFlagFlagtype = "glyph-2"
	FilterEffectFlagFlagtype_GLYPH_3 FilterEffectFlagFlagtype = "glyph-3"
	FilterEffectFlagFlagtype_GLYPH_4 FilterEffectFlagFlagtype = "glyph-4"
	FilterEffectFlagFlagtype_GLYPH_5 FilterEffectFlagFlagtype = "glyph-5"
	FilterEffectFlagFlagtype_GLYPH_6 FilterEffectFlagFlagtype = "glyph-6"
	FilterEffectFlagFlagtype_GLYPH_7 FilterEffectFlagFlagtype = "glyph-7"
	FilterEffectFlagFlagtype_GLYPH_8 FilterEffectFlagFlagtype = "glyph-8"
	FilterEffectFlagFlagtype_GLYPH_9 FilterEffectFlagFlagtype = "glyph-9"
	FilterEffectFlagFlagtype_GLYPH_10 FilterEffectFlagFlagtype = "glyph-10"
	FilterEffectFlagFlagtype_GLYPH_11 FilterEffectFlagFlagtype = "glyph-11"
	FilterEffectFlagFlagtype_GLYPH_12 FilterEffectFlagFlagtype = "glyph-12"
	FilterEffectFlagFlagtype_GLYPH_13 FilterEffectFlagFlagtype = "glyph-13"
	FilterEffectFlagFlagtype_GLYPH_14 FilterEffectFlagFlagtype = "glyph-14"
	FilterEffectFlagFlagtype_GLYPH_15 FilterEffectFlagFlagtype = "glyph-15"
	FilterEffectFlagFlagtype_GLYPH_16 FilterEffectFlagFlagtype = "glyph-16"
	FilterEffectFlagFlagtype_GLYPH_17 FilterEffectFlagFlagtype = "glyph-17"
	FilterEffectFlagFlagtype_GLYPH_18 FilterEffectFlagFlagtype = "glyph-18"
	FilterEffectFlagFlagtype_GLYPH_19 FilterEffectFlagFlagtype = "glyph-19"
	FilterEffectFlagFlagtype_GLYPH_20 FilterEffectFlagFlagtype = "glyph-20"
	FilterEffectFlagFlagtype_BREAK_1 FilterEffectFlagFlagtype = "Break-1"
	FilterEffectFlagFlagtype_BREAK_2 FilterEffectFlagFlagtype = "Break-2"
	FilterEffectFlagFlagtype_BREAK_3 FilterEffectFlagFlagtype = "Break-3"
	FilterEffectFlagFlagtype_CONDITION_EVENT_1 FilterEffectFlagFlagtype = "condition-event-1"
	FilterEffectFlagFlagtype_CONDITION_EVENT_2 FilterEffectFlagFlagtype = "condition-event-2"
	FilterEffectFlagFlagtype_CONDITION_EVENT_3 FilterEffectFlagFlagtype = "condition-event-3"
	FilterEffectFlagFlagtype_CONDITION_EVENT_4 FilterEffectFlagFlagtype = "condition-event-4"
	FilterEffectFlagFlagtype_CONDITION_EVENT_5 FilterEffectFlagFlagtype = "condition-event-5"
	FilterEffectFlagFlagtype_CONDITION_EVENT_6 FilterEffectFlagFlagtype = "condition-event-6"
	FilterEffectFlagFlagtype_CONDITION_EVENT_7 FilterEffectFlagFlagtype = "condition-event-7"
	FilterEffectFlagFlagtype_CONDITION_EVENT_8 FilterEffectFlagFlagtype = "condition-event-8"
	FilterEffectFlagFlagtype_CONDITION_EVENT_9 FilterEffectFlagFlagtype = "condition-event-9"
	FilterEffectFlagFlagtype_CONDITION_EVENT_10 FilterEffectFlagFlagtype = "condition-event-10"
	FilterEffectFlagFlagtype_LINKED FilterEffectFlagFlagtype = "linked"
)

func (t *FilterEffectFlagFlagtype) UnmarshalText(text []byte) error {
	*t = FilterEffectFlagFlagtype(string(text))
	return nil
}


// FilterFaction 子结构
type FilterFaction struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterActiveFaction 子结构
type FilterActiveFaction struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterDeactivatedFaction 子结构
type FilterDeactivatedFaction struct {
}

// FilterFactionReputation 子结构
type FilterFactionReputation struct {
	Op     FilterFactionReputationOp `bns:"op;required:true;max:0" json:"op" xml:"op,attr"`
	Value  int16 `bns:"value;required:true;min:-32768;max:32767" json:"value" xml:"value,attr"`
}

// FilterFactionReputationOp 枚举类型定义
type FilterFactionReputationOp string

const (
	FilterFactionReputationOp_EQ FilterFactionReputationOp = "eq"
	FilterFactionReputationOp_NEQ FilterFactionReputationOp = "neq"
	FilterFactionReputationOp_GT FilterFactionReputationOp = "gt"
	FilterFactionReputationOp_GE FilterFactionReputationOp = "ge"
	FilterFactionReputationOp_LT FilterFactionReputationOp = "lt"
	FilterFactionReputationOp_LE FilterFactionReputationOp = "le"
)

func (t *FilterFactionReputationOp) UnmarshalText(text []byte) error {
	*t = FilterFactionReputationOp(string(text))
	return nil
}


// FilterFactionLevel 子结构
type FilterFactionLevel struct {
	Op     FilterFactionLevelOp `bns:"op;required:true;max:0" json:"op" xml:"op,attr"`
	Value  int16 `bns:"value;required:true;min:-32768;max:32767" json:"value" xml:"value,attr"`
}

// FilterFactionLevelOp 枚举类型定义
type FilterFactionLevelOp string

const (
	FilterFactionLevelOp_EQ FilterFactionLevelOp = "eq"
	FilterFactionLevelOp_NEQ FilterFactionLevelOp = "neq"
	FilterFactionLevelOp_GT FilterFactionLevelOp = "gt"
	FilterFactionLevelOp_GE FilterFactionLevelOp = "ge"
	FilterFactionLevelOp_LT FilterFactionLevelOp = "lt"
	FilterFactionLevelOp_LE FilterFactionLevelOp = "le"
)

func (t *FilterFactionLevelOp) UnmarshalText(text []byte) error {
	*t = FilterFactionLevelOp(string(text))
	return nil
}


// FilterEffectAttribute 子结构
type FilterEffectAttribute struct {
	Value   FilterEffectAttributeValue `bns:"value;repeat:4;max:0;default:none" json:"value" xml:"value,attr"`
	Either  bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterEffectAttributeValue 枚举类型定义
type FilterEffectAttributeValue string

const (
	FilterEffectAttributeValue_NONE FilterEffectAttributeValue = "none"
	FilterEffectAttributeValue_회복 FilterEffectAttributeValue = "회복"
	FilterEffectAttributeValue_진드기 FilterEffectAttributeValue = "진드기"
	FilterEffectAttributeValue_불 FilterEffectAttributeValue = "불"
	FilterEffectAttributeValue_은사 FilterEffectAttributeValue = "은사"
	FilterEffectAttributeValue_거미줄 FilterEffectAttributeValue = "거미줄"
	FilterEffectAttributeValue_독 FilterEffectAttributeValue = "독"
	FilterEffectAttributeValue_은신 FilterEffectAttributeValue = "은신"
	FilterEffectAttributeValue_투명 FilterEffectAttributeValue = "투명"
	FilterEffectAttributeValue_광기 FilterEffectAttributeValue = "광기"
	FilterEffectAttributeValue_얼음감옥 FilterEffectAttributeValue = "얼음감옥"
	FilterEffectAttributeValue_독나방 FilterEffectAttributeValue = "독나방"
	FilterEffectAttributeValue_가젯드랍 FilterEffectAttributeValue = "가젯드랍"
	FilterEffectAttributeValue_다운 FilterEffectAttributeValue = "다운"
	FilterEffectAttributeValue_넉백대시 FilterEffectAttributeValue = "넉백대시"
	FilterEffectAttributeValue_방어불가 FilterEffectAttributeValue = "방어불가"
	FilterEffectAttributeValue_도발 FilterEffectAttributeValue = "도발"
	FilterEffectAttributeValue_도망 FilterEffectAttributeValue = "도망"
	FilterEffectAttributeValue_이동불가 FilterEffectAttributeValue = "이동불가"
	FilterEffectAttributeValue_대시불가 FilterEffectAttributeValue = "대시불가"
	FilterEffectAttributeValue_감속 FilterEffectAttributeValue = "감속"
	FilterEffectAttributeValue_기절 FilterEffectAttributeValue = "기절"
	FilterEffectAttributeValue_얼어붙음 FilterEffectAttributeValue = "얼어붙음"
	FilterEffectAttributeValue_행동불가 FilterEffectAttributeValue = "행동불가"
	FilterEffectAttributeValue_출혈 FilterEffectAttributeValue = "출혈"
	FilterEffectAttributeValue_치유 FilterEffectAttributeValue = "치유"
	FilterEffectAttributeValue_얼음 FilterEffectAttributeValue = "얼음"
	FilterEffectAttributeValue_맹독 FilterEffectAttributeValue = "맹독"
	FilterEffectAttributeValue_막기 FilterEffectAttributeValue = "막기"
	FilterEffectAttributeValue_속박 FilterEffectAttributeValue = "속박"
	FilterEffectAttributeValue_제압 FilterEffectAttributeValue = "제압"
	FilterEffectAttributeValue_위치바꾸기 FilterEffectAttributeValue = "위치바꾸기"
	FilterEffectAttributeValue_장악연계 FilterEffectAttributeValue = "장악연계"
	FilterEffectAttributeValue_무적 FilterEffectAttributeValue = "무적"
	FilterEffectAttributeValue_멍해짐 FilterEffectAttributeValue = "멍해짐"
	FilterEffectAttributeValue_앞차기 FilterEffectAttributeValue = "앞차기"
	FilterEffectAttributeValue_혼절 FilterEffectAttributeValue = "혼절"
	FilterEffectAttributeValue_광폭해짐 FilterEffectAttributeValue = "광폭해짐"
	FilterEffectAttributeValue_공중 FilterEffectAttributeValue = "공중"
	FilterEffectAttributeValue_그로기 FilterEffectAttributeValue = "그로기"
	FilterEffectAttributeValue_난무 FilterEffectAttributeValue = "난무"
	FilterEffectAttributeValue_넉백 FilterEffectAttributeValue = "넉백"
	FilterEffectAttributeValue_흡공 FilterEffectAttributeValue = "흡공"
	FilterEffectAttributeValue_퀘스트_1 FilterEffectAttributeValue = "퀘스트-1"
	FilterEffectAttributeValue_퀘스트_2 FilterEffectAttributeValue = "퀘스트-2"
	FilterEffectAttributeValue_퀘스트_3 FilterEffectAttributeValue = "퀘스트-3"
	FilterEffectAttributeValue_퀘스트_4 FilterEffectAttributeValue = "퀘스트-4"
	FilterEffectAttributeValue_퀘스트_5 FilterEffectAttributeValue = "퀘스트-5"
	FilterEffectAttributeValue_대상공중 FilterEffectAttributeValue = "대상공중"
	FilterEffectAttributeValue_보스_1 FilterEffectAttributeValue = "보스-1"
	FilterEffectAttributeValue_보스_2 FilterEffectAttributeValue = "보스-2"
	FilterEffectAttributeValue_보스_3 FilterEffectAttributeValue = "보스-3"
	FilterEffectAttributeValue_보스대쉬 FilterEffectAttributeValue = "보스대쉬"
	FilterEffectAttributeValue_그림자 FilterEffectAttributeValue = "그림자"
	FilterEffectAttributeValue_중첩불가1 FilterEffectAttributeValue = "중첩불가1"
	FilterEffectAttributeValue_중첩불가2 FilterEffectAttributeValue = "중첩불가2"
	FilterEffectAttributeValue_조건만족 FilterEffectAttributeValue = "조건만족"
	FilterEffectAttributeValue_소환사독 FilterEffectAttributeValue = "소환사독"
	FilterEffectAttributeValue_탱킹장판 FilterEffectAttributeValue = "탱킹장판"
	FilterEffectAttributeValue_검막 FilterEffectAttributeValue = "검막"
	FilterEffectAttributeValue_비트 FilterEffectAttributeValue = "비트"
	FilterEffectAttributeValue_홍옥 FilterEffectAttributeValue = "홍옥"
	FilterEffectAttributeValue_녹주석 FilterEffectAttributeValue = "녹주석"
	FilterEffectAttributeValue_보스저항_1 FilterEffectAttributeValue = "보스저항-1"
	FilterEffectAttributeValue_보스저항_2 FilterEffectAttributeValue = "보스저항-2"
	FilterEffectAttributeValue_보스저항_3 FilterEffectAttributeValue = "보스저항-3"
	FilterEffectAttributeValue_보스저항_4 FilterEffectAttributeValue = "보스저항-4"
	FilterEffectAttributeValue_보스저항_5 FilterEffectAttributeValue = "보스저항-5"
	FilterEffectAttributeValue_낙인저항_1 FilterEffectAttributeValue = "낙인저항-1"
	FilterEffectAttributeValue_낙인저항_2 FilterEffectAttributeValue = "낙인저항-2"
	FilterEffectAttributeValue_낙인저항_3 FilterEffectAttributeValue = "낙인저항-3"
	FilterEffectAttributeValue_낙인저항_4 FilterEffectAttributeValue = "낙인저항-4"
	FilterEffectAttributeValue_마성_1 FilterEffectAttributeValue = "마성-1"
	FilterEffectAttributeValue_마성_2 FilterEffectAttributeValue = "마성-2"
	FilterEffectAttributeValue_마성_3 FilterEffectAttributeValue = "마성-3"
	FilterEffectAttributeValue_마성_4 FilterEffectAttributeValue = "마성-4"
	FilterEffectAttributeValue_주술체 FilterEffectAttributeValue = "주술체"
	FilterEffectAttributeValue_소울 FilterEffectAttributeValue = "소울"
	FilterEffectAttributeValue_부적 FilterEffectAttributeValue = "부적"
	FilterEffectAttributeValue_환마 FilterEffectAttributeValue = "환마"
	FilterEffectAttributeValue_반사 FilterEffectAttributeValue = "반사"
	FilterEffectAttributeValue_NPC_1 FilterEffectAttributeValue = "NPC-1"
	FilterEffectAttributeValue_NPC_2 FilterEffectAttributeValue = "NPC-2"
	FilterEffectAttributeValue_NPC_3 FilterEffectAttributeValue = "NPC-3"
	FilterEffectAttributeValue_NPC_4 FilterEffectAttributeValue = "NPC-4"
	FilterEffectAttributeValue_NPC_5 FilterEffectAttributeValue = "NPC-5"
	FilterEffectAttributeValue_NPC_6 FilterEffectAttributeValue = "NPC-6"
	FilterEffectAttributeValue_NPC_7 FilterEffectAttributeValue = "NPC-7"
	FilterEffectAttributeValue_NPC_8 FilterEffectAttributeValue = "NPC-8"
	FilterEffectAttributeValue_NPC_9 FilterEffectAttributeValue = "NPC-9"
	FilterEffectAttributeValue_NPC_10 FilterEffectAttributeValue = "NPC-10"
	FilterEffectAttributeValue_낙인저항_5 FilterEffectAttributeValue = "낙인저항-5"
	FilterEffectAttributeValue_낙인저항_6 FilterEffectAttributeValue = "낙인저항-6"
	FilterEffectAttributeValue_낙인저항_7 FilterEffectAttributeValue = "낙인저항-7"
	FilterEffectAttributeValue_낙인저항_8 FilterEffectAttributeValue = "낙인저항-8"
	FilterEffectAttributeValue_클래스_1 FilterEffectAttributeValue = "클래스-1"
	FilterEffectAttributeValue_클래스_2 FilterEffectAttributeValue = "클래스-2"
	FilterEffectAttributeValue_클래스_3 FilterEffectAttributeValue = "클래스-3"
	FilterEffectAttributeValue_클래스_4 FilterEffectAttributeValue = "클래스-4"
	FilterEffectAttributeValue_클래스_5 FilterEffectAttributeValue = "클래스-5"
	FilterEffectAttributeValue_클래스_6 FilterEffectAttributeValue = "클래스-6"
	FilterEffectAttributeValue_클래스_7 FilterEffectAttributeValue = "클래스-7"
	FilterEffectAttributeValue_클래스_8 FilterEffectAttributeValue = "클래스-8"
	FilterEffectAttributeValue_클래스_9 FilterEffectAttributeValue = "클래스-9"
	FilterEffectAttributeValue_클래스_10 FilterEffectAttributeValue = "클래스-10"
	FilterEffectAttributeValue_클래스_11 FilterEffectAttributeValue = "클래스-11"
	FilterEffectAttributeValue_클래스_12 FilterEffectAttributeValue = "클래스-12"
	FilterEffectAttributeValue_클래스_13 FilterEffectAttributeValue = "클래스-13"
	FilterEffectAttributeValue_클래스_14 FilterEffectAttributeValue = "클래스-14"
	FilterEffectAttributeValue_클래스_15 FilterEffectAttributeValue = "클래스-15"
	FilterEffectAttributeValue_클래스_16 FilterEffectAttributeValue = "클래스-16"
	FilterEffectAttributeValue_클래스_17 FilterEffectAttributeValue = "클래스-17"
	FilterEffectAttributeValue_클래스_18 FilterEffectAttributeValue = "클래스-18"
	FilterEffectAttributeValue_클래스_19 FilterEffectAttributeValue = "클래스-19"
	FilterEffectAttributeValue_클래스_20 FilterEffectAttributeValue = "클래스-20"
	FilterEffectAttributeValue_클래스_21 FilterEffectAttributeValue = "클래스-21"
	FilterEffectAttributeValue_클래스_22 FilterEffectAttributeValue = "클래스-22"
	FilterEffectAttributeValue_클래스_23 FilterEffectAttributeValue = "클래스-23"
	FilterEffectAttributeValue_클래스_24 FilterEffectAttributeValue = "클래스-24"
	FilterEffectAttributeValue_클래스_25 FilterEffectAttributeValue = "클래스-25"
	FilterEffectAttributeValue_클래스_26 FilterEffectAttributeValue = "클래스-26"
	FilterEffectAttributeValue_클래스_27 FilterEffectAttributeValue = "클래스-27"
	FilterEffectAttributeValue_클래스_28 FilterEffectAttributeValue = "클래스-28"
	FilterEffectAttributeValue_클래스_29 FilterEffectAttributeValue = "클래스-29"
	FilterEffectAttributeValue_클래스_30 FilterEffectAttributeValue = "클래스-30"
	FilterEffectAttributeValue_클래스_31 FilterEffectAttributeValue = "클래스-31"
	FilterEffectAttributeValue_클래스_32 FilterEffectAttributeValue = "클래스-32"
	FilterEffectAttributeValue_클래스_33 FilterEffectAttributeValue = "클래스-33"
	FilterEffectAttributeValue_클래스_34 FilterEffectAttributeValue = "클래스-34"
	FilterEffectAttributeValue_클래스_35 FilterEffectAttributeValue = "클래스-35"
	FilterEffectAttributeValue_클래스_36 FilterEffectAttributeValue = "클래스-36"
	FilterEffectAttributeValue_클래스_37 FilterEffectAttributeValue = "클래스-37"
	FilterEffectAttributeValue_클래스_38 FilterEffectAttributeValue = "클래스-38"
	FilterEffectAttributeValue_클래스_39 FilterEffectAttributeValue = "클래스-39"
	FilterEffectAttributeValue_클래스_40 FilterEffectAttributeValue = "클래스-40"
	FilterEffectAttributeValue_클래스_41 FilterEffectAttributeValue = "클래스-41"
	FilterEffectAttributeValue_클래스_42 FilterEffectAttributeValue = "클래스-42"
	FilterEffectAttributeValue_클래스_43 FilterEffectAttributeValue = "클래스-43"
	FilterEffectAttributeValue_클래스_44 FilterEffectAttributeValue = "클래스-44"
	FilterEffectAttributeValue_클래스_45 FilterEffectAttributeValue = "클래스-45"
	FilterEffectAttributeValue_클래스_46 FilterEffectAttributeValue = "클래스-46"
	FilterEffectAttributeValue_클래스_47 FilterEffectAttributeValue = "클래스-47"
	FilterEffectAttributeValue_클래스_48 FilterEffectAttributeValue = "클래스-48"
	FilterEffectAttributeValue_클래스_49 FilterEffectAttributeValue = "클래스-49"
	FilterEffectAttributeValue_클래스_50 FilterEffectAttributeValue = "클래스-50"
	FilterEffectAttributeValue_클래스_51 FilterEffectAttributeValue = "클래스-51"
	FilterEffectAttributeValue_클래스_52 FilterEffectAttributeValue = "클래스-52"
	FilterEffectAttributeValue_클래스_53 FilterEffectAttributeValue = "클래스-53"
	FilterEffectAttributeValue_클래스_54 FilterEffectAttributeValue = "클래스-54"
	FilterEffectAttributeValue_클래스_55 FilterEffectAttributeValue = "클래스-55"
	FilterEffectAttributeValue_클래스_56 FilterEffectAttributeValue = "클래스-56"
	FilterEffectAttributeValue_클래스_57 FilterEffectAttributeValue = "클래스-57"
	FilterEffectAttributeValue_클래스_58 FilterEffectAttributeValue = "클래스-58"
	FilterEffectAttributeValue_클래스_59 FilterEffectAttributeValue = "클래스-59"
	FilterEffectAttributeValue_클래스_60 FilterEffectAttributeValue = "클래스-60"
	FilterEffectAttributeValue_아이템조건_1 FilterEffectAttributeValue = "아이템조건-1"
	FilterEffectAttributeValue_어택글라이드 FilterEffectAttributeValue = "어택글라이드"
	FilterEffectAttributeValue_문양_1 FilterEffectAttributeValue = "문양-1"
	FilterEffectAttributeValue_문양_2 FilterEffectAttributeValue = "문양-2"
	FilterEffectAttributeValue_문양_3 FilterEffectAttributeValue = "문양-3"
	FilterEffectAttributeValue_문양_4 FilterEffectAttributeValue = "문양-4"
	FilterEffectAttributeValue_문양_5 FilterEffectAttributeValue = "문양-5"
	FilterEffectAttributeValue_문양_6 FilterEffectAttributeValue = "문양-6"
	FilterEffectAttributeValue_문양_7 FilterEffectAttributeValue = "문양-7"
	FilterEffectAttributeValue_문양_8 FilterEffectAttributeValue = "문양-8"
	FilterEffectAttributeValue_문양_9 FilterEffectAttributeValue = "문양-9"
	FilterEffectAttributeValue_문양_10 FilterEffectAttributeValue = "문양-10"
	FilterEffectAttributeValue_문양_11 FilterEffectAttributeValue = "문양-11"
	FilterEffectAttributeValue_문양_12 FilterEffectAttributeValue = "문양-12"
	FilterEffectAttributeValue_문양_13 FilterEffectAttributeValue = "문양-13"
	FilterEffectAttributeValue_문양_14 FilterEffectAttributeValue = "문양-14"
	FilterEffectAttributeValue_문양_15 FilterEffectAttributeValue = "문양-15"
	FilterEffectAttributeValue_문양_16 FilterEffectAttributeValue = "문양-16"
	FilterEffectAttributeValue_문양_17 FilterEffectAttributeValue = "문양-17"
	FilterEffectAttributeValue_문양_18 FilterEffectAttributeValue = "문양-18"
	FilterEffectAttributeValue_문양_19 FilterEffectAttributeValue = "문양-19"
	FilterEffectAttributeValue_문양_20 FilterEffectAttributeValue = "문양-20"
	FilterEffectAttributeValue_기믹_1 FilterEffectAttributeValue = "기믹-1"
	FilterEffectAttributeValue_기믹_2 FilterEffectAttributeValue = "기믹-2"
	FilterEffectAttributeValue_기믹_3 FilterEffectAttributeValue = "기믹-3"
	FilterEffectAttributeValue_기믹_4 FilterEffectAttributeValue = "기믹-4"
	FilterEffectAttributeValue_기믹_5 FilterEffectAttributeValue = "기믹-5"
	FilterEffectAttributeValue_던전보스_1 FilterEffectAttributeValue = "던전보스-1"
	FilterEffectAttributeValue_기믹_6 FilterEffectAttributeValue = "기믹-6"
	FilterEffectAttributeValue_기믹_7 FilterEffectAttributeValue = "기믹-7"
	FilterEffectAttributeValue_기믹_8 FilterEffectAttributeValue = "기믹-8"
	FilterEffectAttributeValue_기믹_9 FilterEffectAttributeValue = "기믹-9"
	FilterEffectAttributeValue_기믹_10 FilterEffectAttributeValue = "기믹-10"
	FilterEffectAttributeValue_중첩불가3 FilterEffectAttributeValue = "중첩불가3"
)

func (t *FilterEffectAttributeValue) UnmarshalText(text []byte) error {
	*t = FilterEffectAttributeValue(string(text))
	return nil
}


// FilterPc 子结构
type FilterPc struct {
}

// FilterWeaponType 子结构
type FilterWeaponType struct {
	WeaponType  FilterWeaponTypeWeaponType `bns:"weapon-type;repeat:4;max:0;default:none" json:"weapon-type" xml:"weapon-type,attr"`
	Either      bool `bns:"either;max:0;default:y" json:"either" xml:"either,attr"`
}

// FilterWeaponTypeWeaponType 枚举类型定义
type FilterWeaponTypeWeaponType string

const (
	FilterWeaponTypeWeaponType_NONE FilterWeaponTypeWeaponType = "none"
	FilterWeaponTypeWeaponType_BARE_HAND FilterWeaponTypeWeaponType = "bare-hand"
	FilterWeaponTypeWeaponType_SWORD FilterWeaponTypeWeaponType = "sword"
	FilterWeaponTypeWeaponType_GAUNTLET FilterWeaponTypeWeaponType = "gauntlet"
	FilterWeaponTypeWeaponType_AURA_BANGLE FilterWeaponTypeWeaponType = "aura-bangle"
	FilterWeaponTypeWeaponType_PISTOL FilterWeaponTypeWeaponType = "pistol"
	FilterWeaponTypeWeaponType_RIFLE FilterWeaponTypeWeaponType = "rifle"
	FilterWeaponTypeWeaponType_TWO_HANDED_AXE FilterWeaponTypeWeaponType = "two-handed-axe"
	FilterWeaponTypeWeaponType_BOW FilterWeaponTypeWeaponType = "bow"
	FilterWeaponTypeWeaponType_STAFF FilterWeaponTypeWeaponType = "staff"
	FilterWeaponTypeWeaponType_DAGGER FilterWeaponTypeWeaponType = "dagger"
	FilterWeaponTypeWeaponType_PET_1 FilterWeaponTypeWeaponType = "pet-1"
	FilterWeaponTypeWeaponType_PET_2 FilterWeaponTypeWeaponType = "pet-2"
	FilterWeaponTypeWeaponType_GUN FilterWeaponTypeWeaponType = "gun"
	FilterWeaponTypeWeaponType_GREAT_SWORD FilterWeaponTypeWeaponType = "great-sword"
	FilterWeaponTypeWeaponType_LONG_BOW FilterWeaponTypeWeaponType = "long-bow"
	FilterWeaponTypeWeaponType_SPEAR FilterWeaponTypeWeaponType = "spear"
	FilterWeaponTypeWeaponType_ORB FilterWeaponTypeWeaponType = "orb"
	FilterWeaponTypeWeaponType_DUAL_BLADE FilterWeaponTypeWeaponType = "dual-blade"
	FilterWeaponTypeWeaponType_INSTRUMENT FilterWeaponTypeWeaponType = "instrument"
)

func (t *FilterWeaponTypeWeaponType) UnmarshalText(text []byte) error {
	*t = FilterWeaponTypeWeaponType(string(text))
	return nil
}


// FilterPartyLeader 子结构
type FilterPartyLeader struct {
}

// FilterPartyMember 子结构
type FilterPartyMember struct {
}

// FilterInventory 子结构
type FilterInventory struct {
	Item    string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	Amount  int8 `bns:"amount;min:1;max:100;default:1" json:"amount" xml:"amount,attr"`
}

// FilterFieldItem 子结构
type FilterFieldItem struct {
	FieldItem  string `bns:"field-item;required:true;max:0" json:"field-item" xml:"field-item,attr"`
}

// FilterNpc 子结构
type FilterNpc struct {
}

// FilterNotNpc 子结构
type FilterNotNpc struct {
}

// FilterNpcId 子结构
type FilterNpcId struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterNpcConvoy 子结构
type FilterNpcConvoy struct {
	Convoy  bool `bns:"convoy;required:true;max:0" json:"convoy" xml:"convoy,attr"`
}

// FilterEnv 子结构
type FilterEnv struct {
}

// FilterEnvId 子结构
type FilterEnvId struct {
	Env2spawn  string `bns:"env2spawn;required:true;max:0" json:"env2spawn" xml:"env2spawn,attr"`
}

// FilterEnvState 子结构
type FilterEnvState struct {
	Env2State  FilterEnvStateEnv2State `bns:"env2-state;required:true;max:0" json:"env2-state" xml:"env2-state,attr"`
}

// FilterEnvStateEnv2State 枚举类型定义
type FilterEnvStateEnv2State string

const (
	FilterEnvStateEnv2State_NONE FilterEnvStateEnv2State = "none"
	FilterEnvStateEnv2State_OPEN FilterEnvStateEnv2State = "open"
	FilterEnvStateEnv2State_CLOSE FilterEnvStateEnv2State = "close"
	FilterEnvStateEnv2State_EMPTY FilterEnvStateEnv2State = "empty"
	FilterEnvStateEnv2State_STEP_1 FilterEnvStateEnv2State = "step-1"
	FilterEnvStateEnv2State_STEP_2 FilterEnvStateEnv2State = "step-2"
	FilterEnvStateEnv2State_STEP_3 FilterEnvStateEnv2State = "step-3"
	FilterEnvStateEnv2State_STEP_4 FilterEnvStateEnv2State = "step-4"
	FilterEnvStateEnv2State_STEP_5 FilterEnvStateEnv2State = "step-5"
	FilterEnvStateEnv2State_STEP_6 FilterEnvStateEnv2State = "step-6"
	FilterEnvStateEnv2State_STEP_7 FilterEnvStateEnv2State = "step-7"
)

func (t *FilterEnvStateEnv2State) UnmarshalText(text []byte) error {
	*t = FilterEnvStateEnv2State(string(text))
	return nil
}


// FilterEnvPrestate 子结构
type FilterEnvPrestate struct {
	Env2State  FilterEnvPrestateEnv2State `bns:"env2-state;required:true;max:0" json:"env2-state" xml:"env2-state,attr"`
}

// FilterEnvPrestateEnv2State 枚举类型定义
type FilterEnvPrestateEnv2State string

const (
	FilterEnvPrestateEnv2State_NONE FilterEnvPrestateEnv2State = "none"
	FilterEnvPrestateEnv2State_OPEN FilterEnvPrestateEnv2State = "open"
	FilterEnvPrestateEnv2State_CLOSE FilterEnvPrestateEnv2State = "close"
	FilterEnvPrestateEnv2State_EMPTY FilterEnvPrestateEnv2State = "empty"
	FilterEnvPrestateEnv2State_STEP_1 FilterEnvPrestateEnv2State = "step-1"
	FilterEnvPrestateEnv2State_STEP_2 FilterEnvPrestateEnv2State = "step-2"
	FilterEnvPrestateEnv2State_STEP_3 FilterEnvPrestateEnv2State = "step-3"
	FilterEnvPrestateEnv2State_STEP_4 FilterEnvPrestateEnv2State = "step-4"
	FilterEnvPrestateEnv2State_STEP_5 FilterEnvPrestateEnv2State = "step-5"
	FilterEnvPrestateEnv2State_STEP_6 FilterEnvPrestateEnv2State = "step-6"
	FilterEnvPrestateEnv2State_STEP_7 FilterEnvPrestateEnv2State = "step-7"
)

func (t *FilterEnvPrestateEnv2State) UnmarshalText(text []byte) error {
	*t = FilterEnvPrestateEnv2State(string(text))
	return nil
}


// FilterEnvHpPercent 子结构
type FilterEnvHpPercent struct {
	Op     FilterEnvHpPercentOp `bns:"op;required:true;max:0" json:"op" xml:"op,attr"`
	Value  int8 `bns:"value;required:true;max:100" json:"value" xml:"value,attr"`
}

// FilterEnvHpPercentOp 枚举类型定义
type FilterEnvHpPercentOp string

const (
	FilterEnvHpPercentOp_EQ FilterEnvHpPercentOp = "eq"
	FilterEnvHpPercentOp_NEQ FilterEnvHpPercentOp = "neq"
	FilterEnvHpPercentOp_GT FilterEnvHpPercentOp = "gt"
	FilterEnvHpPercentOp_GE FilterEnvHpPercentOp = "ge"
	FilterEnvHpPercentOp_LT FilterEnvHpPercentOp = "lt"
	FilterEnvHpPercentOp_LE FilterEnvHpPercentOp = "le"
)

func (t *FilterEnvHpPercentOp) UnmarshalText(text []byte) error {
	*t = FilterEnvHpPercentOp(string(text))
	return nil
}


// FilterSkill 子结构
type FilterSkill struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterSkillId 子结构
type FilterSkillId struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterSkill3 子结构
type FilterSkill3 struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterSkill3Id 子结构
type FilterSkill3Id struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterEffectId 子结构
type FilterEffectId struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterEffectStackCount 子结构
type FilterEffectStackCount struct {
	EffectType  string `bns:"effect-type;required:true;max:0" json:"effect-type" xml:"effect-type,attr"`
	EffectSlot  FilterEffectStackCountEffectSlot `bns:"effect-slot;required:true;max:0" json:"effect-slot" xml:"effect-slot,attr"`
	TermOp      FilterEffectStackCountTermOp `bns:"term-op;max:0;default:none" json:"term-op" xml:"term-op,attr"`
	Op          FilterEffectStackCountOp `bns:"op;repeat:2;max:0;default:eq" json:"op" xml:"op,attr"`
	Value       []int64 `bns:"value;repeat:2;min:-9223372036854775807;max:9223372036854775807;default:0" json:"value" xml:"value,attr"`
}

// FilterEffectStackCountEffectSlot 枚举类型定义
type FilterEffectStackCountEffectSlot string

const (
	FilterEffectStackCountEffectSlot_ALL FilterEffectStackCountEffectSlot = "all"
	FilterEffectStackCountEffectSlot_BUFF FilterEffectStackCountEffectSlot = "buff"
	FilterEffectStackCountEffectSlot_DEBUFF FilterEffectStackCountEffectSlot = "debuff"
)

func (t *FilterEffectStackCountEffectSlot) UnmarshalText(text []byte) error {
	*t = FilterEffectStackCountEffectSlot(string(text))
	return nil
}


// FilterEffectStackCountTermOp 枚举类型定义
type FilterEffectStackCountTermOp string

const (
	FilterEffectStackCountTermOp_NONE FilterEffectStackCountTermOp = "none"
	FilterEffectStackCountTermOp_AND FilterEffectStackCountTermOp = "and"
	FilterEffectStackCountTermOp_OR FilterEffectStackCountTermOp = "or"
)

func (t *FilterEffectStackCountTermOp) UnmarshalText(text []byte) error {
	*t = FilterEffectStackCountTermOp(string(text))
	return nil
}


// FilterEffectStackCountOp 枚举类型定义
type FilterEffectStackCountOp string

const (
	FilterEffectStackCountOp_EQ FilterEffectStackCountOp = "eq"
	FilterEffectStackCountOp_NEQ FilterEffectStackCountOp = "neq"
	FilterEffectStackCountOp_GT FilterEffectStackCountOp = "gt"
	FilterEffectStackCountOp_GE FilterEffectStackCountOp = "ge"
	FilterEffectStackCountOp_LT FilterEffectStackCountOp = "lt"
	FilterEffectStackCountOp_LE FilterEffectStackCountOp = "le"
)

func (t *FilterEffectStackCountOp) UnmarshalText(text []byte) error {
	*t = FilterEffectStackCountOp(string(text))
	return nil
}


// FilterQuestComplete 子结构
type FilterQuestComplete struct {
	Quest        string `bns:"quest;required:true;max:0" json:"quest" xml:"quest,attr"`
	MissionStep  int8 `bns:"mission-step;max:16;default:0" json:"mission-step" xml:"mission-step,attr"`
	Count        int16 `bns:"count;max:100;default:1" json:"count" xml:"count,attr"`
	CountOp      FilterQuestCompleteCountOp `bns:"count-op;max:0;default:ge" json:"count-op" xml:"count-op,attr"`
}

// FilterQuestCompleteCountOp 枚举类型定义
type FilterQuestCompleteCountOp string

const (
	FilterQuestCompleteCountOp_EQ FilterQuestCompleteCountOp = "eq"
	FilterQuestCompleteCountOp_NEQ FilterQuestCompleteCountOp = "neq"
	FilterQuestCompleteCountOp_GT FilterQuestCompleteCountOp = "gt"
	FilterQuestCompleteCountOp_GE FilterQuestCompleteCountOp = "ge"
	FilterQuestCompleteCountOp_LT FilterQuestCompleteCountOp = "lt"
	FilterQuestCompleteCountOp_LE FilterQuestCompleteCountOp = "le"
)

func (t *FilterQuestCompleteCountOp) UnmarshalText(text []byte) error {
	*t = FilterQuestCompleteCountOp(string(text))
	return nil
}


// FilterQuestNotComplete 子结构
type FilterQuestNotComplete struct {
	Quest  string `bns:"quest;required:true;max:0" json:"quest" xml:"quest,attr"`
}

// FilterActSequence 子结构
type FilterActSequence struct {
}

// FilterSummoned 子结构
type FilterSummoned struct {
}

// FilterNotSummoned 子结构
type FilterNotSummoned struct {
}

// FilterLinkLaserTerminateReason 子结构
type FilterLinkLaserTerminateReason struct {
}

// FilterContentQuotaCharge 子结构
type FilterContentQuotaCharge struct {
	ContentQuota  string `bns:"content-quota;required:true;max:0" json:"content-quota" xml:"content-quota,attr"`
	Op            FilterContentQuotaChargeOp `bns:"op;required:true;max:0" json:"op" xml:"op,attr"`
	ChargeValue   int64 `bns:"charge-value;required:true;min:-9223372036854775807;max:9223372036854775807" json:"charge-value" xml:"charge-value,attr"`
}

// FilterContentQuotaChargeOp 枚举类型定义
type FilterContentQuotaChargeOp string

const (
	FilterContentQuotaChargeOp_EQ FilterContentQuotaChargeOp = "eq"
	FilterContentQuotaChargeOp_NEQ FilterContentQuotaChargeOp = "neq"
	FilterContentQuotaChargeOp_GT FilterContentQuotaChargeOp = "gt"
	FilterContentQuotaChargeOp_GE FilterContentQuotaChargeOp = "ge"
	FilterContentQuotaChargeOp_LT FilterContentQuotaChargeOp = "lt"
	FilterContentQuotaChargeOp_LE FilterContentQuotaChargeOp = "le"
)

func (t *FilterContentQuotaChargeOp) UnmarshalText(text []byte) error {
	*t = FilterContentQuotaChargeOp(string(text))
	return nil
}


// FilterCinematic 子结构
type FilterCinematic struct {
	Value  string `bns:"value;required:true;max:0" json:"value" xml:"value,attr"`
}

// FilterDungeon 子结构
type FilterDungeon struct {
}

package game

import (
	"bnszs-data/models"
)

// Npc 模型
type Npc struct {
	models.Record
	Alias                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                                      string `bns:"name;max:50" json:"name" xml:"name,attr"`
	Title                                     string `bns:"title;max:64" json:"title" xml:"title,attr"`
	Name2                                     string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Title2                                    string `bns:"title2;max:0" json:"title2" xml:"title2,attr"`
	BossNpc                                   string `bns:"boss-npc;max:0" json:"boss-npc" xml:"boss-npc,attr"`
	SoulNpc                                   bool `bns:"soul-npc;max:0;default:n" json:"soul-npc" xml:"soul-npc,attr"`
	BossType                                  NpcBossType `bns:"boss-type;max:0;default:none" json:"boss-type" xml:"boss-type,attr"`
	WriteCombatLog                            bool `bns:"write-combat-log;max:0;default:n" json:"write-combat-log" xml:"write-combat-log,attr"`
	Radius                                    models.Distance `bns:"radius;max:5000;default:0" json:"radius" xml:"radius,attr"`
	Scale                                     int16 `bns:"scale;max:10000;default:1000" json:"scale" xml:"scale,attr"`
	WalkSpeed                                 models.Velocity `bns:"walk-speed;max:8000;default:0" json:"walk-speed" xml:"walk-speed,attr"`
	RunSpeed                                  models.Velocity `bns:"run-speed;max:8000;default:0" json:"run-speed" xml:"run-speed,attr"`
	NeutralHostile                            NpcNeutralHostile `bns:"neutral-hostile;max:0;default:fightback" json:"neutral-hostile" xml:"neutral-hostile,attr"`
	Offensive                                 bool `bns:"offensive;max:0;default:n" json:"offensive" xml:"offensive,attr"`
	ImmuneSkillAttribute                      NpcImmuneSkillAttribute `bns:"immune-skill-attribute;repeat:8;max:0;default:none" json:"immune-skill-attribute" xml:"immune-skill-attribute,attr"`
	ImmuneEffectAttribute                     NpcImmuneEffectAttribute `bns:"immune-effect-attribute;repeat:20;max:0;default:none" json:"immune-effect-attribute" xml:"immune-effect-attribute,attr"`
	ImmuneBreakerAttribute                    NpcImmuneBreakerAttribute `bns:"immune-breaker-attribute;repeat:8;max:0;default:none" json:"immune-breaker-attribute" xml:"immune-breaker-attribute,attr"`
	ImmuneBreakerCount                        int8 `bns:"immune-breaker-count;min:-128;max:127;default:0" json:"immune-breaker-count" xml:"immune-breaker-count,attr"`
	ImmuneBreakerInitDuration                 string `bns:"immune-breaker-init-duration;min:-2147483647;default:0" json:"immune-breaker-init-duration" xml:"immune-breaker-init-duration,attr"`
	ImmuneBreakerShow                         []string `bns:"immune-breaker-show;repeat:8;max:256" json:"immune-breaker-show" xml:"immune-breaker-show,attr"`
	Store                                     string `bns:"store;max:0" json:"store" xml:"store,attr"`
	StoreByItem                               string `bns:"store-by-item;max:0" json:"store-by-item" xml:"store-by-item,attr"`
	Store2                                    []string `bns:"store2;repeat:6;max:0" json:"store2" xml:"store2,attr"`
	Teleport                                  string `bns:"teleport;max:0" json:"teleport" xml:"teleport,attr"`
	Repairer                                  bool `bns:"repairer;max:0;default:n" json:"repairer" xml:"repairer,attr"`
	Production                                NpcProduction `bns:"production;max:0;default:none" json:"production" xml:"production,attr"`
	Market                                    bool `bns:"market;max:0;default:n" json:"market" xml:"market,attr"`
	PostOffice                                bool `bns:"post-office;max:0;default:n" json:"post-office" xml:"post-office,attr"`
	ExchangeFactionScore                      bool `bns:"exchange-faction-score;max:0;default:n" json:"exchange-faction-score" xml:"exchange-faction-score,attr"`
	ExchangeFactionScoreMaxFactionLevel       int16 `bns:"exchange-faction-score-max-faction-level;min:-32768;max:32767;default:0" json:"exchange-faction-score-max-faction-level" xml:"exchange-faction-score-max-faction-level,attr"`
	ExchangeFactionScoreMultiplyValue         int8 `bns:"exchange-faction-score-multiply-value;min:1;max:100;default:1" json:"exchange-faction-score-multiply-value" xml:"exchange-faction-score-multiply-value,attr"`
	JoinLeaveFaction                          bool `bns:"join-leave-faction;max:0;default:n" json:"join-leave-faction" xml:"join-leave-faction,attr"`
	TransferFaction                           bool `bns:"transfer-faction;max:0;default:n" json:"transfer-faction" xml:"transfer-faction,attr"`
	Depot                                     bool `bns:"depot;max:0;default:n" json:"depot" xml:"depot,attr"`
	Guild                                     bool `bns:"guild;max:0;default:n" json:"guild" xml:"guild,attr"`
	MaxFactionScore                           int32 `bns:"max-faction-score;max:1000000;default:999" json:"max-faction-score" xml:"max-faction-score,attr"`
	EnableCoOwnershipPouch                    bool `bns:"enable-co-ownership-pouch;max:0;default:n" json:"enable-co-ownership-pouch" xml:"enable-co-ownership-pouch,attr"`
	RewardFactionScore                        int32 `bns:"reward-faction-score;max:100000;default:0" json:"reward-faction-score" xml:"reward-faction-score,attr"`
	PeaktimeRewardSunStartHour                int8 `bns:"peaktime-reward-sun-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-sun-start-hour" xml:"peaktime-reward-sun-start-hour,attr"`
	PeaktimeRewardSunEndHour                  int8 `bns:"peaktime-reward-sun-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-sun-end-hour" xml:"peaktime-reward-sun-end-hour,attr"`
	PeaktimeRewardMonStartHour                int8 `bns:"peaktime-reward-mon-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-mon-start-hour" xml:"peaktime-reward-mon-start-hour,attr"`
	PeaktimeRewardMonEndHour                  int8 `bns:"peaktime-reward-mon-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-mon-end-hour" xml:"peaktime-reward-mon-end-hour,attr"`
	PeaktimeRewardTueStartHour                int8 `bns:"peaktime-reward-tue-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-tue-start-hour" xml:"peaktime-reward-tue-start-hour,attr"`
	PeaktimeRewardTueEndHour                  int8 `bns:"peaktime-reward-tue-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-tue-end-hour" xml:"peaktime-reward-tue-end-hour,attr"`
	PeaktimeRewardWedStartHour                int8 `bns:"peaktime-reward-wed-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-wed-start-hour" xml:"peaktime-reward-wed-start-hour,attr"`
	PeaktimeRewardWedEndHour                  int8 `bns:"peaktime-reward-wed-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-wed-end-hour" xml:"peaktime-reward-wed-end-hour,attr"`
	PeaktimeRewardThuStartHour                int8 `bns:"peaktime-reward-thu-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-thu-start-hour" xml:"peaktime-reward-thu-start-hour,attr"`
	PeaktimeRewardThuEndHour                  int8 `bns:"peaktime-reward-thu-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-thu-end-hour" xml:"peaktime-reward-thu-end-hour,attr"`
	PeaktimeRewardFriStartHour                int8 `bns:"peaktime-reward-fri-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-fri-start-hour" xml:"peaktime-reward-fri-start-hour,attr"`
	PeaktimeRewardFriEndHour                  int8 `bns:"peaktime-reward-fri-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-fri-end-hour" xml:"peaktime-reward-fri-end-hour,attr"`
	PeaktimeRewardSatStartHour                int8 `bns:"peaktime-reward-sat-start-hour;min:-1;max:23;default:-1" json:"peaktime-reward-sat-start-hour" xml:"peaktime-reward-sat-start-hour,attr"`
	PeaktimeRewardSatEndHour                  int8 `bns:"peaktime-reward-sat-end-hour;min:-1;max:24;default:-1" json:"peaktime-reward-sat-end-hour" xml:"peaktime-reward-sat-end-hour,attr"`
	ContributionReward                        string `bns:"contribution-reward;max:0" json:"contribution-reward" xml:"contribution-reward,attr"`
	ContributionDayRewardSun                  string `bns:"contribution-day-reward-sun;max:0" json:"contribution-day-reward-sun" xml:"contribution-day-reward-sun,attr"`
	ContributionDayRewardMon                  string `bns:"contribution-day-reward-mon;max:0" json:"contribution-day-reward-mon" xml:"contribution-day-reward-mon,attr"`
	ContributionDayRewardTue                  string `bns:"contribution-day-reward-tue;max:0" json:"contribution-day-reward-tue" xml:"contribution-day-reward-tue,attr"`
	ContributionDayRewardWed                  string `bns:"contribution-day-reward-wed;max:0" json:"contribution-day-reward-wed" xml:"contribution-day-reward-wed,attr"`
	ContributionDayRewardThu                  string `bns:"contribution-day-reward-thu;max:0" json:"contribution-day-reward-thu" xml:"contribution-day-reward-thu,attr"`
	ContributionDayRewardFri                  string `bns:"contribution-day-reward-fri;max:0" json:"contribution-day-reward-fri" xml:"contribution-day-reward-fri,attr"`
	ContributionDayRewardSat                  string `bns:"contribution-day-reward-sat;max:0" json:"contribution-day-reward-sat" xml:"contribution-day-reward-sat,attr"`
	ContributionPeaktimeRewardSunStartHour    int8 `bns:"contribution-peaktime-reward-sun-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-sun-start-hour" xml:"contribution-peaktime-reward-sun-start-hour,attr"`
	ContributionPeaktimeRewardSunEndHour      int8 `bns:"contribution-peaktime-reward-sun-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-sun-end-hour" xml:"contribution-peaktime-reward-sun-end-hour,attr"`
	ContributionPeaktimeRewardMonStartHour    int8 `bns:"contribution-peaktime-reward-mon-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-mon-start-hour" xml:"contribution-peaktime-reward-mon-start-hour,attr"`
	ContributionPeaktimeRewardMonEndHour      int8 `bns:"contribution-peaktime-reward-mon-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-mon-end-hour" xml:"contribution-peaktime-reward-mon-end-hour,attr"`
	ContributionPeaktimeRewardTueStartHour    int8 `bns:"contribution-peaktime-reward-tue-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-tue-start-hour" xml:"contribution-peaktime-reward-tue-start-hour,attr"`
	ContributionPeaktimeRewardTueEndHour      int8 `bns:"contribution-peaktime-reward-tue-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-tue-end-hour" xml:"contribution-peaktime-reward-tue-end-hour,attr"`
	ContributionPeaktimeRewardWedStartHour    int8 `bns:"contribution-peaktime-reward-wed-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-wed-start-hour" xml:"contribution-peaktime-reward-wed-start-hour,attr"`
	ContributionPeaktimeRewardWedEndHour      int8 `bns:"contribution-peaktime-reward-wed-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-wed-end-hour" xml:"contribution-peaktime-reward-wed-end-hour,attr"`
	ContributionPeaktimeRewardThuStartHour    int8 `bns:"contribution-peaktime-reward-thu-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-thu-start-hour" xml:"contribution-peaktime-reward-thu-start-hour,attr"`
	ContributionPeaktimeRewardThuEndHour      int8 `bns:"contribution-peaktime-reward-thu-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-thu-end-hour" xml:"contribution-peaktime-reward-thu-end-hour,attr"`
	ContributionPeaktimeRewardFriStartHour    int8 `bns:"contribution-peaktime-reward-fri-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-fri-start-hour" xml:"contribution-peaktime-reward-fri-start-hour,attr"`
	ContributionPeaktimeRewardFriEndHour      int8 `bns:"contribution-peaktime-reward-fri-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-fri-end-hour" xml:"contribution-peaktime-reward-fri-end-hour,attr"`
	ContributionPeaktimeRewardSatStartHour    int8 `bns:"contribution-peaktime-reward-sat-start-hour;min:-1;max:23;default:-1" json:"contribution-peaktime-reward-sat-start-hour" xml:"contribution-peaktime-reward-sat-start-hour,attr"`
	ContributionPeaktimeRewardSatEndHour      int8 `bns:"contribution-peaktime-reward-sat-end-hour;min:-1;max:24;default:-1" json:"contribution-peaktime-reward-sat-end-hour" xml:"contribution-peaktime-reward-sat-end-hour,attr"`
	PersonalDroppedPouchReward                string `bns:"personal-dropped-pouch-reward;max:0" json:"personal-dropped-pouch-reward" xml:"personal-dropped-pouch-reward,attr"`
	PersonalDroppedPouchRewardDifficultyType  []string `bns:"personal-dropped-pouch-reward-difficulty-type;repeat:3;max:0" json:"personal-dropped-pouch-reward-difficulty-type" xml:"personal-dropped-pouch-reward-difficulty-type,attr"`
	RewardSealedDungeon                       string `bns:"reward-sealed-dungeon;max:0" json:"reward-sealed-dungeon" xml:"reward-sealed-dungeon,attr"`
	DungeonChallengeReward                    string `bns:"dungeon-challenge-reward;max:0" json:"dungeon-challenge-reward" xml:"dungeon-challenge-reward,attr"`
	Fielditemdrop                             string `bns:"fielditemdrop;max:0" json:"fielditemdrop" xml:"fielditemdrop,attr"`
	DeadbodyFielditemdrop                     string `bns:"deadbody-fielditemdrop;max:0" json:"deadbody-fielditemdrop" xml:"deadbody-fielditemdrop,attr"`
	DeadbodyPickupDuration                    string `bns:"deadbody-pickup-duration;min:-2147483647;default:0" json:"deadbody-pickup-duration" xml:"deadbody-pickup-duration,attr"`
	Burrow                                    bool `bns:"burrow;max:0;default:n" json:"burrow" xml:"burrow,attr"`
	ManipulateDuration                        string `bns:"manipulate-duration;min:-2147483647;default:0" json:"manipulate-duration" xml:"manipulate-duration,attr"`
	CasterManipulateAnimname                  string `bns:"caster-manipulate-animname;max:256" json:"caster-manipulate-animname" xml:"caster-manipulate-animname,attr"`
	TargetManipulateAnimname                  string `bns:"target-manipulate-animname;max:256" json:"target-manipulate-animname" xml:"target-manipulate-animname,attr"`
	CasterManipulateShow                      string `bns:"caster-manipulate-show;max:256" json:"caster-manipulate-show" xml:"caster-manipulate-show,attr"`
	TargetManipulateShow                      string `bns:"target-manipulate-show;max:256" json:"target-manipulate-show" xml:"target-manipulate-show,attr"`
	ActionName                                string `bns:"action-name;max:0" json:"action-name" xml:"action-name,attr"`
	ActionDesc                                string `bns:"action-desc;max:0" json:"action-desc" xml:"action-desc,attr"`
	ManipulateTransitZone                     string `bns:"manipulate-transit-zone;max:0" json:"manipulate-transit-zone" xml:"manipulate-transit-zone,attr"`
	ForwardingTypes                           NpcForwardingTypes `bns:"forwarding-types;repeat:120;max:0" json:"forwarding-types" xml:"forwarding-types,attr"`
	Quests                                    []string `bns:"quests;repeat:120;max:0" json:"quests" xml:"quests,attr"`
	Missions                                  []int8 `bns:"missions;repeat:120;min:-128;max:127" json:"missions" xml:"missions,attr"`
	Cases                                     []int8 `bns:"cases;repeat:120;min:-128;max:127" json:"cases" xml:"cases,attr"`
	CaseSubtypes                              []int16 `bns:"case-subtypes;repeat:120;min:-32768;max:32767" json:"case-subtypes" xml:"case-subtypes,attr"`
	LootForwardingTypes                       NpcLootForwardingTypes `bns:"loot-forwarding-types;repeat:8;max:0" json:"loot-forwarding-types" xml:"loot-forwarding-types,attr"`
	LootQuests                                []string `bns:"loot-quests;repeat:8;max:0" json:"loot-quests" xml:"loot-quests,attr"`
	LootMissions                              []int8 `bns:"loot-missions;repeat:8;min:-128;max:127" json:"loot-missions" xml:"loot-missions,attr"`
	LootCases                                 []int8 `bns:"loot-cases;repeat:8;min:-128;max:127" json:"loot-cases" xml:"loot-cases,attr"`
	LootItem                                  []string `bns:"loot-item;repeat:8;max:0" json:"loot-item" xml:"loot-item,attr"`
	FinishBlowForwardingTypes                 NpcFinishBlowForwardingTypes `bns:"finish-blow-forwarding-types;repeat:21;max:0" json:"finish-blow-forwarding-types" xml:"finish-blow-forwarding-types,attr"`
	FinishBlowQuests                          []string `bns:"finish-blow-quests;repeat:21;max:0" json:"finish-blow-quests" xml:"finish-blow-quests,attr"`
	FinishBlowMissions                        []int8 `bns:"finish-blow-missions;repeat:21;min:-128;max:127" json:"finish-blow-missions" xml:"finish-blow-missions,attr"`
	FinishBlowCases                           []int8 `bns:"finish-blow-cases;repeat:21;min:-128;max:127" json:"finish-blow-cases" xml:"finish-blow-cases,attr"`
	WalkRatescale                             float32 `bns:"walk-ratescale;max:0;default:1" json:"walk-ratescale" xml:"walk-ratescale,attr"`
	RunRatescale                              float32 `bns:"run-ratescale;max:0;default:1" json:"run-ratescale" xml:"run-ratescale,attr"`
	Appearance                                string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
	Animset                                   string `bns:"animset;max:256" json:"animset" xml:"animset,attr"`
	FaceAnimset                               string `bns:"face-animset;max:256" json:"face-animset" xml:"face-animset,attr"`
	Talk                                      bool `bns:"talk;max:0;default:n" json:"talk" xml:"talk,attr"`
	Iconindex                                 int8 `bns:"iconindex;max:255;default:0" json:"iconindex" xml:"iconindex,attr"`
	MeshScale                                 float32 `bns:"mesh-scale;max:0;default:1" json:"mesh-scale" xml:"mesh-scale,attr"`
	PRadius                                   int8 `bns:"p-radius;max:255;default:0" json:"p-radius" xml:"p-radius,attr"`
	NamePosDiff                               int16 `bns:"name-pos-diff;max:1000;default:0" json:"name-pos-diff" xml:"name-pos-diff,attr"`
	NamePosStand                              int16 `bns:"name-pos-stand;max:1000;default:0" json:"name-pos-stand" xml:"name-pos-stand,attr"`
	NamePosSit                                int16 `bns:"name-pos-sit;max:1000;default:0" json:"name-pos-sit" xml:"name-pos-sit,attr"`
	NamePosDead                               int16 `bns:"name-pos-dead;max:1000;default:0" json:"name-pos-dead" xml:"name-pos-dead,attr"`
	StartTalkAction                           string `bns:"start-talk-action;max:50" json:"start-talk-action" xml:"start-talk-action,attr"`
	EndTalkAction                             string `bns:"end-talk-action;max:50" json:"end-talk-action" xml:"end-talk-action,attr"`
	SpawnProduction                           string `bns:"spawn-production;max:50" json:"spawn-production" xml:"spawn-production,attr"`
	DeadProduction                            string `bns:"dead-production;max:50" json:"dead-production" xml:"dead-production,attr"`
	FourLeg                                   bool `bns:"four-leg;max:0;default:n" json:"four-leg" xml:"four-leg,attr"`
	DespawnShowdata                           string `bns:"despawn-showdata;max:256" json:"despawn-showdata" xml:"despawn-showdata,attr"`
	Race                                      models.RaceSeq `bns:"race;max:0;default:race-none" json:"race" xml:"race,attr"`
	Sex                                       models.SexSeq `bns:"sex;max:0;default:sex-none" json:"sex" xml:"sex,attr"`
	Job                                       models.JobSeq `bns:"job;max:0;default:job-none" json:"job" xml:"job,attr"`
	Stance                                    models.StanceSeq `bns:"stance;max:0;default:npc기본자세" json:"stance" xml:"stance,attr"`
	Level                                     int8 `bns:"level;required:true;min:1;max:70" json:"level" xml:"level,attr"`
	MasteryLevel                              int8 `bns:"mastery-level;required:true;max:100" json:"mastery-level" xml:"mastery-level,attr"`
	Faction                                   string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	Attackable                                bool `bns:"attackable;max:0;default:y" json:"attackable" xml:"attackable,attr"`
	DetectHiding                              bool `bns:"detect-hiding;max:0;default:n" json:"detect-hiding" xml:"detect-hiding,attr"`
	DefaultIdle                               string `bns:"default-idle;max:0" json:"default-idle" xml:"default-idle,attr"`
	WarfareBoss                               bool `bns:"warfare-boss;max:0;default:n" json:"warfare-boss" xml:"warfare-boss,attr"`
	MaxHp                                     int64 `bns:"max-hp;required:true;min:1;max:30000000000000" json:"max-hp" xml:"max-hp,attr"`
	MaxSp                                     int16 `bns:"max-sp;required:true;max:10000" json:"max-sp" xml:"max-sp,attr"`
	ModifyCastSpeedPercent                    int16 `bns:"modify-cast-speed-percent;required:true;min:-1000;max:1000" json:"modify-cast-speed-percent" xml:"modify-cast-speed-percent,attr"`
	HpRegen                                   int64 `bns:"hp-regen;required:true;max:1000000000000" json:"hp-regen" xml:"hp-regen,attr"`
	HpRegenCombat                             int32 `bns:"hp-regen-combat;required:true;max:2000000000" json:"hp-regen-combat" xml:"hp-regen-combat,attr"`
	AttackHitBasePercent                      int16 `bns:"attack-hit-base-percent;required:true;min:-1000;max:10000" json:"attack-hit-base-percent" xml:"attack-hit-base-percent,attr"`
	AttackHitValue                            int16 `bns:"attack-hit-value;required:true;min:-30000;max:30000" json:"attack-hit-value" xml:"attack-hit-value,attr"`
	AttackPierceBasePercent                   int16 `bns:"attack-pierce-base-percent;required:true;min:-1000;max:10000" json:"attack-pierce-base-percent" xml:"attack-pierce-base-percent,attr"`
	AttackParryPiercePercent                  int16 `bns:"attack-parry-pierce-percent;required:true;min:-1000;max:10000" json:"attack-parry-pierce-percent" xml:"attack-parry-pierce-percent,attr"`
	AttackPierceValue                         int16 `bns:"attack-pierce-value;required:true;max:30000" json:"attack-pierce-value" xml:"attack-pierce-value,attr"`
	AttackConcentrateValue                    int16 `bns:"attack-concentrate-value;required:true;max:30000" json:"attack-concentrate-value" xml:"attack-concentrate-value,attr"`
	AttackCriticalBasePercent                 int16 `bns:"attack-critical-base-percent;required:true;max:30000" json:"attack-critical-base-percent" xml:"attack-critical-base-percent,attr"`
	AttackCriticalDamagePercent               int16 `bns:"attack-critical-damage-percent;required:true;max:30000" json:"attack-critical-damage-percent" xml:"attack-critical-damage-percent,attr"`
	AttackCriticalValue                       int32 `bns:"attack-critical-value;required:true;max:300000" json:"attack-critical-value" xml:"attack-critical-value,attr"`
	AttackCriticalDamageValue                 int32 `bns:"attack-critical-damage-value;required:true;max:300000" json:"attack-critical-damage-value" xml:"attack-critical-damage-value,attr"`
	DefendCriticalBasePercent                 int16 `bns:"defend-critical-base-percent;required:true;max:30000" json:"defend-critical-base-percent" xml:"defend-critical-base-percent,attr"`
	DefendCriticalDamagePercent               int16 `bns:"defend-critical-damage-percent;required:true;max:30000" json:"defend-critical-damage-percent" xml:"defend-critical-damage-percent,attr"`
	DefendCriticalValue                       int32 `bns:"defend-critical-value;required:true;max:300000" json:"defend-critical-value" xml:"defend-critical-value,attr"`
	DefendBouncePercent                       int16 `bns:"defend-bounce-percent;required:true;max:1000" json:"defend-bounce-percent" xml:"defend-bounce-percent,attr"`
	DefendDodgeBasePercent                    int16 `bns:"defend-dodge-base-percent;required:true;max:1000" json:"defend-dodge-base-percent" xml:"defend-dodge-base-percent,attr"`
	DefendDodgeValue                          int16 `bns:"defend-dodge-value;required:true;max:30000" json:"defend-dodge-value" xml:"defend-dodge-value,attr"`
	DefendParryBasePercent                    int16 `bns:"defend-parry-base-percent;required:true;max:1000" json:"defend-parry-base-percent" xml:"defend-parry-base-percent,attr"`
	DefendParryValue                          int16 `bns:"defend-parry-value;required:true;max:30000" json:"defend-parry-value" xml:"defend-parry-value,attr"`
	DefendParryReducePercent                  int16 `bns:"defend-parry-reduce-percent;required:true;max:1000" json:"defend-parry-reduce-percent" xml:"defend-parry-reduce-percent,attr"`
	DefendParryReduceDiff                     int16 `bns:"defend-parry-reduce-diff;required:true;max:30000" json:"defend-parry-reduce-diff" xml:"defend-parry-reduce-diff,attr"`
	DefendPerfectParryBasePercent             int16 `bns:"defend-perfect-parry-base-percent;required:true;max:1000" json:"defend-perfect-parry-base-percent" xml:"defend-perfect-parry-base-percent,attr"`
	DefendPerfectParryReducePercent           int16 `bns:"defend-perfect-parry-reduce-percent;required:true;max:1000" json:"defend-perfect-parry-reduce-percent" xml:"defend-perfect-parry-reduce-percent,attr"`
	DefendCounterReducePercent                int16 `bns:"defend-counter-reduce-percent;required:true;max:1000" json:"defend-counter-reduce-percent" xml:"defend-counter-reduce-percent,attr"`
	DefendImmuneBasePercent                   int16 `bns:"defend-immune-base-percent;required:true;max:1000" json:"defend-immune-base-percent" xml:"defend-immune-base-percent,attr"`
	AttackPowerCreatureMin                    int32 `bns:"attack-power-creature-min;required:true;max:1000000" json:"attack-power-creature-min" xml:"attack-power-creature-min,attr"`
	AttackPowerCreatureMax                    int32 `bns:"attack-power-creature-max;required:true;max:1000000" json:"attack-power-creature-max" xml:"attack-power-creature-max,attr"`
	AttackPowerEquipMin                       int32 `bns:"attack-power-equip-min;required:true;max:1000000" json:"attack-power-equip-min" xml:"attack-power-equip-min,attr"`
	AttackPowerEquipMax                       int32 `bns:"attack-power-equip-max;required:true;max:1000000" json:"attack-power-equip-max" xml:"attack-power-equip-max,attr"`
	DefendPowerCreatureValue                  int32 `bns:"defend-power-creature-value;required:true;max:300000" json:"defend-power-creature-value" xml:"defend-power-creature-value,attr"`
	DefendPowerEquipValue                     int32 `bns:"defend-power-equip-value;required:true;max:300000" json:"defend-power-equip-value" xml:"defend-power-equip-value,attr"`
	DefendResistPowerCreatureValue            int16 `bns:"defend-resist-power-creature-value;required:true;max:30000" json:"defend-resist-power-creature-value" xml:"defend-resist-power-creature-value,attr"`
	DefendResistPowerEquipValue               int16 `bns:"defend-resist-power-equip-value;required:true;max:30000" json:"defend-resist-power-equip-value" xml:"defend-resist-power-equip-value,attr"`
	DefendPhysicalDamageReducePercent         int16 `bns:"defend-physical-damage-reduce-percent;required:true;min:-10000;max:1000" json:"defend-physical-damage-reduce-percent" xml:"defend-physical-damage-reduce-percent,attr"`
	DefendForceDamageReducePercent            int16 `bns:"defend-force-damage-reduce-percent;required:true;min:-10000;max:1000" json:"defend-force-damage-reduce-percent" xml:"defend-force-damage-reduce-percent,attr"`
	AttackDamageModifyPercent                 int16 `bns:"attack-damage-modify-percent;required:true;min:-3000;max:10000" json:"attack-damage-modify-percent" xml:"attack-damage-modify-percent,attr"`
	AttackDamageModifyDiff                    int32 `bns:"attack-damage-modify-diff;required:true;min:-1000000;max:1000000" json:"attack-damage-modify-diff" xml:"attack-damage-modify-diff,attr"`
	DefendDamageModifyPercent                 int16 `bns:"defend-damage-modify-percent;required:true;min:-10000;max:3000" json:"defend-damage-modify-percent" xml:"defend-damage-modify-percent,attr"`
	DefendDamageModifyDiff                    int32 `bns:"defend-damage-modify-diff;required:true;min:-1000000;max:1000000" json:"defend-damage-modify-diff" xml:"defend-damage-modify-diff,attr"`
	DefendMissBasePercent                     int16 `bns:"defend-miss-base-percent;required:true;max:1000" json:"defend-miss-base-percent" xml:"defend-miss-base-percent,attr"`
	AttackStiffDurationBasePercent            int16 `bns:"attack-stiff-duration-base-percent;required:true;min:-1000;max:10000" json:"attack-stiff-duration-base-percent" xml:"attack-stiff-duration-base-percent,attr"`
	AttackStiffDurationValue                  int16 `bns:"attack-stiff-duration-value;required:true;max:30000" json:"attack-stiff-duration-value" xml:"attack-stiff-duration-value,attr"`
	DefendStiffDurationBasePercent            int16 `bns:"defend-stiff-duration-base-percent;required:true;max:1000" json:"defend-stiff-duration-base-percent" xml:"defend-stiff-duration-base-percent,attr"`
	DefendStiffDurationValue                  int16 `bns:"defend-stiff-duration-value;required:true;max:30000" json:"defend-stiff-duration-value" xml:"defend-stiff-duration-value,attr"`
	CastDurationBasePercent                   int16 `bns:"cast-duration-base-percent;required:true;min:-10000;max:1000" json:"cast-duration-base-percent" xml:"cast-duration-base-percent,attr"`
	CastDurationValue                         int16 `bns:"cast-duration-value;required:true;max:30000" json:"cast-duration-value" xml:"cast-duration-value,attr"`
	JobAbility1                               int32 `bns:"job-ability-1;required:true;max:300000" json:"job-ability-1" xml:"job-ability-1,attr"`
	JobAbility2                               int32 `bns:"job-ability-2;required:true;max:300000" json:"job-ability-2" xml:"job-ability-2,attr"`
	HealPowerBasePercent                      int16 `bns:"heal-power-base-percent;required:true;max:10000" json:"heal-power-base-percent" xml:"heal-power-base-percent,attr"`
	AoeDefendBasePercent                      int16 `bns:"aoe-defend-base-percent;required:true;max:10000" json:"aoe-defend-base-percent" xml:"aoe-defend-base-percent,attr"`
	AoeDefendPowerValue                       int16 `bns:"aoe-defend-power-value;required:true;max:30000" json:"aoe-defend-power-value" xml:"aoe-defend-power-value,attr"`
	HateBasePercent                           int16 `bns:"hate-base-percent;required:true;max:10000" json:"hate-base-percent" xml:"hate-base-percent,attr"`
	HatePowerCreatureValue                    int16 `bns:"hate-power-creature-value;required:true;max:30000" json:"hate-power-creature-value" xml:"hate-power-creature-value,attr"`
	AbnormalAttackPowerValue                  int32 `bns:"abnormal-attack-power-value;required:true;max:300000" json:"abnormal-attack-power-value" xml:"abnormal-attack-power-value,attr"`
	AbnormalAttackBasePercent                 int16 `bns:"abnormal-attack-base-percent;required:true;max:10000" json:"abnormal-attack-base-percent" xml:"abnormal-attack-base-percent,attr"`
	AbnormalDefendPowerValue                  int16 `bns:"abnormal-defend-power-value;required:true;max:30000" json:"abnormal-defend-power-value" xml:"abnormal-defend-power-value,attr"`
	AbnormalDefendBasePercent                 int16 `bns:"abnormal-defend-base-percent;required:true;max:10000" json:"abnormal-defend-base-percent" xml:"abnormal-defend-base-percent,attr"`
	AbnormalAttackPowerModify                 int32 `bns:"abnormal-attack-power-modify;required:true;min:-2147483647" json:"abnormal-attack-power-modify" xml:"abnormal-attack-power-modify,attr"`
	AbnormalDefendPowerModify                 int32 `bns:"abnormal-defend-power-modify;required:true;min:-2147483647" json:"abnormal-defend-power-modify" xml:"abnormal-defend-power-modify,attr"`
	HatePowerModify                           int32 `bns:"hate-power-modify;required:true;min:-2147483647" json:"hate-power-modify" xml:"hate-power-modify,attr"`
	HealPowerModify                           int32 `bns:"heal-power-modify;required:true;min:-2147483647" json:"heal-power-modify" xml:"heal-power-modify,attr"`
	AoeDefendPowerModify                      int32 `bns:"aoe-defend-power-modify;required:true;min:-2147483647" json:"aoe-defend-power-modify" xml:"aoe-defend-power-modify,attr"`
	AttackHitValueModify                      int32 `bns:"attack-hit-value-modify;required:true;min:-2147483647" json:"attack-hit-value-modify" xml:"attack-hit-value-modify,attr"`
	AttackCriticalValueModify                 int32 `bns:"attack-critical-value-modify;required:true;min:-2147483647" json:"attack-critical-value-modify" xml:"attack-critical-value-modify,attr"`
	DefendCriticalValueModify                 int32 `bns:"defend-critical-value-modify;required:true;min:-2147483647" json:"defend-critical-value-modify" xml:"defend-critical-value-modify,attr"`
	DefendDodgeValueModify                    int32 `bns:"defend-dodge-value-modify;required:true;min:-2147483647" json:"defend-dodge-value-modify" xml:"defend-dodge-value-modify,attr"`
	DefendParryValueModify                    int32 `bns:"defend-parry-value-modify;required:true;min:-2147483647" json:"defend-parry-value-modify" xml:"defend-parry-value-modify,attr"`
	DefendPhysicalValueModify                 int32 `bns:"defend-physical-value-modify;required:true;min:-2147483647" json:"defend-physical-value-modify" xml:"defend-physical-value-modify,attr"`
	DefendForceValueModify                    int32 `bns:"defend-force-value-modify;required:true;min:-2147483647" json:"defend-force-value-modify" xml:"defend-force-value-modify,attr"`
	AttackStiffDurationValueModify            int32 `bns:"attack-stiff-duration-value-modify;required:true;min:-2147483647" json:"attack-stiff-duration-value-modify" xml:"attack-stiff-duration-value-modify,attr"`
	DefendStiffDurationValueModify            int32 `bns:"defend-stiff-duration-value-modify;required:true;min:-2147483647" json:"defend-stiff-duration-value-modify" xml:"defend-stiff-duration-value-modify,attr"`
	CastDurationValueModify                   int32 `bns:"cast-duration-value-modify;required:true;min:-2147483647" json:"cast-duration-value-modify" xml:"cast-duration-value-modify,attr"`
	AttackCriticalDamageModify                int32 `bns:"attack-critical-damage-modify;required:true;min:-2147483647" json:"attack-critical-damage-modify" xml:"attack-critical-damage-modify,attr"`
	DefendCriticalDamageModify                int32 `bns:"defend-critical-damage-modify;required:true;min:-2147483647" json:"defend-critical-damage-modify" xml:"defend-critical-damage-modify,attr"`
	AttackPierceModify                        int32 `bns:"attack-pierce-modify;required:true;min:-2147483647" json:"attack-pierce-modify" xml:"attack-pierce-modify,attr"`
	AttackParryPierceModify                   int32 `bns:"attack-parry-pierce-modify;required:true;min:-2147483647" json:"attack-parry-pierce-modify" xml:"attack-parry-pierce-modify,attr"`
	DefendParryReduceModify                   int32 `bns:"defend-parry-reduce-modify;required:true;min:-2147483647" json:"defend-parry-reduce-modify" xml:"defend-parry-reduce-modify,attr"`
	AttackPerfectParryDamageModify            int32 `bns:"attack-perfect-parry-damage-modify;required:true;min:-2147483647" json:"attack-perfect-parry-damage-modify" xml:"attack-perfect-parry-damage-modify,attr"`
	DefendPerfectParryReduceModify            int32 `bns:"defend-perfect-parry-reduce-modify;required:true;min:-2147483647" json:"defend-perfect-parry-reduce-modify" xml:"defend-perfect-parry-reduce-modify,attr"`
	AttackCounterDamageModify                 int32 `bns:"attack-counter-damage-modify;required:true;min:-2147483647" json:"attack-counter-damage-modify" xml:"attack-counter-damage-modify,attr"`
	DefendCounterReduceModify                 int32 `bns:"defend-counter-reduce-modify;required:true;min:-2147483647" json:"defend-counter-reduce-modify" xml:"defend-counter-reduce-modify,attr"`
	Grade2                                    NpcGrade2 `bns:"grade2;max:0;default:none" json:"grade2" xml:"grade2,attr"`
	GradeImageset                             string `bns:"grade-imageset;max:100" json:"grade-imageset" xml:"grade-imageset,attr"`
	GradeTooltipText                          string `bns:"grade-tooltip-text;max:0" json:"grade-tooltip-text" xml:"grade-tooltip-text,attr"`
	BossUiType                                NpcBossUiType `bns:"boss-ui-type;max:0;default:target" json:"boss-ui-type" xml:"boss-ui-type,attr"`
	BossGroupId                               int8 `bns:"boss-group-id;min:-128;max:127;default:0" json:"boss-group-id" xml:"boss-group-id,attr"`
	BossSlot                                  NpcBossSlot `bns:"boss-slot;max:0;default:none" json:"boss-slot" xml:"boss-slot,attr"`
	BossKillHideSlot                          bool `bns:"boss-kill-hide-slot;max:0;default:n" json:"boss-kill-hide-slot" xml:"boss-kill-hide-slot,attr"`
	BossSpawnMessage                          string `bns:"boss-spawn-message;max:0" json:"boss-spawn-message" xml:"boss-spawn-message,attr"`
	BossIcon                                  models.Icon `bns:"boss-icon;max:32767" json:"boss-icon" xml:"boss-icon,attr"`
	BossAggroIcon                             models.Icon `bns:"boss-aggro-icon;max:32767" json:"boss-aggro-icon" xml:"boss-aggro-icon,attr"`
	BossAggroIndicator                        string `bns:"boss-aggro-indicator;max:50" json:"boss-aggro-indicator" xml:"boss-aggro-indicator,attr"`
	BossAggroTwinIndicator                    string `bns:"boss-aggro-twin-indicator;max:50" json:"boss-aggro-twin-indicator" xml:"boss-aggro-twin-indicator,attr"`
	EndTalkSound                              string `bns:"end-talk-sound;max:256" json:"end-talk-sound" xml:"end-talk-sound,attr"`
	EndTalkSocial                             string `bns:"end-talk-social;max:0" json:"end-talk-social" xml:"end-talk-social,attr"`
	BurrowScanedMark                          string `bns:"burrow-scaned-mark;max:256" json:"burrow-scaned-mark" xml:"burrow-scaned-mark,attr"`
	BurrowVisualEffect                        string `bns:"burrow-visual-effect;max:256" json:"burrow-visual-effect" xml:"burrow-visual-effect,attr"`
	UseFootPrint                              bool `bns:"use-foot-print;max:0;default:y" json:"use-foot-print" xml:"use-foot-print,attr"`
	UseWaterPrint                             bool `bns:"use-water-print;max:0;default:y" json:"use-water-print" xml:"use-water-print,attr"`
	DefaultVisible                            bool `bns:"default-visible;max:0;default:y" json:"default-visible" xml:"default-visible,attr"`
	MoveType                                  NpcMoveType `bns:"move-type;max:0;default:none" json:"move-type" xml:"move-type,attr"`
	SizeType                                  NpcSizeType `bns:"size-type;max:0;default:none" json:"size-type" xml:"size-type,attr"`
	Description                               string `bns:"description;max:100" json:"description" xml:"description,attr"`
	Description2                              string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	DyingMessage                              string `bns:"dying-message;max:0" json:"dying-message" xml:"dying-message,attr"`
	RoleType                                  NpcRoleType `bns:"role-type;max:0;default:none" json:"role-type" xml:"role-type,attr"`
	DieShout                                  string `bns:"die-shout;max:0" json:"die-shout" xml:"die-shout,attr"`
	RaceType                                  NpcRaceType `bns:"race-type;max:0;default:etc" json:"race-type" xml:"race-type,attr"`
	Indicator                                 string `bns:"indicator;max:0" json:"indicator" xml:"indicator,attr"`
	NeutralFactionNameplateEnemy              bool `bns:"neutral-faction-nameplate-enemy;max:0;default:n" json:"neutral-faction-nameplate-enemy" xml:"neutral-faction-nameplate-enemy,attr"`
	BannedResponse                            []string `bns:"banned-response;repeat:2;max:0" json:"banned-response" xml:"banned-response,attr"`
	Response                                  []string `bns:"response;repeat:7;max:0" json:"response" xml:"response,attr"`
	StandSocial                               []string `bns:"stand-social;repeat:3;max:0" json:"stand-social" xml:"stand-social,attr"`
	StandSocialRate                           []int16 `bns:"stand-social-rate;repeat:3;min:-32768;max:32767;default:0" json:"stand-social-rate" xml:"stand-social-rate,attr"`
	DieKnockback                              bool `bns:"die-knockback;max:0;default:y" json:"die-knockback" xml:"die-knockback,attr"`
	InvokeFxMsg                               bool `bns:"invoke-fx-msg;max:0;default:n" json:"invoke-fx-msg" xml:"invoke-fx-msg,attr"`
	DisableNameSpawn                          bool `bns:"disable-name-spawn;max:0;default:n" json:"disable-name-spawn" xml:"disable-name-spawn,attr"`
	PlayAdditionalDie                         bool `bns:"play-additional-die;max:0;default:y" json:"play-additional-die" xml:"play-additional-die,attr"`
	SummonedBeautyShop                        string `bns:"summoned-beauty-shop;max:0" json:"summoned-beauty-shop" xml:"summoned-beauty-shop,attr"`
	Boast                                     string `bns:"boast;max:0" json:"boast" xml:"boast,attr"`
	AlwaysShowHp                              bool `bns:"always-show-hp;max:0;default:false" json:"always-show-hp" xml:"always-show-hp,attr"`
	UseMapUnitGroup                           bool `bns:"use-map-unit-group;max:0;default:n" json:"use-map-unit-group" xml:"use-map-unit-group,attr"`
	MapUnit                                   []string `bns:"map-unit;repeat:2;max:0" json:"map-unit" xml:"map-unit,attr"`
	UseImmediateLoad                          bool `bns:"use-immediate-load;max:0;default:n" json:"use-immediate-load" xml:"use-immediate-load,attr"`
	GhostType                                 models.PropSeq `bns:"ghost-type;max:0;default:none" json:"ghost-type" xml:"ghost-type,attr"`
	GhostmodeBeyondStartShow                  string `bns:"ghostmode-beyond-start-show;max:256" json:"ghostmode-beyond-start-show" xml:"ghostmode-beyond-start-show,attr"`
	GhostmodeBeyondEndShow                    string `bns:"ghostmode-beyond-end-show;max:256" json:"ghostmode-beyond-end-show" xml:"ghostmode-beyond-end-show,attr"`
	SoulNpcSkillLevel                         int8 `bns:"soul-npc-skill-level;max:10;default:0" json:"soul-npc-skill-level" xml:"soul-npc-skill-level,attr"`
	BossChallengeAttractionScore              int16 `bns:"boss-challenge-attraction-score;max:30000;default:0" json:"boss-challenge-attraction-score" xml:"boss-challenge-attraction-score,attr"`
	IsMysteriousStore                         bool `bns:"is-mysterious-store;max:0;default:n" json:"is-mysterious-store" xml:"is-mysterious-store,attr"`
	Newbiecare                                string `bns:"newbiecare;max:0" json:"newbiecare" xml:"newbiecare,attr"`
	AttackAttributeValue                      int32 `bns:"attack-attribute-value;required:true;max:300000" json:"attack-attribute-value" xml:"attack-attribute-value,attr"`
	AttackAttributeBasePercent                int16 `bns:"attack-attribute-base-percent;required:true;max:10000" json:"attack-attribute-base-percent" xml:"attack-attribute-base-percent,attr"`
	AttackAttributeModify                     int32 `bns:"attack-attribute-modify;required:true;min:-2147483647" json:"attack-attribute-modify" xml:"attack-attribute-modify,attr"`
	HideNameplate                             bool `bns:"hide-nameplate;max:0;default:n" json:"hide-nameplate" xml:"hide-nameplate,attr"`
	NameplateHeightModify                     int16 `bns:"nameplate-height-modify;min:-1000;max:1000;default:0" json:"nameplate-height-modify" xml:"nameplate-height-modify,attr"`
	DefendCriticalDamageValue                 int16 `bns:"defend-critical-damage-value;required:true;max:30000" json:"defend-critical-damage-value" xml:"defend-critical-damage-value,attr"`
	DefendCriticalDamageValueEquip            int16 `bns:"defend-critical-damage-value-equip;required:true;max:30000" json:"defend-critical-damage-value-equip" xml:"defend-critical-damage-value-equip,attr"`
	AttackAbnormalHitBasePercent              int32 `bns:"attack-abnormal-hit-base-percent;required:true;min:-1000;max:10000" json:"attack-abnormal-hit-base-percent" xml:"attack-abnormal-hit-base-percent,attr"`
	AttackAbnormalHitValue                    int32 `bns:"attack-abnormal-hit-value;required:true;min:-30000;max:30000" json:"attack-abnormal-hit-value" xml:"attack-abnormal-hit-value,attr"`
	AttackAbnormalHitEquipValue               int32 `bns:"attack-abnormal-hit-equip-value;required:true;min:-30000;max:30000" json:"attack-abnormal-hit-equip-value" xml:"attack-abnormal-hit-equip-value,attr"`
	DefendAbnormalResistanceBasePercent       int32 `bns:"defend-abnormal-resistance-base-percent;required:true;min:-1000;max:10000" json:"defend-abnormal-resistance-base-percent" xml:"defend-abnormal-resistance-base-percent,attr"`
	DefendAbnormalResistanceValue             int32 `bns:"defend-abnormal-resistance-value;required:true;min:-30000;max:30000" json:"defend-abnormal-resistance-value" xml:"defend-abnormal-resistance-value,attr"`
	DefendAbnormalResistanceEquipValue        int32 `bns:"defend-abnormal-resistance-equip-value;required:true;min:-30000;max:30000" json:"defend-abnormal-resistance-equip-value" xml:"defend-abnormal-resistance-equip-value,attr"`
	AttackAbnormalHitModify                   int32 `bns:"attack-abnormal-hit-modify;required:true;min:-2147483647" json:"attack-abnormal-hit-modify" xml:"attack-abnormal-hit-modify,attr"`
	DefendAbnormalResistanceModify            int32 `bns:"defend-abnormal-resistance-modify;required:true;min:-2147483647" json:"defend-abnormal-resistance-modify" xml:"defend-abnormal-resistance-modify,attr"`
	JobChangeEnterZone                        bool `bns:"job-change-enter-zone;max:0;default:n" json:"job-change-enter-zone" xml:"job-change-enter-zone,attr"`
	JobChange                                 bool `bns:"job-change;max:0;default:n" json:"job-change" xml:"job-change,attr"`
	RaceType2                                 NpcRaceType2 `bns:"race-type2;max:0;default:none" json:"race-type2" xml:"race-type2,attr"`
	AttributeType                             NpcAttributeType `bns:"attribute-type;max:0;default:none" json:"attribute-type" xml:"attribute-type,attr"`
	FatigabilityConsumeAmount                 int32 `bns:"fatigability-consume-amount;default:0" json:"fatigability-consume-amount" xml:"fatigability-consume-amount,attr"`
	ReleaseContentsGroup                      int16 `bns:"release-contents-group;max:32767;default:0" json:"release-contents-group" xml:"release-contents-group,attr"`
	IgnoreOptimize                            bool `bns:"ignore-optimize;max:0;default:n" json:"ignore-optimize" xml:"ignore-optimize,attr"`
}

// 指定表名
func (Npc) TableName() string {
	return "NpcData.xml"
}

// 指定版本
func (Npc) TableVersion() string {
	return "7.0"
}


// NpcBossType 枚举类型定义
type NpcBossType string

const (
	NpcBossType_NONE NpcBossType = "none"
	NpcBossType_HUGE_BOSS NpcBossType = "huge-boss"
	NpcBossType_WORLD_BOSS NpcBossType = "world-boss"
)

func (t *NpcBossType) UnmarshalText(text []byte) error {
	*t = NpcBossType(string(text))
	return nil
}


// NpcNeutralHostile 枚举类型定义
type NpcNeutralHostile string

const (
	NpcNeutralHostile_OFFENSIVE NpcNeutralHostile = "offensive"
	NpcNeutralHostile_FIGHTBACK NpcNeutralHostile = "fightback"
	NpcNeutralHostile_NEUTRAL NpcNeutralHostile = "neutral"
)

func (t *NpcNeutralHostile) UnmarshalText(text []byte) error {
	*t = NpcNeutralHostile(string(text))
	return nil
}


// NpcImmuneSkillAttribute 枚举类型定义
type NpcImmuneSkillAttribute string

const (
	NpcImmuneSkillAttribute_NONE NpcImmuneSkillAttribute = "none"
	NpcImmuneSkillAttribute_막기 NpcImmuneSkillAttribute = "막기"
	NpcImmuneSkillAttribute_반격 NpcImmuneSkillAttribute = "반격"
	NpcImmuneSkillAttribute_튕기기 NpcImmuneSkillAttribute = "튕기기"
	NpcImmuneSkillAttribute_방어행동 NpcImmuneSkillAttribute = "방어행동"
	NpcImmuneSkillAttribute_대쉬 NpcImmuneSkillAttribute = "대쉬"
	NpcImmuneSkillAttribute_이동 NpcImmuneSkillAttribute = "이동"
	NpcImmuneSkillAttribute_회피 NpcImmuneSkillAttribute = "회피"
	NpcImmuneSkillAttribute_다운 NpcImmuneSkillAttribute = "다운"
	NpcImmuneSkillAttribute_넉백 NpcImmuneSkillAttribute = "넉백"
	NpcImmuneSkillAttribute_기절 NpcImmuneSkillAttribute = "기절"
	NpcImmuneSkillAttribute_그로기 NpcImmuneSkillAttribute = "그로기"
	NpcImmuneSkillAttribute_공중 NpcImmuneSkillAttribute = "공중"
	NpcImmuneSkillAttribute_행동불가 NpcImmuneSkillAttribute = "행동불가"
	NpcImmuneSkillAttribute_이동불가 NpcImmuneSkillAttribute = "이동불가"
	NpcImmuneSkillAttribute_다운대응 NpcImmuneSkillAttribute = "다운대응"
	NpcImmuneSkillAttribute_막기조건 NpcImmuneSkillAttribute = "막기조건"
	NpcImmuneSkillAttribute_회피조건 NpcImmuneSkillAttribute = "회피조건"
	NpcImmuneSkillAttribute_치명타조건 NpcImmuneSkillAttribute = "치명타조건"
	NpcImmuneSkillAttribute_연계기 NpcImmuneSkillAttribute = "연계기"
	NpcImmuneSkillAttribute_스탠스 NpcImmuneSkillAttribute = "스탠스"
	NpcImmuneSkillAttribute_회복 NpcImmuneSkillAttribute = "회복"
	NpcImmuneSkillAttribute_게이지회복 NpcImmuneSkillAttribute = "게이지회복"
	NpcImmuneSkillAttribute_부활 NpcImmuneSkillAttribute = "부활"
	NpcImmuneSkillAttribute_지원 NpcImmuneSkillAttribute = "지원"
	NpcImmuneSkillAttribute_즉시시전 NpcImmuneSkillAttribute = "즉시시전"
	NpcImmuneSkillAttribute_캐스팅 NpcImmuneSkillAttribute = "캐스팅"
	NpcImmuneSkillAttribute_가드브레이크 NpcImmuneSkillAttribute = "가드브레이크"
	NpcImmuneSkillAttribute_발사체 NpcImmuneSkillAttribute = "발사체"
	NpcImmuneSkillAttribute_발사체2 NpcImmuneSkillAttribute = "발사체2"
	NpcImmuneSkillAttribute_제압 NpcImmuneSkillAttribute = "제압"
	NpcImmuneSkillAttribute_관절기 NpcImmuneSkillAttribute = "관절기"
	NpcImmuneSkillAttribute_장악 NpcImmuneSkillAttribute = "장악"
	NpcImmuneSkillAttribute_비인간장악 NpcImmuneSkillAttribute = "비인간장악"
	NpcImmuneSkillAttribute_흡공 NpcImmuneSkillAttribute = "흡공"
	NpcImmuneSkillAttribute_제압대응 NpcImmuneSkillAttribute = "제압대응"
	NpcImmuneSkillAttribute_장악대응 NpcImmuneSkillAttribute = "장악대응"
	NpcImmuneSkillAttribute_흡공대응 NpcImmuneSkillAttribute = "흡공대응"
	NpcImmuneSkillAttribute_해제 NpcImmuneSkillAttribute = "해제"
	NpcImmuneSkillAttribute_독 NpcImmuneSkillAttribute = "독"
	NpcImmuneSkillAttribute_쿨타임 NpcImmuneSkillAttribute = "쿨타임"
	NpcImmuneSkillAttribute_불 NpcImmuneSkillAttribute = "불"
	NpcImmuneSkillAttribute_얼음 NpcImmuneSkillAttribute = "얼음"
	NpcImmuneSkillAttribute_전기 NpcImmuneSkillAttribute = "전기"
	NpcImmuneSkillAttribute_기공 NpcImmuneSkillAttribute = "기공"
	NpcImmuneSkillAttribute_트리거 NpcImmuneSkillAttribute = "트리거"
	NpcImmuneSkillAttribute_워프 NpcImmuneSkillAttribute = "워프"
	NpcImmuneSkillAttribute_근거리 NpcImmuneSkillAttribute = "근거리"
	NpcImmuneSkillAttribute_원거리 NpcImmuneSkillAttribute = "원거리"
	NpcImmuneSkillAttribute_광역 NpcImmuneSkillAttribute = "광역"
	NpcImmuneSkillAttribute_이동가능 NpcImmuneSkillAttribute = "이동가능"
	NpcImmuneSkillAttribute_데미지존 NpcImmuneSkillAttribute = "데미지존"
	NpcImmuneSkillAttribute_상태면역 NpcImmuneSkillAttribute = "상태면역"
	NpcImmuneSkillAttribute_위치바꾸기 NpcImmuneSkillAttribute = "위치바꾸기"
	NpcImmuneSkillAttribute_은사 NpcImmuneSkillAttribute = "은사"
	NpcImmuneSkillAttribute_도발 NpcImmuneSkillAttribute = "도발"
)

func (t *NpcImmuneSkillAttribute) UnmarshalText(text []byte) error {
	*t = NpcImmuneSkillAttribute(string(text))
	return nil
}


// NpcImmuneEffectAttribute 枚举类型定义
type NpcImmuneEffectAttribute string

const (
	NpcImmuneEffectAttribute_NONE NpcImmuneEffectAttribute = "none"
	NpcImmuneEffectAttribute_회복 NpcImmuneEffectAttribute = "회복"
	NpcImmuneEffectAttribute_진드기 NpcImmuneEffectAttribute = "진드기"
	NpcImmuneEffectAttribute_불 NpcImmuneEffectAttribute = "불"
	NpcImmuneEffectAttribute_은사 NpcImmuneEffectAttribute = "은사"
	NpcImmuneEffectAttribute_거미줄 NpcImmuneEffectAttribute = "거미줄"
	NpcImmuneEffectAttribute_독 NpcImmuneEffectAttribute = "독"
	NpcImmuneEffectAttribute_은신 NpcImmuneEffectAttribute = "은신"
	NpcImmuneEffectAttribute_투명 NpcImmuneEffectAttribute = "투명"
	NpcImmuneEffectAttribute_광기 NpcImmuneEffectAttribute = "광기"
	NpcImmuneEffectAttribute_얼음감옥 NpcImmuneEffectAttribute = "얼음감옥"
	NpcImmuneEffectAttribute_독나방 NpcImmuneEffectAttribute = "독나방"
	NpcImmuneEffectAttribute_가젯드랍 NpcImmuneEffectAttribute = "가젯드랍"
	NpcImmuneEffectAttribute_다운 NpcImmuneEffectAttribute = "다운"
	NpcImmuneEffectAttribute_넉백대시 NpcImmuneEffectAttribute = "넉백대시"
	NpcImmuneEffectAttribute_방어불가 NpcImmuneEffectAttribute = "방어불가"
	NpcImmuneEffectAttribute_도발 NpcImmuneEffectAttribute = "도발"
	NpcImmuneEffectAttribute_도망 NpcImmuneEffectAttribute = "도망"
	NpcImmuneEffectAttribute_이동불가 NpcImmuneEffectAttribute = "이동불가"
	NpcImmuneEffectAttribute_대시불가 NpcImmuneEffectAttribute = "대시불가"
	NpcImmuneEffectAttribute_감속 NpcImmuneEffectAttribute = "감속"
	NpcImmuneEffectAttribute_기절 NpcImmuneEffectAttribute = "기절"
	NpcImmuneEffectAttribute_얼어붙음 NpcImmuneEffectAttribute = "얼어붙음"
	NpcImmuneEffectAttribute_행동불가 NpcImmuneEffectAttribute = "행동불가"
	NpcImmuneEffectAttribute_출혈 NpcImmuneEffectAttribute = "출혈"
	NpcImmuneEffectAttribute_치유 NpcImmuneEffectAttribute = "치유"
	NpcImmuneEffectAttribute_얼음 NpcImmuneEffectAttribute = "얼음"
	NpcImmuneEffectAttribute_맹독 NpcImmuneEffectAttribute = "맹독"
	NpcImmuneEffectAttribute_막기 NpcImmuneEffectAttribute = "막기"
	NpcImmuneEffectAttribute_속박 NpcImmuneEffectAttribute = "속박"
	NpcImmuneEffectAttribute_제압 NpcImmuneEffectAttribute = "제압"
	NpcImmuneEffectAttribute_위치바꾸기 NpcImmuneEffectAttribute = "위치바꾸기"
	NpcImmuneEffectAttribute_장악연계 NpcImmuneEffectAttribute = "장악연계"
	NpcImmuneEffectAttribute_무적 NpcImmuneEffectAttribute = "무적"
	NpcImmuneEffectAttribute_멍해짐 NpcImmuneEffectAttribute = "멍해짐"
	NpcImmuneEffectAttribute_앞차기 NpcImmuneEffectAttribute = "앞차기"
	NpcImmuneEffectAttribute_혼절 NpcImmuneEffectAttribute = "혼절"
	NpcImmuneEffectAttribute_광폭해짐 NpcImmuneEffectAttribute = "광폭해짐"
	NpcImmuneEffectAttribute_공중 NpcImmuneEffectAttribute = "공중"
	NpcImmuneEffectAttribute_그로기 NpcImmuneEffectAttribute = "그로기"
	NpcImmuneEffectAttribute_난무 NpcImmuneEffectAttribute = "난무"
	NpcImmuneEffectAttribute_넉백 NpcImmuneEffectAttribute = "넉백"
	NpcImmuneEffectAttribute_흡공 NpcImmuneEffectAttribute = "흡공"
	NpcImmuneEffectAttribute_퀘스트_1 NpcImmuneEffectAttribute = "퀘스트-1"
	NpcImmuneEffectAttribute_퀘스트_2 NpcImmuneEffectAttribute = "퀘스트-2"
	NpcImmuneEffectAttribute_퀘스트_3 NpcImmuneEffectAttribute = "퀘스트-3"
	NpcImmuneEffectAttribute_퀘스트_4 NpcImmuneEffectAttribute = "퀘스트-4"
	NpcImmuneEffectAttribute_퀘스트_5 NpcImmuneEffectAttribute = "퀘스트-5"
	NpcImmuneEffectAttribute_대상공중 NpcImmuneEffectAttribute = "대상공중"
	NpcImmuneEffectAttribute_보스_1 NpcImmuneEffectAttribute = "보스-1"
	NpcImmuneEffectAttribute_보스_2 NpcImmuneEffectAttribute = "보스-2"
	NpcImmuneEffectAttribute_보스_3 NpcImmuneEffectAttribute = "보스-3"
	NpcImmuneEffectAttribute_보스대쉬 NpcImmuneEffectAttribute = "보스대쉬"
	NpcImmuneEffectAttribute_그림자 NpcImmuneEffectAttribute = "그림자"
	NpcImmuneEffectAttribute_중첩불가1 NpcImmuneEffectAttribute = "중첩불가1"
	NpcImmuneEffectAttribute_중첩불가2 NpcImmuneEffectAttribute = "중첩불가2"
	NpcImmuneEffectAttribute_조건만족 NpcImmuneEffectAttribute = "조건만족"
	NpcImmuneEffectAttribute_소환사독 NpcImmuneEffectAttribute = "소환사독"
	NpcImmuneEffectAttribute_탱킹장판 NpcImmuneEffectAttribute = "탱킹장판"
	NpcImmuneEffectAttribute_검막 NpcImmuneEffectAttribute = "검막"
	NpcImmuneEffectAttribute_비트 NpcImmuneEffectAttribute = "비트"
	NpcImmuneEffectAttribute_홍옥 NpcImmuneEffectAttribute = "홍옥"
	NpcImmuneEffectAttribute_녹주석 NpcImmuneEffectAttribute = "녹주석"
	NpcImmuneEffectAttribute_보스저항_1 NpcImmuneEffectAttribute = "보스저항-1"
	NpcImmuneEffectAttribute_보스저항_2 NpcImmuneEffectAttribute = "보스저항-2"
	NpcImmuneEffectAttribute_보스저항_3 NpcImmuneEffectAttribute = "보스저항-3"
	NpcImmuneEffectAttribute_보스저항_4 NpcImmuneEffectAttribute = "보스저항-4"
	NpcImmuneEffectAttribute_보스저항_5 NpcImmuneEffectAttribute = "보스저항-5"
	NpcImmuneEffectAttribute_낙인저항_1 NpcImmuneEffectAttribute = "낙인저항-1"
	NpcImmuneEffectAttribute_낙인저항_2 NpcImmuneEffectAttribute = "낙인저항-2"
	NpcImmuneEffectAttribute_낙인저항_3 NpcImmuneEffectAttribute = "낙인저항-3"
	NpcImmuneEffectAttribute_낙인저항_4 NpcImmuneEffectAttribute = "낙인저항-4"
	NpcImmuneEffectAttribute_마성_1 NpcImmuneEffectAttribute = "마성-1"
	NpcImmuneEffectAttribute_마성_2 NpcImmuneEffectAttribute = "마성-2"
	NpcImmuneEffectAttribute_마성_3 NpcImmuneEffectAttribute = "마성-3"
	NpcImmuneEffectAttribute_마성_4 NpcImmuneEffectAttribute = "마성-4"
	NpcImmuneEffectAttribute_주술체 NpcImmuneEffectAttribute = "주술체"
	NpcImmuneEffectAttribute_소울 NpcImmuneEffectAttribute = "소울"
	NpcImmuneEffectAttribute_부적 NpcImmuneEffectAttribute = "부적"
	NpcImmuneEffectAttribute_환마 NpcImmuneEffectAttribute = "환마"
	NpcImmuneEffectAttribute_반사 NpcImmuneEffectAttribute = "반사"
	NpcImmuneEffectAttribute_NPC_1 NpcImmuneEffectAttribute = "NPC-1"
	NpcImmuneEffectAttribute_NPC_2 NpcImmuneEffectAttribute = "NPC-2"
	NpcImmuneEffectAttribute_NPC_3 NpcImmuneEffectAttribute = "NPC-3"
	NpcImmuneEffectAttribute_NPC_4 NpcImmuneEffectAttribute = "NPC-4"
	NpcImmuneEffectAttribute_NPC_5 NpcImmuneEffectAttribute = "NPC-5"
	NpcImmuneEffectAttribute_NPC_6 NpcImmuneEffectAttribute = "NPC-6"
	NpcImmuneEffectAttribute_NPC_7 NpcImmuneEffectAttribute = "NPC-7"
	NpcImmuneEffectAttribute_NPC_8 NpcImmuneEffectAttribute = "NPC-8"
	NpcImmuneEffectAttribute_NPC_9 NpcImmuneEffectAttribute = "NPC-9"
	NpcImmuneEffectAttribute_NPC_10 NpcImmuneEffectAttribute = "NPC-10"
	NpcImmuneEffectAttribute_낙인저항_5 NpcImmuneEffectAttribute = "낙인저항-5"
	NpcImmuneEffectAttribute_낙인저항_6 NpcImmuneEffectAttribute = "낙인저항-6"
	NpcImmuneEffectAttribute_낙인저항_7 NpcImmuneEffectAttribute = "낙인저항-7"
	NpcImmuneEffectAttribute_낙인저항_8 NpcImmuneEffectAttribute = "낙인저항-8"
	NpcImmuneEffectAttribute_클래스_1 NpcImmuneEffectAttribute = "클래스-1"
	NpcImmuneEffectAttribute_클래스_2 NpcImmuneEffectAttribute = "클래스-2"
	NpcImmuneEffectAttribute_클래스_3 NpcImmuneEffectAttribute = "클래스-3"
	NpcImmuneEffectAttribute_클래스_4 NpcImmuneEffectAttribute = "클래스-4"
	NpcImmuneEffectAttribute_클래스_5 NpcImmuneEffectAttribute = "클래스-5"
	NpcImmuneEffectAttribute_클래스_6 NpcImmuneEffectAttribute = "클래스-6"
	NpcImmuneEffectAttribute_클래스_7 NpcImmuneEffectAttribute = "클래스-7"
	NpcImmuneEffectAttribute_클래스_8 NpcImmuneEffectAttribute = "클래스-8"
	NpcImmuneEffectAttribute_클래스_9 NpcImmuneEffectAttribute = "클래스-9"
	NpcImmuneEffectAttribute_클래스_10 NpcImmuneEffectAttribute = "클래스-10"
	NpcImmuneEffectAttribute_클래스_11 NpcImmuneEffectAttribute = "클래스-11"
	NpcImmuneEffectAttribute_클래스_12 NpcImmuneEffectAttribute = "클래스-12"
	NpcImmuneEffectAttribute_클래스_13 NpcImmuneEffectAttribute = "클래스-13"
	NpcImmuneEffectAttribute_클래스_14 NpcImmuneEffectAttribute = "클래스-14"
	NpcImmuneEffectAttribute_클래스_15 NpcImmuneEffectAttribute = "클래스-15"
	NpcImmuneEffectAttribute_클래스_16 NpcImmuneEffectAttribute = "클래스-16"
	NpcImmuneEffectAttribute_클래스_17 NpcImmuneEffectAttribute = "클래스-17"
	NpcImmuneEffectAttribute_클래스_18 NpcImmuneEffectAttribute = "클래스-18"
	NpcImmuneEffectAttribute_클래스_19 NpcImmuneEffectAttribute = "클래스-19"
	NpcImmuneEffectAttribute_클래스_20 NpcImmuneEffectAttribute = "클래스-20"
	NpcImmuneEffectAttribute_클래스_21 NpcImmuneEffectAttribute = "클래스-21"
	NpcImmuneEffectAttribute_클래스_22 NpcImmuneEffectAttribute = "클래스-22"
	NpcImmuneEffectAttribute_클래스_23 NpcImmuneEffectAttribute = "클래스-23"
	NpcImmuneEffectAttribute_클래스_24 NpcImmuneEffectAttribute = "클래스-24"
	NpcImmuneEffectAttribute_클래스_25 NpcImmuneEffectAttribute = "클래스-25"
	NpcImmuneEffectAttribute_클래스_26 NpcImmuneEffectAttribute = "클래스-26"
	NpcImmuneEffectAttribute_클래스_27 NpcImmuneEffectAttribute = "클래스-27"
	NpcImmuneEffectAttribute_클래스_28 NpcImmuneEffectAttribute = "클래스-28"
	NpcImmuneEffectAttribute_클래스_29 NpcImmuneEffectAttribute = "클래스-29"
	NpcImmuneEffectAttribute_클래스_30 NpcImmuneEffectAttribute = "클래스-30"
	NpcImmuneEffectAttribute_클래스_31 NpcImmuneEffectAttribute = "클래스-31"
	NpcImmuneEffectAttribute_클래스_32 NpcImmuneEffectAttribute = "클래스-32"
	NpcImmuneEffectAttribute_클래스_33 NpcImmuneEffectAttribute = "클래스-33"
	NpcImmuneEffectAttribute_클래스_34 NpcImmuneEffectAttribute = "클래스-34"
	NpcImmuneEffectAttribute_클래스_35 NpcImmuneEffectAttribute = "클래스-35"
	NpcImmuneEffectAttribute_클래스_36 NpcImmuneEffectAttribute = "클래스-36"
	NpcImmuneEffectAttribute_클래스_37 NpcImmuneEffectAttribute = "클래스-37"
	NpcImmuneEffectAttribute_클래스_38 NpcImmuneEffectAttribute = "클래스-38"
	NpcImmuneEffectAttribute_클래스_39 NpcImmuneEffectAttribute = "클래스-39"
	NpcImmuneEffectAttribute_클래스_40 NpcImmuneEffectAttribute = "클래스-40"
	NpcImmuneEffectAttribute_클래스_41 NpcImmuneEffectAttribute = "클래스-41"
	NpcImmuneEffectAttribute_클래스_42 NpcImmuneEffectAttribute = "클래스-42"
	NpcImmuneEffectAttribute_클래스_43 NpcImmuneEffectAttribute = "클래스-43"
	NpcImmuneEffectAttribute_클래스_44 NpcImmuneEffectAttribute = "클래스-44"
	NpcImmuneEffectAttribute_클래스_45 NpcImmuneEffectAttribute = "클래스-45"
	NpcImmuneEffectAttribute_클래스_46 NpcImmuneEffectAttribute = "클래스-46"
	NpcImmuneEffectAttribute_클래스_47 NpcImmuneEffectAttribute = "클래스-47"
	NpcImmuneEffectAttribute_클래스_48 NpcImmuneEffectAttribute = "클래스-48"
	NpcImmuneEffectAttribute_클래스_49 NpcImmuneEffectAttribute = "클래스-49"
	NpcImmuneEffectAttribute_클래스_50 NpcImmuneEffectAttribute = "클래스-50"
	NpcImmuneEffectAttribute_클래스_51 NpcImmuneEffectAttribute = "클래스-51"
	NpcImmuneEffectAttribute_클래스_52 NpcImmuneEffectAttribute = "클래스-52"
	NpcImmuneEffectAttribute_클래스_53 NpcImmuneEffectAttribute = "클래스-53"
	NpcImmuneEffectAttribute_클래스_54 NpcImmuneEffectAttribute = "클래스-54"
	NpcImmuneEffectAttribute_클래스_55 NpcImmuneEffectAttribute = "클래스-55"
	NpcImmuneEffectAttribute_클래스_56 NpcImmuneEffectAttribute = "클래스-56"
	NpcImmuneEffectAttribute_클래스_57 NpcImmuneEffectAttribute = "클래스-57"
	NpcImmuneEffectAttribute_클래스_58 NpcImmuneEffectAttribute = "클래스-58"
	NpcImmuneEffectAttribute_클래스_59 NpcImmuneEffectAttribute = "클래스-59"
	NpcImmuneEffectAttribute_클래스_60 NpcImmuneEffectAttribute = "클래스-60"
	NpcImmuneEffectAttribute_아이템조건_1 NpcImmuneEffectAttribute = "아이템조건-1"
	NpcImmuneEffectAttribute_어택글라이드 NpcImmuneEffectAttribute = "어택글라이드"
	NpcImmuneEffectAttribute_문양_1 NpcImmuneEffectAttribute = "문양-1"
	NpcImmuneEffectAttribute_문양_2 NpcImmuneEffectAttribute = "문양-2"
	NpcImmuneEffectAttribute_문양_3 NpcImmuneEffectAttribute = "문양-3"
	NpcImmuneEffectAttribute_문양_4 NpcImmuneEffectAttribute = "문양-4"
	NpcImmuneEffectAttribute_문양_5 NpcImmuneEffectAttribute = "문양-5"
	NpcImmuneEffectAttribute_문양_6 NpcImmuneEffectAttribute = "문양-6"
	NpcImmuneEffectAttribute_문양_7 NpcImmuneEffectAttribute = "문양-7"
	NpcImmuneEffectAttribute_문양_8 NpcImmuneEffectAttribute = "문양-8"
	NpcImmuneEffectAttribute_문양_9 NpcImmuneEffectAttribute = "문양-9"
	NpcImmuneEffectAttribute_문양_10 NpcImmuneEffectAttribute = "문양-10"
	NpcImmuneEffectAttribute_문양_11 NpcImmuneEffectAttribute = "문양-11"
	NpcImmuneEffectAttribute_문양_12 NpcImmuneEffectAttribute = "문양-12"
	NpcImmuneEffectAttribute_문양_13 NpcImmuneEffectAttribute = "문양-13"
	NpcImmuneEffectAttribute_문양_14 NpcImmuneEffectAttribute = "문양-14"
	NpcImmuneEffectAttribute_문양_15 NpcImmuneEffectAttribute = "문양-15"
	NpcImmuneEffectAttribute_문양_16 NpcImmuneEffectAttribute = "문양-16"
	NpcImmuneEffectAttribute_문양_17 NpcImmuneEffectAttribute = "문양-17"
	NpcImmuneEffectAttribute_문양_18 NpcImmuneEffectAttribute = "문양-18"
	NpcImmuneEffectAttribute_문양_19 NpcImmuneEffectAttribute = "문양-19"
	NpcImmuneEffectAttribute_문양_20 NpcImmuneEffectAttribute = "문양-20"
	NpcImmuneEffectAttribute_기믹_1 NpcImmuneEffectAttribute = "기믹-1"
	NpcImmuneEffectAttribute_기믹_2 NpcImmuneEffectAttribute = "기믹-2"
	NpcImmuneEffectAttribute_기믹_3 NpcImmuneEffectAttribute = "기믹-3"
	NpcImmuneEffectAttribute_기믹_4 NpcImmuneEffectAttribute = "기믹-4"
	NpcImmuneEffectAttribute_기믹_5 NpcImmuneEffectAttribute = "기믹-5"
	NpcImmuneEffectAttribute_던전보스_1 NpcImmuneEffectAttribute = "던전보스-1"
	NpcImmuneEffectAttribute_기믹_6 NpcImmuneEffectAttribute = "기믹-6"
	NpcImmuneEffectAttribute_기믹_7 NpcImmuneEffectAttribute = "기믹-7"
	NpcImmuneEffectAttribute_기믹_8 NpcImmuneEffectAttribute = "기믹-8"
	NpcImmuneEffectAttribute_기믹_9 NpcImmuneEffectAttribute = "기믹-9"
	NpcImmuneEffectAttribute_기믹_10 NpcImmuneEffectAttribute = "기믹-10"
	NpcImmuneEffectAttribute_중첩불가3 NpcImmuneEffectAttribute = "중첩불가3"
)

func (t *NpcImmuneEffectAttribute) UnmarshalText(text []byte) error {
	*t = NpcImmuneEffectAttribute(string(text))
	return nil
}


// NpcImmuneBreakerAttribute 枚举类型定义
type NpcImmuneBreakerAttribute string

const (
	NpcImmuneBreakerAttribute_NONE NpcImmuneBreakerAttribute = "none"
	NpcImmuneBreakerAttribute_회복 NpcImmuneBreakerAttribute = "회복"
	NpcImmuneBreakerAttribute_진드기 NpcImmuneBreakerAttribute = "진드기"
	NpcImmuneBreakerAttribute_불 NpcImmuneBreakerAttribute = "불"
	NpcImmuneBreakerAttribute_은사 NpcImmuneBreakerAttribute = "은사"
	NpcImmuneBreakerAttribute_거미줄 NpcImmuneBreakerAttribute = "거미줄"
	NpcImmuneBreakerAttribute_독 NpcImmuneBreakerAttribute = "독"
	NpcImmuneBreakerAttribute_은신 NpcImmuneBreakerAttribute = "은신"
	NpcImmuneBreakerAttribute_투명 NpcImmuneBreakerAttribute = "투명"
	NpcImmuneBreakerAttribute_광기 NpcImmuneBreakerAttribute = "광기"
	NpcImmuneBreakerAttribute_얼음감옥 NpcImmuneBreakerAttribute = "얼음감옥"
	NpcImmuneBreakerAttribute_독나방 NpcImmuneBreakerAttribute = "독나방"
	NpcImmuneBreakerAttribute_가젯드랍 NpcImmuneBreakerAttribute = "가젯드랍"
	NpcImmuneBreakerAttribute_다운 NpcImmuneBreakerAttribute = "다운"
	NpcImmuneBreakerAttribute_넉백대시 NpcImmuneBreakerAttribute = "넉백대시"
	NpcImmuneBreakerAttribute_방어불가 NpcImmuneBreakerAttribute = "방어불가"
	NpcImmuneBreakerAttribute_도발 NpcImmuneBreakerAttribute = "도발"
	NpcImmuneBreakerAttribute_도망 NpcImmuneBreakerAttribute = "도망"
	NpcImmuneBreakerAttribute_이동불가 NpcImmuneBreakerAttribute = "이동불가"
	NpcImmuneBreakerAttribute_대시불가 NpcImmuneBreakerAttribute = "대시불가"
	NpcImmuneBreakerAttribute_감속 NpcImmuneBreakerAttribute = "감속"
	NpcImmuneBreakerAttribute_기절 NpcImmuneBreakerAttribute = "기절"
	NpcImmuneBreakerAttribute_얼어붙음 NpcImmuneBreakerAttribute = "얼어붙음"
	NpcImmuneBreakerAttribute_행동불가 NpcImmuneBreakerAttribute = "행동불가"
	NpcImmuneBreakerAttribute_출혈 NpcImmuneBreakerAttribute = "출혈"
	NpcImmuneBreakerAttribute_치유 NpcImmuneBreakerAttribute = "치유"
	NpcImmuneBreakerAttribute_얼음 NpcImmuneBreakerAttribute = "얼음"
	NpcImmuneBreakerAttribute_맹독 NpcImmuneBreakerAttribute = "맹독"
	NpcImmuneBreakerAttribute_막기 NpcImmuneBreakerAttribute = "막기"
	NpcImmuneBreakerAttribute_속박 NpcImmuneBreakerAttribute = "속박"
	NpcImmuneBreakerAttribute_제압 NpcImmuneBreakerAttribute = "제압"
	NpcImmuneBreakerAttribute_위치바꾸기 NpcImmuneBreakerAttribute = "위치바꾸기"
	NpcImmuneBreakerAttribute_장악연계 NpcImmuneBreakerAttribute = "장악연계"
	NpcImmuneBreakerAttribute_무적 NpcImmuneBreakerAttribute = "무적"
	NpcImmuneBreakerAttribute_멍해짐 NpcImmuneBreakerAttribute = "멍해짐"
	NpcImmuneBreakerAttribute_앞차기 NpcImmuneBreakerAttribute = "앞차기"
	NpcImmuneBreakerAttribute_혼절 NpcImmuneBreakerAttribute = "혼절"
	NpcImmuneBreakerAttribute_광폭해짐 NpcImmuneBreakerAttribute = "광폭해짐"
	NpcImmuneBreakerAttribute_공중 NpcImmuneBreakerAttribute = "공중"
	NpcImmuneBreakerAttribute_그로기 NpcImmuneBreakerAttribute = "그로기"
	NpcImmuneBreakerAttribute_난무 NpcImmuneBreakerAttribute = "난무"
	NpcImmuneBreakerAttribute_넉백 NpcImmuneBreakerAttribute = "넉백"
	NpcImmuneBreakerAttribute_흡공 NpcImmuneBreakerAttribute = "흡공"
	NpcImmuneBreakerAttribute_퀘스트_1 NpcImmuneBreakerAttribute = "퀘스트-1"
	NpcImmuneBreakerAttribute_퀘스트_2 NpcImmuneBreakerAttribute = "퀘스트-2"
	NpcImmuneBreakerAttribute_퀘스트_3 NpcImmuneBreakerAttribute = "퀘스트-3"
	NpcImmuneBreakerAttribute_퀘스트_4 NpcImmuneBreakerAttribute = "퀘스트-4"
	NpcImmuneBreakerAttribute_퀘스트_5 NpcImmuneBreakerAttribute = "퀘스트-5"
	NpcImmuneBreakerAttribute_대상공중 NpcImmuneBreakerAttribute = "대상공중"
	NpcImmuneBreakerAttribute_보스_1 NpcImmuneBreakerAttribute = "보스-1"
	NpcImmuneBreakerAttribute_보스_2 NpcImmuneBreakerAttribute = "보스-2"
	NpcImmuneBreakerAttribute_보스_3 NpcImmuneBreakerAttribute = "보스-3"
	NpcImmuneBreakerAttribute_보스대쉬 NpcImmuneBreakerAttribute = "보스대쉬"
	NpcImmuneBreakerAttribute_그림자 NpcImmuneBreakerAttribute = "그림자"
	NpcImmuneBreakerAttribute_중첩불가1 NpcImmuneBreakerAttribute = "중첩불가1"
	NpcImmuneBreakerAttribute_중첩불가2 NpcImmuneBreakerAttribute = "중첩불가2"
	NpcImmuneBreakerAttribute_조건만족 NpcImmuneBreakerAttribute = "조건만족"
	NpcImmuneBreakerAttribute_소환사독 NpcImmuneBreakerAttribute = "소환사독"
	NpcImmuneBreakerAttribute_탱킹장판 NpcImmuneBreakerAttribute = "탱킹장판"
	NpcImmuneBreakerAttribute_검막 NpcImmuneBreakerAttribute = "검막"
	NpcImmuneBreakerAttribute_비트 NpcImmuneBreakerAttribute = "비트"
	NpcImmuneBreakerAttribute_홍옥 NpcImmuneBreakerAttribute = "홍옥"
	NpcImmuneBreakerAttribute_녹주석 NpcImmuneBreakerAttribute = "녹주석"
	NpcImmuneBreakerAttribute_보스저항_1 NpcImmuneBreakerAttribute = "보스저항-1"
	NpcImmuneBreakerAttribute_보스저항_2 NpcImmuneBreakerAttribute = "보스저항-2"
	NpcImmuneBreakerAttribute_보스저항_3 NpcImmuneBreakerAttribute = "보스저항-3"
	NpcImmuneBreakerAttribute_보스저항_4 NpcImmuneBreakerAttribute = "보스저항-4"
	NpcImmuneBreakerAttribute_보스저항_5 NpcImmuneBreakerAttribute = "보스저항-5"
	NpcImmuneBreakerAttribute_낙인저항_1 NpcImmuneBreakerAttribute = "낙인저항-1"
	NpcImmuneBreakerAttribute_낙인저항_2 NpcImmuneBreakerAttribute = "낙인저항-2"
	NpcImmuneBreakerAttribute_낙인저항_3 NpcImmuneBreakerAttribute = "낙인저항-3"
	NpcImmuneBreakerAttribute_낙인저항_4 NpcImmuneBreakerAttribute = "낙인저항-4"
	NpcImmuneBreakerAttribute_마성_1 NpcImmuneBreakerAttribute = "마성-1"
	NpcImmuneBreakerAttribute_마성_2 NpcImmuneBreakerAttribute = "마성-2"
	NpcImmuneBreakerAttribute_마성_3 NpcImmuneBreakerAttribute = "마성-3"
	NpcImmuneBreakerAttribute_마성_4 NpcImmuneBreakerAttribute = "마성-4"
	NpcImmuneBreakerAttribute_주술체 NpcImmuneBreakerAttribute = "주술체"
	NpcImmuneBreakerAttribute_소울 NpcImmuneBreakerAttribute = "소울"
	NpcImmuneBreakerAttribute_부적 NpcImmuneBreakerAttribute = "부적"
	NpcImmuneBreakerAttribute_환마 NpcImmuneBreakerAttribute = "환마"
	NpcImmuneBreakerAttribute_반사 NpcImmuneBreakerAttribute = "반사"
	NpcImmuneBreakerAttribute_NPC_1 NpcImmuneBreakerAttribute = "NPC-1"
	NpcImmuneBreakerAttribute_NPC_2 NpcImmuneBreakerAttribute = "NPC-2"
	NpcImmuneBreakerAttribute_NPC_3 NpcImmuneBreakerAttribute = "NPC-3"
	NpcImmuneBreakerAttribute_NPC_4 NpcImmuneBreakerAttribute = "NPC-4"
	NpcImmuneBreakerAttribute_NPC_5 NpcImmuneBreakerAttribute = "NPC-5"
	NpcImmuneBreakerAttribute_NPC_6 NpcImmuneBreakerAttribute = "NPC-6"
	NpcImmuneBreakerAttribute_NPC_7 NpcImmuneBreakerAttribute = "NPC-7"
	NpcImmuneBreakerAttribute_NPC_8 NpcImmuneBreakerAttribute = "NPC-8"
	NpcImmuneBreakerAttribute_NPC_9 NpcImmuneBreakerAttribute = "NPC-9"
	NpcImmuneBreakerAttribute_NPC_10 NpcImmuneBreakerAttribute = "NPC-10"
	NpcImmuneBreakerAttribute_낙인저항_5 NpcImmuneBreakerAttribute = "낙인저항-5"
	NpcImmuneBreakerAttribute_낙인저항_6 NpcImmuneBreakerAttribute = "낙인저항-6"
	NpcImmuneBreakerAttribute_낙인저항_7 NpcImmuneBreakerAttribute = "낙인저항-7"
	NpcImmuneBreakerAttribute_낙인저항_8 NpcImmuneBreakerAttribute = "낙인저항-8"
	NpcImmuneBreakerAttribute_클래스_1 NpcImmuneBreakerAttribute = "클래스-1"
	NpcImmuneBreakerAttribute_클래스_2 NpcImmuneBreakerAttribute = "클래스-2"
	NpcImmuneBreakerAttribute_클래스_3 NpcImmuneBreakerAttribute = "클래스-3"
	NpcImmuneBreakerAttribute_클래스_4 NpcImmuneBreakerAttribute = "클래스-4"
	NpcImmuneBreakerAttribute_클래스_5 NpcImmuneBreakerAttribute = "클래스-5"
	NpcImmuneBreakerAttribute_클래스_6 NpcImmuneBreakerAttribute = "클래스-6"
	NpcImmuneBreakerAttribute_클래스_7 NpcImmuneBreakerAttribute = "클래스-7"
	NpcImmuneBreakerAttribute_클래스_8 NpcImmuneBreakerAttribute = "클래스-8"
	NpcImmuneBreakerAttribute_클래스_9 NpcImmuneBreakerAttribute = "클래스-9"
	NpcImmuneBreakerAttribute_클래스_10 NpcImmuneBreakerAttribute = "클래스-10"
	NpcImmuneBreakerAttribute_클래스_11 NpcImmuneBreakerAttribute = "클래스-11"
	NpcImmuneBreakerAttribute_클래스_12 NpcImmuneBreakerAttribute = "클래스-12"
	NpcImmuneBreakerAttribute_클래스_13 NpcImmuneBreakerAttribute = "클래스-13"
	NpcImmuneBreakerAttribute_클래스_14 NpcImmuneBreakerAttribute = "클래스-14"
	NpcImmuneBreakerAttribute_클래스_15 NpcImmuneBreakerAttribute = "클래스-15"
	NpcImmuneBreakerAttribute_클래스_16 NpcImmuneBreakerAttribute = "클래스-16"
	NpcImmuneBreakerAttribute_클래스_17 NpcImmuneBreakerAttribute = "클래스-17"
	NpcImmuneBreakerAttribute_클래스_18 NpcImmuneBreakerAttribute = "클래스-18"
	NpcImmuneBreakerAttribute_클래스_19 NpcImmuneBreakerAttribute = "클래스-19"
	NpcImmuneBreakerAttribute_클래스_20 NpcImmuneBreakerAttribute = "클래스-20"
	NpcImmuneBreakerAttribute_클래스_21 NpcImmuneBreakerAttribute = "클래스-21"
	NpcImmuneBreakerAttribute_클래스_22 NpcImmuneBreakerAttribute = "클래스-22"
	NpcImmuneBreakerAttribute_클래스_23 NpcImmuneBreakerAttribute = "클래스-23"
	NpcImmuneBreakerAttribute_클래스_24 NpcImmuneBreakerAttribute = "클래스-24"
	NpcImmuneBreakerAttribute_클래스_25 NpcImmuneBreakerAttribute = "클래스-25"
	NpcImmuneBreakerAttribute_클래스_26 NpcImmuneBreakerAttribute = "클래스-26"
	NpcImmuneBreakerAttribute_클래스_27 NpcImmuneBreakerAttribute = "클래스-27"
	NpcImmuneBreakerAttribute_클래스_28 NpcImmuneBreakerAttribute = "클래스-28"
	NpcImmuneBreakerAttribute_클래스_29 NpcImmuneBreakerAttribute = "클래스-29"
	NpcImmuneBreakerAttribute_클래스_30 NpcImmuneBreakerAttribute = "클래스-30"
	NpcImmuneBreakerAttribute_클래스_31 NpcImmuneBreakerAttribute = "클래스-31"
	NpcImmuneBreakerAttribute_클래스_32 NpcImmuneBreakerAttribute = "클래스-32"
	NpcImmuneBreakerAttribute_클래스_33 NpcImmuneBreakerAttribute = "클래스-33"
	NpcImmuneBreakerAttribute_클래스_34 NpcImmuneBreakerAttribute = "클래스-34"
	NpcImmuneBreakerAttribute_클래스_35 NpcImmuneBreakerAttribute = "클래스-35"
	NpcImmuneBreakerAttribute_클래스_36 NpcImmuneBreakerAttribute = "클래스-36"
	NpcImmuneBreakerAttribute_클래스_37 NpcImmuneBreakerAttribute = "클래스-37"
	NpcImmuneBreakerAttribute_클래스_38 NpcImmuneBreakerAttribute = "클래스-38"
	NpcImmuneBreakerAttribute_클래스_39 NpcImmuneBreakerAttribute = "클래스-39"
	NpcImmuneBreakerAttribute_클래스_40 NpcImmuneBreakerAttribute = "클래스-40"
	NpcImmuneBreakerAttribute_클래스_41 NpcImmuneBreakerAttribute = "클래스-41"
	NpcImmuneBreakerAttribute_클래스_42 NpcImmuneBreakerAttribute = "클래스-42"
	NpcImmuneBreakerAttribute_클래스_43 NpcImmuneBreakerAttribute = "클래스-43"
	NpcImmuneBreakerAttribute_클래스_44 NpcImmuneBreakerAttribute = "클래스-44"
	NpcImmuneBreakerAttribute_클래스_45 NpcImmuneBreakerAttribute = "클래스-45"
	NpcImmuneBreakerAttribute_클래스_46 NpcImmuneBreakerAttribute = "클래스-46"
	NpcImmuneBreakerAttribute_클래스_47 NpcImmuneBreakerAttribute = "클래스-47"
	NpcImmuneBreakerAttribute_클래스_48 NpcImmuneBreakerAttribute = "클래스-48"
	NpcImmuneBreakerAttribute_클래스_49 NpcImmuneBreakerAttribute = "클래스-49"
	NpcImmuneBreakerAttribute_클래스_50 NpcImmuneBreakerAttribute = "클래스-50"
	NpcImmuneBreakerAttribute_클래스_51 NpcImmuneBreakerAttribute = "클래스-51"
	NpcImmuneBreakerAttribute_클래스_52 NpcImmuneBreakerAttribute = "클래스-52"
	NpcImmuneBreakerAttribute_클래스_53 NpcImmuneBreakerAttribute = "클래스-53"
	NpcImmuneBreakerAttribute_클래스_54 NpcImmuneBreakerAttribute = "클래스-54"
	NpcImmuneBreakerAttribute_클래스_55 NpcImmuneBreakerAttribute = "클래스-55"
	NpcImmuneBreakerAttribute_클래스_56 NpcImmuneBreakerAttribute = "클래스-56"
	NpcImmuneBreakerAttribute_클래스_57 NpcImmuneBreakerAttribute = "클래스-57"
	NpcImmuneBreakerAttribute_클래스_58 NpcImmuneBreakerAttribute = "클래스-58"
	NpcImmuneBreakerAttribute_클래스_59 NpcImmuneBreakerAttribute = "클래스-59"
	NpcImmuneBreakerAttribute_클래스_60 NpcImmuneBreakerAttribute = "클래스-60"
	NpcImmuneBreakerAttribute_아이템조건_1 NpcImmuneBreakerAttribute = "아이템조건-1"
	NpcImmuneBreakerAttribute_어택글라이드 NpcImmuneBreakerAttribute = "어택글라이드"
	NpcImmuneBreakerAttribute_문양_1 NpcImmuneBreakerAttribute = "문양-1"
	NpcImmuneBreakerAttribute_문양_2 NpcImmuneBreakerAttribute = "문양-2"
	NpcImmuneBreakerAttribute_문양_3 NpcImmuneBreakerAttribute = "문양-3"
	NpcImmuneBreakerAttribute_문양_4 NpcImmuneBreakerAttribute = "문양-4"
	NpcImmuneBreakerAttribute_문양_5 NpcImmuneBreakerAttribute = "문양-5"
	NpcImmuneBreakerAttribute_문양_6 NpcImmuneBreakerAttribute = "문양-6"
	NpcImmuneBreakerAttribute_문양_7 NpcImmuneBreakerAttribute = "문양-7"
	NpcImmuneBreakerAttribute_문양_8 NpcImmuneBreakerAttribute = "문양-8"
	NpcImmuneBreakerAttribute_문양_9 NpcImmuneBreakerAttribute = "문양-9"
	NpcImmuneBreakerAttribute_문양_10 NpcImmuneBreakerAttribute = "문양-10"
	NpcImmuneBreakerAttribute_문양_11 NpcImmuneBreakerAttribute = "문양-11"
	NpcImmuneBreakerAttribute_문양_12 NpcImmuneBreakerAttribute = "문양-12"
	NpcImmuneBreakerAttribute_문양_13 NpcImmuneBreakerAttribute = "문양-13"
	NpcImmuneBreakerAttribute_문양_14 NpcImmuneBreakerAttribute = "문양-14"
	NpcImmuneBreakerAttribute_문양_15 NpcImmuneBreakerAttribute = "문양-15"
	NpcImmuneBreakerAttribute_문양_16 NpcImmuneBreakerAttribute = "문양-16"
	NpcImmuneBreakerAttribute_문양_17 NpcImmuneBreakerAttribute = "문양-17"
	NpcImmuneBreakerAttribute_문양_18 NpcImmuneBreakerAttribute = "문양-18"
	NpcImmuneBreakerAttribute_문양_19 NpcImmuneBreakerAttribute = "문양-19"
	NpcImmuneBreakerAttribute_문양_20 NpcImmuneBreakerAttribute = "문양-20"
	NpcImmuneBreakerAttribute_기믹_1 NpcImmuneBreakerAttribute = "기믹-1"
	NpcImmuneBreakerAttribute_기믹_2 NpcImmuneBreakerAttribute = "기믹-2"
	NpcImmuneBreakerAttribute_기믹_3 NpcImmuneBreakerAttribute = "기믹-3"
	NpcImmuneBreakerAttribute_기믹_4 NpcImmuneBreakerAttribute = "기믹-4"
	NpcImmuneBreakerAttribute_기믹_5 NpcImmuneBreakerAttribute = "기믹-5"
	NpcImmuneBreakerAttribute_던전보스_1 NpcImmuneBreakerAttribute = "던전보스-1"
	NpcImmuneBreakerAttribute_기믹_6 NpcImmuneBreakerAttribute = "기믹-6"
	NpcImmuneBreakerAttribute_기믹_7 NpcImmuneBreakerAttribute = "기믹-7"
	NpcImmuneBreakerAttribute_기믹_8 NpcImmuneBreakerAttribute = "기믹-8"
	NpcImmuneBreakerAttribute_기믹_9 NpcImmuneBreakerAttribute = "기믹-9"
	NpcImmuneBreakerAttribute_기믹_10 NpcImmuneBreakerAttribute = "기믹-10"
	NpcImmuneBreakerAttribute_중첩불가3 NpcImmuneBreakerAttribute = "중첩불가3"
)

func (t *NpcImmuneBreakerAttribute) UnmarshalText(text []byte) error {
	*t = NpcImmuneBreakerAttribute(string(text))
	return nil
}


// NpcProduction 枚举类型定义
type NpcProduction string

const (
	NpcProduction_NONE NpcProduction = "none"
	NpcProduction_PRODUCTION_TYPE_1 NpcProduction = "production-type-1"
	NpcProduction_PRODUCTION_TYPE_2 NpcProduction = "production-type-2"
	NpcProduction_PRODUCTION_TYPE_3 NpcProduction = "production-type-3"
	NpcProduction_PRODUCTION_TYPE_4 NpcProduction = "production-type-4"
	NpcProduction_PRODUCTION_TYPE_5 NpcProduction = "production-type-5"
	NpcProduction_PRODUCTION_TYPE_6 NpcProduction = "production-type-6"
	NpcProduction_PRODUCTION_TYPE_7 NpcProduction = "production-type-7"
	NpcProduction_GATHERING_TYPE_1 NpcProduction = "gathering-type-1"
	NpcProduction_GATHERING_TYPE_2 NpcProduction = "gathering-type-2"
	NpcProduction_GATHERING_TYPE_3 NpcProduction = "gathering-type-3"
	NpcProduction_GATHERING_TYPE_4 NpcProduction = "gathering-type-4"
	NpcProduction_GATHERING_TYPE_5 NpcProduction = "gathering-type-5"
	NpcProduction_GATHERING_TYPE_6 NpcProduction = "gathering-type-6"
	NpcProduction_GATHERING_TYPE_7 NpcProduction = "gathering-type-7"
)

func (t *NpcProduction) UnmarshalText(text []byte) error {
	*t = NpcProduction(string(text))
	return nil
}


// NpcForwardingTypes 枚举类型定义
type NpcForwardingTypes string

const (
	NpcForwardingTypes_PROGRESS_MISSION NpcForwardingTypes = "progress-mission"
	NpcForwardingTypes_ACQUIRE_QUEST NpcForwardingTypes = "acquire-quest"
	NpcForwardingTypes_SKILL_TARGET NpcForwardingTypes = "skill-target"
	NpcForwardingTypes_MISSION_STEP_ROLLBACK NpcForwardingTypes = "mission-step-rollback"
)

func (t *NpcForwardingTypes) UnmarshalText(text []byte) error {
	*t = NpcForwardingTypes(string(text))
	return nil
}


// NpcLootForwardingTypes 枚举类型定义
type NpcLootForwardingTypes string

const (
	NpcLootForwardingTypes_PROGRESS_MISSION NpcLootForwardingTypes = "progress-mission"
	NpcLootForwardingTypes_ACQUIRE_QUEST NpcLootForwardingTypes = "acquire-quest"
	NpcLootForwardingTypes_SKILL_TARGET NpcLootForwardingTypes = "skill-target"
	NpcLootForwardingTypes_MISSION_STEP_ROLLBACK NpcLootForwardingTypes = "mission-step-rollback"
)

func (t *NpcLootForwardingTypes) UnmarshalText(text []byte) error {
	*t = NpcLootForwardingTypes(string(text))
	return nil
}


// NpcFinishBlowForwardingTypes 枚举类型定义
type NpcFinishBlowForwardingTypes string

const (
	NpcFinishBlowForwardingTypes_PROGRESS_MISSION NpcFinishBlowForwardingTypes = "progress-mission"
	NpcFinishBlowForwardingTypes_ACQUIRE_QUEST NpcFinishBlowForwardingTypes = "acquire-quest"
	NpcFinishBlowForwardingTypes_SKILL_TARGET NpcFinishBlowForwardingTypes = "skill-target"
	NpcFinishBlowForwardingTypes_MISSION_STEP_ROLLBACK NpcFinishBlowForwardingTypes = "mission-step-rollback"
)

func (t *NpcFinishBlowForwardingTypes) UnmarshalText(text []byte) error {
	*t = NpcFinishBlowForwardingTypes(string(text))
	return nil
}


// NpcGrade2 枚举类型定义
type NpcGrade2 string

const (
	NpcGrade2_NONE NpcGrade2 = "none"
	NpcGrade2_BOSS NpcGrade2 = "boss"
	NpcGrade2_CHAMPION NpcGrade2 = "champion"
	NpcGrade2_NORMAL NpcGrade2 = "normal"
	NpcGrade2_FOLLOWER NpcGrade2 = "follower"
	NpcGrade2_TOOL NpcGrade2 = "tool"
	NpcGrade2_WEAKEST NpcGrade2 = "weakest"
	NpcGrade2_WEAK NpcGrade2 = "weak"
	NpcGrade2_REGULAR NpcGrade2 = "regular"
	NpcGrade2_STRONG NpcGrade2 = "strong"
)

func (t *NpcGrade2) UnmarshalText(text []byte) error {
	*t = NpcGrade2(string(text))
	return nil
}


// NpcBossUiType 枚举类型定义
type NpcBossUiType string

const (
	NpcBossUiType_TARGET NpcBossUiType = "target"
	NpcBossUiType_LIST NpcBossUiType = "list"
)

func (t *NpcBossUiType) UnmarshalText(text []byte) error {
	*t = NpcBossUiType(string(text))
	return nil
}


// NpcBossSlot 枚举类型定义
type NpcBossSlot string

const (
	NpcBossSlot_NONE NpcBossSlot = "none"
	NpcBossSlot_BOSS1 NpcBossSlot = "boss1"
	NpcBossSlot_BOSS2 NpcBossSlot = "boss2"
	NpcBossSlot_BOSS3 NpcBossSlot = "boss3"
	NpcBossSlot_BOSS4 NpcBossSlot = "boss4"
)

func (t *NpcBossSlot) UnmarshalText(text []byte) error {
	*t = NpcBossSlot(string(text))
	return nil
}


// NpcMoveType 枚举类型定义
type NpcMoveType string

const (
	NpcMoveType_NONE NpcMoveType = "none"
	NpcMoveType_STATIC NpcMoveType = "static"
	NpcMoveType_GROUND NpcMoveType = "ground"
	NpcMoveType_FLOAT NpcMoveType = "float"
)

func (t *NpcMoveType) UnmarshalText(text []byte) error {
	*t = NpcMoveType(string(text))
	return nil
}


// NpcSizeType 枚举类型定义
type NpcSizeType string

const (
	NpcSizeType_NONE NpcSizeType = "none"
	NpcSizeType_SMALL NpcSizeType = "small"
	NpcSizeType_REGULAR NpcSizeType = "regular"
	NpcSizeType_HUGE NpcSizeType = "huge"
)

func (t *NpcSizeType) UnmarshalText(text []byte) error {
	*t = NpcSizeType(string(text))
	return nil
}


// NpcRoleType 枚举类型定义
type NpcRoleType string

const (
	NpcRoleType_NONE NpcRoleType = "none"
	NpcRoleType_KEEPER_INN NpcRoleType = "keeper-inn"
	NpcRoleType_SHOP_GROCERY NpcRoleType = "shop-grocery"
	NpcRoleType_SHOP_WEAPON NpcRoleType = "shop-weapon"
	NpcRoleType_SHOP_CLOTH NpcRoleType = "shop-cloth"
	NpcRoleType_SHOP_ACC NpcRoleType = "shop-acc"
	NpcRoleType_SHOP_BY_ITEM NpcRoleType = "shop-by-item"
	NpcRoleType_SHOP_ACHIEVEMENT NpcRoleType = "shop-achievement"
	NpcRoleType_KEEPER_WARP NpcRoleType = "keeper-warp"
	NpcRoleType_GUARDIAN NpcRoleType = "guardian"
	NpcRoleType_DISTRIBUTION NpcRoleType = "distribution"
	NpcRoleType_GATHER_DIGGER NpcRoleType = "gather-digger"
	NpcRoleType_GATHER_FARMER NpcRoleType = "gather-farmer"
	NpcRoleType_GATHER_FISHERMAN NpcRoleType = "gather-fisherman"
	NpcRoleType_GATHER_HUNTER NpcRoleType = "gather-hunter"
	NpcRoleType_GATHER_MINER NpcRoleType = "gather-miner"
	NpcRoleType_GATHER_GEMCOLLETOR NpcRoleType = "gather-gemcolletor"
	NpcRoleType_GATHER_LUMBERJACK NpcRoleType = "gather-lumberjack"
	NpcRoleType_PRODUCE_BLACKSMITH NpcRoleType = "produce-blacksmith"
	NpcRoleType_PRODUCE_SHAMAN NpcRoleType = "produce-shaman"
	NpcRoleType_PRODUCE_GEMMAKER NpcRoleType = "produce-gemmaker"
	NpcRoleType_PRODUCE_ACCMAKER NpcRoleType = "produce-accmaker"
	NpcRoleType_PRODUCE_POTIONMAKER NpcRoleType = "produce-potionmaker"
	NpcRoleType_PRODUCE_COOK NpcRoleType = "produce-cook"
	NpcRoleType_PRODUCE_CHINAMAKER NpcRoleType = "produce-chinamaker"
	NpcRoleType_COINSHOP NpcRoleType = "coinshop"
	NpcRoleType_FACTIONSHOP NpcRoleType = "factionshop"
	NpcRoleType_FACTION_EXCHANGE NpcRoleType = "faction-exchange"
	NpcRoleType_BROKER NpcRoleType = "broker"
	NpcRoleType_SHOP_FOOD NpcRoleType = "shop-food"
	NpcRoleType_SHOP_BEAUTY NpcRoleType = "shop-beauty"
	NpcRoleType_DEPOT NpcRoleType = "depot"
	NpcRoleType_EVENT NpcRoleType = "event"
	NpcRoleType_RANDOMOPTION_RESET NpcRoleType = "randomoption-reset"
)

func (t *NpcRoleType) UnmarshalText(text []byte) error {
	*t = NpcRoleType(string(text))
	return nil
}


// NpcRaceType 枚举类型定义
type NpcRaceType string

const (
	NpcRaceType_ETC NpcRaceType = "etc"
	NpcRaceType_JIN NpcRaceType = "jin"
	NpcRaceType_KUN NpcRaceType = "kun"
	NpcRaceType_GON NpcRaceType = "gon"
	NpcRaceType_LYN NpcRaceType = "lyn"
)

func (t *NpcRaceType) UnmarshalText(text []byte) error {
	*t = NpcRaceType(string(text))
	return nil
}


// NpcRaceType2 枚举类型定义
type NpcRaceType2 string

const (
	NpcRaceType2_NONE NpcRaceType2 = "none"
	NpcRaceType2_RACE1 NpcRaceType2 = "race1"
	NpcRaceType2_RACE2 NpcRaceType2 = "race2"
	NpcRaceType2_RACE3 NpcRaceType2 = "race3"
	NpcRaceType2_RACE4 NpcRaceType2 = "race4"
	NpcRaceType2_RACE5 NpcRaceType2 = "race5"
	NpcRaceType2_RACE6 NpcRaceType2 = "race6"
	NpcRaceType2_RACE7 NpcRaceType2 = "race7"
)

func (t *NpcRaceType2) UnmarshalText(text []byte) error {
	*t = NpcRaceType2(string(text))
	return nil
}


// NpcAttributeType 枚举类型定义
type NpcAttributeType string

const (
	NpcAttributeType_NONE NpcAttributeType = "none"
	NpcAttributeType_ATTRIBUTE1 NpcAttributeType = "attribute1"
	NpcAttributeType_ATTRIBUTE2 NpcAttributeType = "attribute2"
	NpcAttributeType_ATTRIBUTE3 NpcAttributeType = "attribute3"
	NpcAttributeType_ATTRIBUTE4 NpcAttributeType = "attribute4"
	NpcAttributeType_ATTRIBUTE5 NpcAttributeType = "attribute5"
	NpcAttributeType_ATTRIBUTE6 NpcAttributeType = "attribute6"
	NpcAttributeType_ATTRIBUTE7 NpcAttributeType = "attribute7"
	NpcAttributeType_ATTRIBUTE8 NpcAttributeType = "attribute8"
	NpcAttributeType_ATTRIBUTE9 NpcAttributeType = "attribute9"
	NpcAttributeType_ATTRIBUTE10 NpcAttributeType = "attribute10"
	NpcAttributeType_ATTRIBUTE11 NpcAttributeType = "attribute11"
	NpcAttributeType_ATTRIBUTE12 NpcAttributeType = "attribute12"
)

func (t *NpcAttributeType) UnmarshalText(text []byte) error {
	*t = NpcAttributeType(string(text))
	return nil
}


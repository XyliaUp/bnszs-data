package game

import (
	"bnszs-data/models"
)

// Questreward 模型
type Questreward struct {
	models.Record
	Id                                int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                         QuestrewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	QuestFirstProgress                QuestrewardQuestFirstProgress `bns:"quest-first-progress;max:0;default:none" json:"quest-first-progress" xml:"quest-first-progress,attr"`
	QuestCompletionCount              int8 `bns:"quest-completion-count;max:100;default:0" json:"quest-completion-count" xml:"quest-completion-count,attr"`
	QuestCompletionCountOp            QuestrewardQuestCompletionCountOp `bns:"quest-completion-count-op;max:0;default:eq" json:"quest-completion-count-op" xml:"quest-completion-count-op,attr"`
	BasicMoney                        int32 `bns:"basic-money;min:-2147483647;default:0" json:"basic-money" xml:"basic-money,attr"`
	BasicExp                          int32 `bns:"basic-exp;min:-2147483647;default:0" json:"basic-exp" xml:"basic-exp,attr"`
	BasicAccountExp                   int32 `bns:"basic-account-exp;min:-2147483647;default:0" json:"basic-account-exp" xml:"basic-account-exp,attr"`
	BasicMasteryLevel                 int8 `bns:"basic-mastery-level;max:127;default:0" json:"basic-mastery-level" xml:"basic-mastery-level,attr"`
	BasicProductionExp                int16 `bns:"basic-production-exp;max:32767;default:0" json:"basic-production-exp" xml:"basic-production-exp,attr"`
	BasicFactionReputation            int16 `bns:"basic-faction-reputation;max:32767;default:0" json:"basic-faction-reputation" xml:"basic-faction-reputation,attr"`
	BasicGuildReputation              int16 `bns:"basic-guild-reputation;max:32767;default:0" json:"basic-guild-reputation" xml:"basic-guild-reputation,attr"`
	BasicDuelPoint                    int32 `bns:"basic-duel-point;default:0" json:"basic-duel-point" xml:"basic-duel-point,attr"`
	BasicPartyBattlePoint             int32 `bns:"basic-party-battle-point;default:0" json:"basic-party-battle-point" xml:"basic-party-battle-point,attr"`
	BasicFieldPlayPoint               int32 `bns:"basic-field-play-point;default:0" json:"basic-field-play-point" xml:"basic-field-play-point,attr"`
	FixedSkill3                       []string `bns:"fixed-skill3;repeat:4;max:0" json:"fixed-skill3" xml:"fixed-skill3,attr"`
	FixedCommonSlot                   []string `bns:"fixed-common-slot;repeat:4;max:0" json:"fixed-common-slot" xml:"fixed-common-slot,attr"`
	FixedCommonItemCount              []int8 `bns:"fixed-common-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-common-item-count" xml:"fixed-common-item-count,attr"`
	FixedCommonSkillVarIdx            []int8 `bns:"fixed-common-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-common-skill-var-idx" xml:"fixed-common-skill-var-idx,attr"`
	OptionalCommonSlot                []string `bns:"optional-common-slot;repeat:4;max:0" json:"optional-common-slot" xml:"optional-common-slot,attr"`
	OptionalCommonItemCount           []int8 `bns:"optional-common-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-common-item-count" xml:"optional-common-item-count,attr"`
	Fixed1Faction                     string `bns:"fixed-1-faction;max:0" json:"fixed-1-faction" xml:"fixed-1-faction,attr"`
	Fixed1Job                         models.JobSeq `bns:"fixed-1-job;repeat:16;max:0;default:job-none" json:"fixed-1-job" xml:"fixed-1-job,attr"`
	Fixed1Sex                         models.SexSeq `bns:"fixed-1-sex;repeat:4;max:0;default:sex-none" json:"fixed-1-sex" xml:"fixed-1-sex,attr"`
	Fixed1Race                        models.RaceSeq `bns:"fixed-1-race;repeat:4;max:0;default:race-none" json:"fixed-1-race" xml:"fixed-1-race,attr"`
	Fixed1DifficultyType              QuestrewardFixed1DifficultyType `bns:"fixed-1-difficulty-type;max:0;default:none" json:"fixed-1-difficulty-type" xml:"fixed-1-difficulty-type,attr"`
	Fixed1Slot                        []string `bns:"fixed-1-slot;repeat:4;max:0" json:"fixed-1-slot" xml:"fixed-1-slot,attr"`
	Fixed1ItemCount                   []int8 `bns:"fixed-1-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-1-item-count" xml:"fixed-1-item-count,attr"`
	Fixed1SkillVarIdx                 []int8 `bns:"fixed-1-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-1-skill-var-idx" xml:"fixed-1-skill-var-idx,attr"`
	Fixed2Faction                     string `bns:"fixed-2-faction;max:0" json:"fixed-2-faction" xml:"fixed-2-faction,attr"`
	Fixed2Job                         models.JobSeq `bns:"fixed-2-job;repeat:16;max:0;default:job-none" json:"fixed-2-job" xml:"fixed-2-job,attr"`
	Fixed2Sex                         models.SexSeq `bns:"fixed-2-sex;repeat:4;max:0;default:sex-none" json:"fixed-2-sex" xml:"fixed-2-sex,attr"`
	Fixed2Race                        models.RaceSeq `bns:"fixed-2-race;repeat:4;max:0;default:race-none" json:"fixed-2-race" xml:"fixed-2-race,attr"`
	Fixed2DifficultyType              QuestrewardFixed2DifficultyType `bns:"fixed-2-difficulty-type;max:0;default:none" json:"fixed-2-difficulty-type" xml:"fixed-2-difficulty-type,attr"`
	Fixed2Slot                        []string `bns:"fixed-2-slot;repeat:4;max:0" json:"fixed-2-slot" xml:"fixed-2-slot,attr"`
	Fixed2ItemCount                   []int8 `bns:"fixed-2-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-2-item-count" xml:"fixed-2-item-count,attr"`
	Fixed2SkillVarIdx                 []int8 `bns:"fixed-2-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-2-skill-var-idx" xml:"fixed-2-skill-var-idx,attr"`
	Fixed3Faction                     string `bns:"fixed-3-faction;max:0" json:"fixed-3-faction" xml:"fixed-3-faction,attr"`
	Fixed3Job                         models.JobSeq `bns:"fixed-3-job;repeat:16;max:0;default:job-none" json:"fixed-3-job" xml:"fixed-3-job,attr"`
	Fixed3Sex                         models.SexSeq `bns:"fixed-3-sex;repeat:4;max:0;default:sex-none" json:"fixed-3-sex" xml:"fixed-3-sex,attr"`
	Fixed3Race                        models.RaceSeq `bns:"fixed-3-race;repeat:4;max:0;default:race-none" json:"fixed-3-race" xml:"fixed-3-race,attr"`
	Fixed3DifficultyType              QuestrewardFixed3DifficultyType `bns:"fixed-3-difficulty-type;max:0;default:none" json:"fixed-3-difficulty-type" xml:"fixed-3-difficulty-type,attr"`
	Fixed3Slot                        []string `bns:"fixed-3-slot;repeat:4;max:0" json:"fixed-3-slot" xml:"fixed-3-slot,attr"`
	Fixed3ItemCount                   []int8 `bns:"fixed-3-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-3-item-count" xml:"fixed-3-item-count,attr"`
	Fixed3SkillVarIdx                 []int8 `bns:"fixed-3-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-3-skill-var-idx" xml:"fixed-3-skill-var-idx,attr"`
	Fixed4Faction                     string `bns:"fixed-4-faction;max:0" json:"fixed-4-faction" xml:"fixed-4-faction,attr"`
	Fixed4Job                         models.JobSeq `bns:"fixed-4-job;repeat:16;max:0;default:job-none" json:"fixed-4-job" xml:"fixed-4-job,attr"`
	Fixed4Sex                         models.SexSeq `bns:"fixed-4-sex;repeat:4;max:0;default:sex-none" json:"fixed-4-sex" xml:"fixed-4-sex,attr"`
	Fixed4Race                        models.RaceSeq `bns:"fixed-4-race;repeat:4;max:0;default:race-none" json:"fixed-4-race" xml:"fixed-4-race,attr"`
	Fixed4DifficultyType              QuestrewardFixed4DifficultyType `bns:"fixed-4-difficulty-type;max:0;default:none" json:"fixed-4-difficulty-type" xml:"fixed-4-difficulty-type,attr"`
	Fixed4Slot                        []string `bns:"fixed-4-slot;repeat:4;max:0" json:"fixed-4-slot" xml:"fixed-4-slot,attr"`
	Fixed4ItemCount                   []int8 `bns:"fixed-4-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-4-item-count" xml:"fixed-4-item-count,attr"`
	Fixed4SkillVarIdx                 []int8 `bns:"fixed-4-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-4-skill-var-idx" xml:"fixed-4-skill-var-idx,attr"`
	Fixed5Faction                     string `bns:"fixed-5-faction;max:0" json:"fixed-5-faction" xml:"fixed-5-faction,attr"`
	Fixed5Job                         models.JobSeq `bns:"fixed-5-job;repeat:16;max:0;default:job-none" json:"fixed-5-job" xml:"fixed-5-job,attr"`
	Fixed5Sex                         models.SexSeq `bns:"fixed-5-sex;repeat:4;max:0;default:sex-none" json:"fixed-5-sex" xml:"fixed-5-sex,attr"`
	Fixed5Race                        models.RaceSeq `bns:"fixed-5-race;repeat:4;max:0;default:race-none" json:"fixed-5-race" xml:"fixed-5-race,attr"`
	Fixed5DifficultyType              QuestrewardFixed5DifficultyType `bns:"fixed-5-difficulty-type;max:0;default:none" json:"fixed-5-difficulty-type" xml:"fixed-5-difficulty-type,attr"`
	Fixed5Slot                        []string `bns:"fixed-5-slot;repeat:4;max:0" json:"fixed-5-slot" xml:"fixed-5-slot,attr"`
	Fixed5ItemCount                   []int8 `bns:"fixed-5-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-5-item-count" xml:"fixed-5-item-count,attr"`
	Fixed5SkillVarIdx                 []int8 `bns:"fixed-5-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-5-skill-var-idx" xml:"fixed-5-skill-var-idx,attr"`
	Fixed6Faction                     string `bns:"fixed-6-faction;max:0" json:"fixed-6-faction" xml:"fixed-6-faction,attr"`
	Fixed6Job                         models.JobSeq `bns:"fixed-6-job;repeat:16;max:0;default:job-none" json:"fixed-6-job" xml:"fixed-6-job,attr"`
	Fixed6Sex                         models.SexSeq `bns:"fixed-6-sex;repeat:4;max:0;default:sex-none" json:"fixed-6-sex" xml:"fixed-6-sex,attr"`
	Fixed6Race                        models.RaceSeq `bns:"fixed-6-race;repeat:4;max:0;default:race-none" json:"fixed-6-race" xml:"fixed-6-race,attr"`
	Fixed6DifficultyType              QuestrewardFixed6DifficultyType `bns:"fixed-6-difficulty-type;max:0;default:none" json:"fixed-6-difficulty-type" xml:"fixed-6-difficulty-type,attr"`
	Fixed6Slot                        []string `bns:"fixed-6-slot;repeat:4;max:0" json:"fixed-6-slot" xml:"fixed-6-slot,attr"`
	Fixed6ItemCount                   []int8 `bns:"fixed-6-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-6-item-count" xml:"fixed-6-item-count,attr"`
	Fixed6SkillVarIdx                 []int8 `bns:"fixed-6-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-6-skill-var-idx" xml:"fixed-6-skill-var-idx,attr"`
	Fixed7Faction                     string `bns:"fixed-7-faction;max:0" json:"fixed-7-faction" xml:"fixed-7-faction,attr"`
	Fixed7Job                         models.JobSeq `bns:"fixed-7-job;repeat:16;max:0;default:job-none" json:"fixed-7-job" xml:"fixed-7-job,attr"`
	Fixed7Sex                         models.SexSeq `bns:"fixed-7-sex;repeat:4;max:0;default:sex-none" json:"fixed-7-sex" xml:"fixed-7-sex,attr"`
	Fixed7Race                        models.RaceSeq `bns:"fixed-7-race;repeat:4;max:0;default:race-none" json:"fixed-7-race" xml:"fixed-7-race,attr"`
	Fixed7DifficultyType              QuestrewardFixed7DifficultyType `bns:"fixed-7-difficulty-type;max:0;default:none" json:"fixed-7-difficulty-type" xml:"fixed-7-difficulty-type,attr"`
	Fixed7Slot                        []string `bns:"fixed-7-slot;repeat:4;max:0" json:"fixed-7-slot" xml:"fixed-7-slot,attr"`
	Fixed7ItemCount                   []int8 `bns:"fixed-7-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-7-item-count" xml:"fixed-7-item-count,attr"`
	Fixed7SkillVarIdx                 []int8 `bns:"fixed-7-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-7-skill-var-idx" xml:"fixed-7-skill-var-idx,attr"`
	Fixed8Faction                     string `bns:"fixed-8-faction;max:0" json:"fixed-8-faction" xml:"fixed-8-faction,attr"`
	Fixed8Job                         models.JobSeq `bns:"fixed-8-job;repeat:16;max:0;default:job-none" json:"fixed-8-job" xml:"fixed-8-job,attr"`
	Fixed8Sex                         models.SexSeq `bns:"fixed-8-sex;repeat:4;max:0;default:sex-none" json:"fixed-8-sex" xml:"fixed-8-sex,attr"`
	Fixed8Race                        models.RaceSeq `bns:"fixed-8-race;repeat:4;max:0;default:race-none" json:"fixed-8-race" xml:"fixed-8-race,attr"`
	Fixed8DifficultyType              QuestrewardFixed8DifficultyType `bns:"fixed-8-difficulty-type;max:0;default:none" json:"fixed-8-difficulty-type" xml:"fixed-8-difficulty-type,attr"`
	Fixed8Slot                        []string `bns:"fixed-8-slot;repeat:4;max:0" json:"fixed-8-slot" xml:"fixed-8-slot,attr"`
	Fixed8ItemCount                   []int8 `bns:"fixed-8-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-8-item-count" xml:"fixed-8-item-count,attr"`
	Fixed8SkillVarIdx                 []int8 `bns:"fixed-8-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-8-skill-var-idx" xml:"fixed-8-skill-var-idx,attr"`
	Fixed9Faction                     string `bns:"fixed-9-faction;max:0" json:"fixed-9-faction" xml:"fixed-9-faction,attr"`
	Fixed9Job                         models.JobSeq `bns:"fixed-9-job;repeat:16;max:0;default:job-none" json:"fixed-9-job" xml:"fixed-9-job,attr"`
	Fixed9Sex                         models.SexSeq `bns:"fixed-9-sex;repeat:4;max:0;default:sex-none" json:"fixed-9-sex" xml:"fixed-9-sex,attr"`
	Fixed9Race                        models.RaceSeq `bns:"fixed-9-race;repeat:4;max:0;default:race-none" json:"fixed-9-race" xml:"fixed-9-race,attr"`
	Fixed9DifficultyType              QuestrewardFixed9DifficultyType `bns:"fixed-9-difficulty-type;max:0;default:none" json:"fixed-9-difficulty-type" xml:"fixed-9-difficulty-type,attr"`
	Fixed9Slot                        []string `bns:"fixed-9-slot;repeat:4;max:0" json:"fixed-9-slot" xml:"fixed-9-slot,attr"`
	Fixed9ItemCount                   []int8 `bns:"fixed-9-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-9-item-count" xml:"fixed-9-item-count,attr"`
	Fixed9SkillVarIdx                 []int8 `bns:"fixed-9-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-9-skill-var-idx" xml:"fixed-9-skill-var-idx,attr"`
	Fixed10Faction                    string `bns:"fixed-10-faction;max:0" json:"fixed-10-faction" xml:"fixed-10-faction,attr"`
	Fixed10Job                        models.JobSeq `bns:"fixed-10-job;repeat:16;max:0;default:job-none" json:"fixed-10-job" xml:"fixed-10-job,attr"`
	Fixed10Sex                        models.SexSeq `bns:"fixed-10-sex;repeat:4;max:0;default:sex-none" json:"fixed-10-sex" xml:"fixed-10-sex,attr"`
	Fixed10Race                       models.RaceSeq `bns:"fixed-10-race;repeat:4;max:0;default:race-none" json:"fixed-10-race" xml:"fixed-10-race,attr"`
	Fixed10DifficultyType             QuestrewardFixed10DifficultyType `bns:"fixed-10-difficulty-type;max:0;default:none" json:"fixed-10-difficulty-type" xml:"fixed-10-difficulty-type,attr"`
	Fixed10Slot                       []string `bns:"fixed-10-slot;repeat:4;max:0" json:"fixed-10-slot" xml:"fixed-10-slot,attr"`
	Fixed10ItemCount                  []int8 `bns:"fixed-10-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-10-item-count" xml:"fixed-10-item-count,attr"`
	Fixed10SkillVarIdx                []int8 `bns:"fixed-10-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-10-skill-var-idx" xml:"fixed-10-skill-var-idx,attr"`
	Fixed11Faction                    string `bns:"fixed-11-faction;max:0" json:"fixed-11-faction" xml:"fixed-11-faction,attr"`
	Fixed11Job                        models.JobSeq `bns:"fixed-11-job;repeat:16;max:0;default:job-none" json:"fixed-11-job" xml:"fixed-11-job,attr"`
	Fixed11Sex                        models.SexSeq `bns:"fixed-11-sex;repeat:4;max:0;default:sex-none" json:"fixed-11-sex" xml:"fixed-11-sex,attr"`
	Fixed11Race                       models.RaceSeq `bns:"fixed-11-race;repeat:4;max:0;default:race-none" json:"fixed-11-race" xml:"fixed-11-race,attr"`
	Fixed11DifficultyType             QuestrewardFixed11DifficultyType `bns:"fixed-11-difficulty-type;max:0;default:none" json:"fixed-11-difficulty-type" xml:"fixed-11-difficulty-type,attr"`
	Fixed11Slot                       []string `bns:"fixed-11-slot;repeat:4;max:0" json:"fixed-11-slot" xml:"fixed-11-slot,attr"`
	Fixed11ItemCount                  []int8 `bns:"fixed-11-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-11-item-count" xml:"fixed-11-item-count,attr"`
	Fixed11SkillVarIdx                []int8 `bns:"fixed-11-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-11-skill-var-idx" xml:"fixed-11-skill-var-idx,attr"`
	Fixed12Faction                    string `bns:"fixed-12-faction;max:0" json:"fixed-12-faction" xml:"fixed-12-faction,attr"`
	Fixed12Job                        models.JobSeq `bns:"fixed-12-job;repeat:16;max:0;default:job-none" json:"fixed-12-job" xml:"fixed-12-job,attr"`
	Fixed12Sex                        models.SexSeq `bns:"fixed-12-sex;repeat:4;max:0;default:sex-none" json:"fixed-12-sex" xml:"fixed-12-sex,attr"`
	Fixed12Race                       models.RaceSeq `bns:"fixed-12-race;repeat:4;max:0;default:race-none" json:"fixed-12-race" xml:"fixed-12-race,attr"`
	Fixed12DifficultyType             QuestrewardFixed12DifficultyType `bns:"fixed-12-difficulty-type;max:0;default:none" json:"fixed-12-difficulty-type" xml:"fixed-12-difficulty-type,attr"`
	Fixed12Slot                       []string `bns:"fixed-12-slot;repeat:4;max:0" json:"fixed-12-slot" xml:"fixed-12-slot,attr"`
	Fixed12ItemCount                  []int8 `bns:"fixed-12-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-12-item-count" xml:"fixed-12-item-count,attr"`
	Fixed12SkillVarIdx                []int8 `bns:"fixed-12-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-12-skill-var-idx" xml:"fixed-12-skill-var-idx,attr"`
	Fixed13Faction                    string `bns:"fixed-13-faction;max:0" json:"fixed-13-faction" xml:"fixed-13-faction,attr"`
	Fixed13Job                        models.JobSeq `bns:"fixed-13-job;repeat:16;max:0;default:job-none" json:"fixed-13-job" xml:"fixed-13-job,attr"`
	Fixed13Sex                        models.SexSeq `bns:"fixed-13-sex;repeat:4;max:0;default:sex-none" json:"fixed-13-sex" xml:"fixed-13-sex,attr"`
	Fixed13Race                       models.RaceSeq `bns:"fixed-13-race;repeat:4;max:0;default:race-none" json:"fixed-13-race" xml:"fixed-13-race,attr"`
	Fixed13DifficultyType             QuestrewardFixed13DifficultyType `bns:"fixed-13-difficulty-type;max:0;default:none" json:"fixed-13-difficulty-type" xml:"fixed-13-difficulty-type,attr"`
	Fixed13Slot                       []string `bns:"fixed-13-slot;repeat:4;max:0" json:"fixed-13-slot" xml:"fixed-13-slot,attr"`
	Fixed13ItemCount                  []int8 `bns:"fixed-13-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-13-item-count" xml:"fixed-13-item-count,attr"`
	Fixed13SkillVarIdx                []int8 `bns:"fixed-13-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-13-skill-var-idx" xml:"fixed-13-skill-var-idx,attr"`
	Fixed14Faction                    string `bns:"fixed-14-faction;max:0" json:"fixed-14-faction" xml:"fixed-14-faction,attr"`
	Fixed14Job                        models.JobSeq `bns:"fixed-14-job;repeat:16;max:0;default:job-none" json:"fixed-14-job" xml:"fixed-14-job,attr"`
	Fixed14Sex                        models.SexSeq `bns:"fixed-14-sex;repeat:4;max:0;default:sex-none" json:"fixed-14-sex" xml:"fixed-14-sex,attr"`
	Fixed14Race                       models.RaceSeq `bns:"fixed-14-race;repeat:4;max:0;default:race-none" json:"fixed-14-race" xml:"fixed-14-race,attr"`
	Fixed14DifficultyType             QuestrewardFixed14DifficultyType `bns:"fixed-14-difficulty-type;max:0;default:none" json:"fixed-14-difficulty-type" xml:"fixed-14-difficulty-type,attr"`
	Fixed14Slot                       []string `bns:"fixed-14-slot;repeat:4;max:0" json:"fixed-14-slot" xml:"fixed-14-slot,attr"`
	Fixed14ItemCount                  []int8 `bns:"fixed-14-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-14-item-count" xml:"fixed-14-item-count,attr"`
	Fixed14SkillVarIdx                []int8 `bns:"fixed-14-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-14-skill-var-idx" xml:"fixed-14-skill-var-idx,attr"`
	Fixed15Faction                    string `bns:"fixed-15-faction;max:0" json:"fixed-15-faction" xml:"fixed-15-faction,attr"`
	Fixed15Job                        models.JobSeq `bns:"fixed-15-job;repeat:16;max:0;default:job-none" json:"fixed-15-job" xml:"fixed-15-job,attr"`
	Fixed15Sex                        models.SexSeq `bns:"fixed-15-sex;repeat:4;max:0;default:sex-none" json:"fixed-15-sex" xml:"fixed-15-sex,attr"`
	Fixed15Race                       models.RaceSeq `bns:"fixed-15-race;repeat:4;max:0;default:race-none" json:"fixed-15-race" xml:"fixed-15-race,attr"`
	Fixed15DifficultyType             QuestrewardFixed15DifficultyType `bns:"fixed-15-difficulty-type;max:0;default:none" json:"fixed-15-difficulty-type" xml:"fixed-15-difficulty-type,attr"`
	Fixed15Slot                       []string `bns:"fixed-15-slot;repeat:4;max:0" json:"fixed-15-slot" xml:"fixed-15-slot,attr"`
	Fixed15ItemCount                  []int8 `bns:"fixed-15-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-15-item-count" xml:"fixed-15-item-count,attr"`
	Fixed15SkillVarIdx                []int8 `bns:"fixed-15-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-15-skill-var-idx" xml:"fixed-15-skill-var-idx,attr"`
	Fixed16Faction                    string `bns:"fixed-16-faction;max:0" json:"fixed-16-faction" xml:"fixed-16-faction,attr"`
	Fixed16Job                        models.JobSeq `bns:"fixed-16-job;repeat:16;max:0;default:job-none" json:"fixed-16-job" xml:"fixed-16-job,attr"`
	Fixed16Sex                        models.SexSeq `bns:"fixed-16-sex;repeat:4;max:0;default:sex-none" json:"fixed-16-sex" xml:"fixed-16-sex,attr"`
	Fixed16Race                       models.RaceSeq `bns:"fixed-16-race;repeat:4;max:0;default:race-none" json:"fixed-16-race" xml:"fixed-16-race,attr"`
	Fixed16DifficultyType             QuestrewardFixed16DifficultyType `bns:"fixed-16-difficulty-type;max:0;default:none" json:"fixed-16-difficulty-type" xml:"fixed-16-difficulty-type,attr"`
	Fixed16Slot                       []string `bns:"fixed-16-slot;repeat:4;max:0" json:"fixed-16-slot" xml:"fixed-16-slot,attr"`
	Fixed16ItemCount                  []int8 `bns:"fixed-16-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-16-item-count" xml:"fixed-16-item-count,attr"`
	Fixed16SkillVarIdx                []int8 `bns:"fixed-16-skill-var-idx;repeat:4;max:4;default:0" json:"fixed-16-skill-var-idx" xml:"fixed-16-skill-var-idx,attr"`
	Optional1Faction                  string `bns:"optional-1-faction;max:0" json:"optional-1-faction" xml:"optional-1-faction,attr"`
	Optional1Job                      models.JobSeq `bns:"optional-1-job;repeat:16;max:0;default:job-none" json:"optional-1-job" xml:"optional-1-job,attr"`
	Optional1Sex                      models.SexSeq `bns:"optional-1-sex;repeat:4;max:0;default:sex-none" json:"optional-1-sex" xml:"optional-1-sex,attr"`
	Optional1Race                     models.RaceSeq `bns:"optional-1-race;repeat:4;max:0;default:race-none" json:"optional-1-race" xml:"optional-1-race,attr"`
	Optional1DifficultyType           QuestrewardOptional1DifficultyType `bns:"optional-1-difficulty-type;max:0;default:none" json:"optional-1-difficulty-type" xml:"optional-1-difficulty-type,attr"`
	Optional1Slot                     []string `bns:"optional-1-slot;repeat:4;max:0" json:"optional-1-slot" xml:"optional-1-slot,attr"`
	Optional1ItemCount                []int8 `bns:"optional-1-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-1-item-count" xml:"optional-1-item-count,attr"`
	Optional2Faction                  string `bns:"optional-2-faction;max:0" json:"optional-2-faction" xml:"optional-2-faction,attr"`
	Optional2Job                      models.JobSeq `bns:"optional-2-job;repeat:16;max:0;default:job-none" json:"optional-2-job" xml:"optional-2-job,attr"`
	Optional2Sex                      models.SexSeq `bns:"optional-2-sex;repeat:4;max:0;default:sex-none" json:"optional-2-sex" xml:"optional-2-sex,attr"`
	Optional2Race                     models.RaceSeq `bns:"optional-2-race;repeat:4;max:0;default:race-none" json:"optional-2-race" xml:"optional-2-race,attr"`
	Optional2DifficultyType           QuestrewardOptional2DifficultyType `bns:"optional-2-difficulty-type;max:0;default:none" json:"optional-2-difficulty-type" xml:"optional-2-difficulty-type,attr"`
	Optional2Slot                     []string `bns:"optional-2-slot;repeat:4;max:0" json:"optional-2-slot" xml:"optional-2-slot,attr"`
	Optional2ItemCount                []int8 `bns:"optional-2-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-2-item-count" xml:"optional-2-item-count,attr"`
	Optional3Faction                  string `bns:"optional-3-faction;max:0" json:"optional-3-faction" xml:"optional-3-faction,attr"`
	Optional3Job                      models.JobSeq `bns:"optional-3-job;repeat:16;max:0;default:job-none" json:"optional-3-job" xml:"optional-3-job,attr"`
	Optional3Sex                      models.SexSeq `bns:"optional-3-sex;repeat:4;max:0;default:sex-none" json:"optional-3-sex" xml:"optional-3-sex,attr"`
	Optional3Race                     models.RaceSeq `bns:"optional-3-race;repeat:4;max:0;default:race-none" json:"optional-3-race" xml:"optional-3-race,attr"`
	Optional3DifficultyType           QuestrewardOptional3DifficultyType `bns:"optional-3-difficulty-type;max:0;default:none" json:"optional-3-difficulty-type" xml:"optional-3-difficulty-type,attr"`
	Optional3Slot                     []string `bns:"optional-3-slot;repeat:4;max:0" json:"optional-3-slot" xml:"optional-3-slot,attr"`
	Optional3ItemCount                []int8 `bns:"optional-3-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-3-item-count" xml:"optional-3-item-count,attr"`
	Optional4Faction                  string `bns:"optional-4-faction;max:0" json:"optional-4-faction" xml:"optional-4-faction,attr"`
	Optional4Job                      models.JobSeq `bns:"optional-4-job;repeat:16;max:0;default:job-none" json:"optional-4-job" xml:"optional-4-job,attr"`
	Optional4Sex                      models.SexSeq `bns:"optional-4-sex;repeat:4;max:0;default:sex-none" json:"optional-4-sex" xml:"optional-4-sex,attr"`
	Optional4Race                     models.RaceSeq `bns:"optional-4-race;repeat:4;max:0;default:race-none" json:"optional-4-race" xml:"optional-4-race,attr"`
	Optional4DifficultyType           QuestrewardOptional4DifficultyType `bns:"optional-4-difficulty-type;max:0;default:none" json:"optional-4-difficulty-type" xml:"optional-4-difficulty-type,attr"`
	Optional4Slot                     []string `bns:"optional-4-slot;repeat:4;max:0" json:"optional-4-slot" xml:"optional-4-slot,attr"`
	Optional4ItemCount                []int8 `bns:"optional-4-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-4-item-count" xml:"optional-4-item-count,attr"`
	Optional5Faction                  string `bns:"optional-5-faction;max:0" json:"optional-5-faction" xml:"optional-5-faction,attr"`
	Optional5Job                      models.JobSeq `bns:"optional-5-job;repeat:16;max:0;default:job-none" json:"optional-5-job" xml:"optional-5-job,attr"`
	Optional5Sex                      models.SexSeq `bns:"optional-5-sex;repeat:4;max:0;default:sex-none" json:"optional-5-sex" xml:"optional-5-sex,attr"`
	Optional5Race                     models.RaceSeq `bns:"optional-5-race;repeat:4;max:0;default:race-none" json:"optional-5-race" xml:"optional-5-race,attr"`
	Optional5DifficultyType           QuestrewardOptional5DifficultyType `bns:"optional-5-difficulty-type;max:0;default:none" json:"optional-5-difficulty-type" xml:"optional-5-difficulty-type,attr"`
	Optional5Slot                     []string `bns:"optional-5-slot;repeat:4;max:0" json:"optional-5-slot" xml:"optional-5-slot,attr"`
	Optional5ItemCount                []int8 `bns:"optional-5-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-5-item-count" xml:"optional-5-item-count,attr"`
	Optional6Faction                  string `bns:"optional-6-faction;max:0" json:"optional-6-faction" xml:"optional-6-faction,attr"`
	Optional6Job                      models.JobSeq `bns:"optional-6-job;repeat:16;max:0;default:job-none" json:"optional-6-job" xml:"optional-6-job,attr"`
	Optional6Sex                      models.SexSeq `bns:"optional-6-sex;repeat:4;max:0;default:sex-none" json:"optional-6-sex" xml:"optional-6-sex,attr"`
	Optional6Race                     models.RaceSeq `bns:"optional-6-race;repeat:4;max:0;default:race-none" json:"optional-6-race" xml:"optional-6-race,attr"`
	Optional6DifficultyType           QuestrewardOptional6DifficultyType `bns:"optional-6-difficulty-type;max:0;default:none" json:"optional-6-difficulty-type" xml:"optional-6-difficulty-type,attr"`
	Optional6Slot                     []string `bns:"optional-6-slot;repeat:4;max:0" json:"optional-6-slot" xml:"optional-6-slot,attr"`
	Optional6ItemCount                []int8 `bns:"optional-6-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-6-item-count" xml:"optional-6-item-count,attr"`
	Optional7Faction                  string `bns:"optional-7-faction;max:0" json:"optional-7-faction" xml:"optional-7-faction,attr"`
	Optional7Job                      models.JobSeq `bns:"optional-7-job;repeat:16;max:0;default:job-none" json:"optional-7-job" xml:"optional-7-job,attr"`
	Optional7Sex                      models.SexSeq `bns:"optional-7-sex;repeat:4;max:0;default:sex-none" json:"optional-7-sex" xml:"optional-7-sex,attr"`
	Optional7Race                     models.RaceSeq `bns:"optional-7-race;repeat:4;max:0;default:race-none" json:"optional-7-race" xml:"optional-7-race,attr"`
	Optional7DifficultyType           QuestrewardOptional7DifficultyType `bns:"optional-7-difficulty-type;max:0;default:none" json:"optional-7-difficulty-type" xml:"optional-7-difficulty-type,attr"`
	Optional7Slot                     []string `bns:"optional-7-slot;repeat:4;max:0" json:"optional-7-slot" xml:"optional-7-slot,attr"`
	Optional7ItemCount                []int8 `bns:"optional-7-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-7-item-count" xml:"optional-7-item-count,attr"`
	Optional8Faction                  string `bns:"optional-8-faction;max:0" json:"optional-8-faction" xml:"optional-8-faction,attr"`
	Optional8Job                      models.JobSeq `bns:"optional-8-job;repeat:16;max:0;default:job-none" json:"optional-8-job" xml:"optional-8-job,attr"`
	Optional8Sex                      models.SexSeq `bns:"optional-8-sex;repeat:4;max:0;default:sex-none" json:"optional-8-sex" xml:"optional-8-sex,attr"`
	Optional8Race                     models.RaceSeq `bns:"optional-8-race;repeat:4;max:0;default:race-none" json:"optional-8-race" xml:"optional-8-race,attr"`
	Optional8DifficultyType           QuestrewardOptional8DifficultyType `bns:"optional-8-difficulty-type;max:0;default:none" json:"optional-8-difficulty-type" xml:"optional-8-difficulty-type,attr"`
	Optional8Slot                     []string `bns:"optional-8-slot;repeat:4;max:0" json:"optional-8-slot" xml:"optional-8-slot,attr"`
	Optional8ItemCount                []int8 `bns:"optional-8-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-8-item-count" xml:"optional-8-item-count,attr"`
	Optional9Faction                  string `bns:"optional-9-faction;max:0" json:"optional-9-faction" xml:"optional-9-faction,attr"`
	Optional9Job                      models.JobSeq `bns:"optional-9-job;repeat:16;max:0;default:job-none" json:"optional-9-job" xml:"optional-9-job,attr"`
	Optional9Sex                      models.SexSeq `bns:"optional-9-sex;repeat:4;max:0;default:sex-none" json:"optional-9-sex" xml:"optional-9-sex,attr"`
	Optional9Race                     models.RaceSeq `bns:"optional-9-race;repeat:4;max:0;default:race-none" json:"optional-9-race" xml:"optional-9-race,attr"`
	Optional9DifficultyType           QuestrewardOptional9DifficultyType `bns:"optional-9-difficulty-type;max:0;default:none" json:"optional-9-difficulty-type" xml:"optional-9-difficulty-type,attr"`
	Optional9Slot                     []string `bns:"optional-9-slot;repeat:4;max:0" json:"optional-9-slot" xml:"optional-9-slot,attr"`
	Optional9ItemCount                []int8 `bns:"optional-9-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-9-item-count" xml:"optional-9-item-count,attr"`
	Optional10Faction                 string `bns:"optional-10-faction;max:0" json:"optional-10-faction" xml:"optional-10-faction,attr"`
	Optional10Job                     models.JobSeq `bns:"optional-10-job;repeat:16;max:0;default:job-none" json:"optional-10-job" xml:"optional-10-job,attr"`
	Optional10Sex                     models.SexSeq `bns:"optional-10-sex;repeat:4;max:0;default:sex-none" json:"optional-10-sex" xml:"optional-10-sex,attr"`
	Optional10Race                    models.RaceSeq `bns:"optional-10-race;repeat:4;max:0;default:race-none" json:"optional-10-race" xml:"optional-10-race,attr"`
	Optional10DifficultyType          QuestrewardOptional10DifficultyType `bns:"optional-10-difficulty-type;max:0;default:none" json:"optional-10-difficulty-type" xml:"optional-10-difficulty-type,attr"`
	Optional10Slot                    []string `bns:"optional-10-slot;repeat:4;max:0" json:"optional-10-slot" xml:"optional-10-slot,attr"`
	Optional10ItemCount               []int8 `bns:"optional-10-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-10-item-count" xml:"optional-10-item-count,attr"`
	Optional11Faction                 string `bns:"optional-11-faction;max:0" json:"optional-11-faction" xml:"optional-11-faction,attr"`
	Optional11Job                     models.JobSeq `bns:"optional-11-job;repeat:16;max:0;default:job-none" json:"optional-11-job" xml:"optional-11-job,attr"`
	Optional11Sex                     models.SexSeq `bns:"optional-11-sex;repeat:4;max:0;default:sex-none" json:"optional-11-sex" xml:"optional-11-sex,attr"`
	Optional11Race                    models.RaceSeq `bns:"optional-11-race;repeat:4;max:0;default:race-none" json:"optional-11-race" xml:"optional-11-race,attr"`
	Optional11DifficultyType          QuestrewardOptional11DifficultyType `bns:"optional-11-difficulty-type;max:0;default:none" json:"optional-11-difficulty-type" xml:"optional-11-difficulty-type,attr"`
	Optional11Slot                    []string `bns:"optional-11-slot;repeat:4;max:0" json:"optional-11-slot" xml:"optional-11-slot,attr"`
	Optional11ItemCount               []int8 `bns:"optional-11-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-11-item-count" xml:"optional-11-item-count,attr"`
	Optional12Faction                 string `bns:"optional-12-faction;max:0" json:"optional-12-faction" xml:"optional-12-faction,attr"`
	Optional12Job                     models.JobSeq `bns:"optional-12-job;repeat:16;max:0;default:job-none" json:"optional-12-job" xml:"optional-12-job,attr"`
	Optional12Sex                     models.SexSeq `bns:"optional-12-sex;repeat:4;max:0;default:sex-none" json:"optional-12-sex" xml:"optional-12-sex,attr"`
	Optional12Race                    models.RaceSeq `bns:"optional-12-race;repeat:4;max:0;default:race-none" json:"optional-12-race" xml:"optional-12-race,attr"`
	Optional12DifficultyType          QuestrewardOptional12DifficultyType `bns:"optional-12-difficulty-type;max:0;default:none" json:"optional-12-difficulty-type" xml:"optional-12-difficulty-type,attr"`
	Optional12Slot                    []string `bns:"optional-12-slot;repeat:4;max:0" json:"optional-12-slot" xml:"optional-12-slot,attr"`
	Optional12ItemCount               []int8 `bns:"optional-12-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-12-item-count" xml:"optional-12-item-count,attr"`
	Optional13Faction                 string `bns:"optional-13-faction;max:0" json:"optional-13-faction" xml:"optional-13-faction,attr"`
	Optional13Job                     models.JobSeq `bns:"optional-13-job;repeat:16;max:0;default:job-none" json:"optional-13-job" xml:"optional-13-job,attr"`
	Optional13Sex                     models.SexSeq `bns:"optional-13-sex;repeat:4;max:0;default:sex-none" json:"optional-13-sex" xml:"optional-13-sex,attr"`
	Optional13Race                    models.RaceSeq `bns:"optional-13-race;repeat:4;max:0;default:race-none" json:"optional-13-race" xml:"optional-13-race,attr"`
	Optional13DifficultyType          QuestrewardOptional13DifficultyType `bns:"optional-13-difficulty-type;max:0;default:none" json:"optional-13-difficulty-type" xml:"optional-13-difficulty-type,attr"`
	Optional13Slot                    []string `bns:"optional-13-slot;repeat:4;max:0" json:"optional-13-slot" xml:"optional-13-slot,attr"`
	Optional13ItemCount               []int8 `bns:"optional-13-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-13-item-count" xml:"optional-13-item-count,attr"`
	Optional14Faction                 string `bns:"optional-14-faction;max:0" json:"optional-14-faction" xml:"optional-14-faction,attr"`
	Optional14Job                     models.JobSeq `bns:"optional-14-job;repeat:16;max:0;default:job-none" json:"optional-14-job" xml:"optional-14-job,attr"`
	Optional14Sex                     models.SexSeq `bns:"optional-14-sex;repeat:4;max:0;default:sex-none" json:"optional-14-sex" xml:"optional-14-sex,attr"`
	Optional14Race                    models.RaceSeq `bns:"optional-14-race;repeat:4;max:0;default:race-none" json:"optional-14-race" xml:"optional-14-race,attr"`
	Optional14DifficultyType          QuestrewardOptional14DifficultyType `bns:"optional-14-difficulty-type;max:0;default:none" json:"optional-14-difficulty-type" xml:"optional-14-difficulty-type,attr"`
	Optional14Slot                    []string `bns:"optional-14-slot;repeat:4;max:0" json:"optional-14-slot" xml:"optional-14-slot,attr"`
	Optional14ItemCount               []int8 `bns:"optional-14-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-14-item-count" xml:"optional-14-item-count,attr"`
	Optional15Faction                 string `bns:"optional-15-faction;max:0" json:"optional-15-faction" xml:"optional-15-faction,attr"`
	Optional15Job                     models.JobSeq `bns:"optional-15-job;repeat:16;max:0;default:job-none" json:"optional-15-job" xml:"optional-15-job,attr"`
	Optional15Sex                     models.SexSeq `bns:"optional-15-sex;repeat:4;max:0;default:sex-none" json:"optional-15-sex" xml:"optional-15-sex,attr"`
	Optional15Race                    models.RaceSeq `bns:"optional-15-race;repeat:4;max:0;default:race-none" json:"optional-15-race" xml:"optional-15-race,attr"`
	Optional15DifficultyType          QuestrewardOptional15DifficultyType `bns:"optional-15-difficulty-type;max:0;default:none" json:"optional-15-difficulty-type" xml:"optional-15-difficulty-type,attr"`
	Optional15Slot                    []string `bns:"optional-15-slot;repeat:4;max:0" json:"optional-15-slot" xml:"optional-15-slot,attr"`
	Optional15ItemCount               []int8 `bns:"optional-15-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-15-item-count" xml:"optional-15-item-count,attr"`
	Optional16Faction                 string `bns:"optional-16-faction;max:0" json:"optional-16-faction" xml:"optional-16-faction,attr"`
	Optional16Job                     models.JobSeq `bns:"optional-16-job;repeat:16;max:0;default:job-none" json:"optional-16-job" xml:"optional-16-job,attr"`
	Optional16Sex                     models.SexSeq `bns:"optional-16-sex;repeat:4;max:0;default:sex-none" json:"optional-16-sex" xml:"optional-16-sex,attr"`
	Optional16Race                    models.RaceSeq `bns:"optional-16-race;repeat:4;max:0;default:race-none" json:"optional-16-race" xml:"optional-16-race,attr"`
	Optional16DifficultyType          QuestrewardOptional16DifficultyType `bns:"optional-16-difficulty-type;max:0;default:none" json:"optional-16-difficulty-type" xml:"optional-16-difficulty-type,attr"`
	Optional16Slot                    []string `bns:"optional-16-slot;repeat:4;max:0" json:"optional-16-slot" xml:"optional-16-slot,attr"`
	Optional16ItemCount               []int8 `bns:"optional-16-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-16-item-count" xml:"optional-16-item-count,attr"`
	DayofweekSunFixedItem             []string `bns:"dayofweek-sun-fixed-item;repeat:2;max:0" json:"dayofweek-sun-fixed-item" xml:"dayofweek-sun-fixed-item,attr"`
	DayofweekSunFixedItemCount        []int8 `bns:"dayofweek-sun-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-sun-fixed-item-count" xml:"dayofweek-sun-fixed-item-count,attr"`
	DayofweekMonFixedItem             []string `bns:"dayofweek-mon-fixed-item;repeat:2;max:0" json:"dayofweek-mon-fixed-item" xml:"dayofweek-mon-fixed-item,attr"`
	DayofweekMonFixedItemCount        []int8 `bns:"dayofweek-mon-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-mon-fixed-item-count" xml:"dayofweek-mon-fixed-item-count,attr"`
	DayofweekTueFixedItem             []string `bns:"dayofweek-tue-fixed-item;repeat:2;max:0" json:"dayofweek-tue-fixed-item" xml:"dayofweek-tue-fixed-item,attr"`
	DayofweekTueFixedItemCount        []int8 `bns:"dayofweek-tue-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-tue-fixed-item-count" xml:"dayofweek-tue-fixed-item-count,attr"`
	DayofweekWedFixedItem             []string `bns:"dayofweek-wed-fixed-item;repeat:2;max:0" json:"dayofweek-wed-fixed-item" xml:"dayofweek-wed-fixed-item,attr"`
	DayofweekWedFixedItemCount        []int8 `bns:"dayofweek-wed-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-wed-fixed-item-count" xml:"dayofweek-wed-fixed-item-count,attr"`
	DayofweekThuFixedItem             []string `bns:"dayofweek-thu-fixed-item;repeat:2;max:0" json:"dayofweek-thu-fixed-item" xml:"dayofweek-thu-fixed-item,attr"`
	DayofweekThuFixedItemCount        []int8 `bns:"dayofweek-thu-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-thu-fixed-item-count" xml:"dayofweek-thu-fixed-item-count,attr"`
	DayofweekFriFixedItem             []string `bns:"dayofweek-fri-fixed-item;repeat:2;max:0" json:"dayofweek-fri-fixed-item" xml:"dayofweek-fri-fixed-item,attr"`
	DayofweekFriFixedItemCount        []int8 `bns:"dayofweek-fri-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-fri-fixed-item-count" xml:"dayofweek-fri-fixed-item-count,attr"`
	DayofweekSatFixedItem             []string `bns:"dayofweek-sat-fixed-item;repeat:2;max:0" json:"dayofweek-sat-fixed-item" xml:"dayofweek-sat-fixed-item,attr"`
	DayofweekSatFixedItemCount        []int8 `bns:"dayofweek-sat-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"dayofweek-sat-fixed-item-count" xml:"dayofweek-sat-fixed-item-count,attr"`
	DayofweekSunBonusMoney            int32 `bns:"dayofweek-sun-bonus-money;default:0" json:"dayofweek-sun-bonus-money" xml:"dayofweek-sun-bonus-money,attr"`
	DayofweekMonBonusMoney            int32 `bns:"dayofweek-mon-bonus-money;default:0" json:"dayofweek-mon-bonus-money" xml:"dayofweek-mon-bonus-money,attr"`
	DayofweekTueBonusMoney            int32 `bns:"dayofweek-tue-bonus-money;default:0" json:"dayofweek-tue-bonus-money" xml:"dayofweek-tue-bonus-money,attr"`
	DayofweekWedBonusMoney            int32 `bns:"dayofweek-wed-bonus-money;default:0" json:"dayofweek-wed-bonus-money" xml:"dayofweek-wed-bonus-money,attr"`
	DayofweekThuBonusMoney            int32 `bns:"dayofweek-thu-bonus-money;default:0" json:"dayofweek-thu-bonus-money" xml:"dayofweek-thu-bonus-money,attr"`
	DayofweekFriBonusMoney            int32 `bns:"dayofweek-fri-bonus-money;default:0" json:"dayofweek-fri-bonus-money" xml:"dayofweek-fri-bonus-money,attr"`
	DayofweekSatBonusMoney            int32 `bns:"dayofweek-sat-bonus-money;default:0" json:"dayofweek-sat-bonus-money" xml:"dayofweek-sat-bonus-money,attr"`
	NewbiePartyFixedItem              []string `bns:"newbie-party-fixed-item;repeat:2;max:0" json:"newbie-party-fixed-item" xml:"newbie-party-fixed-item,attr"`
	NewbiePartyFixedItemCount         []int8 `bns:"newbie-party-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"newbie-party-fixed-item-count" xml:"newbie-party-fixed-item-count,attr"`
	OldbiePartyFixedItem              []string `bns:"oldbie-party-fixed-item;repeat:2;max:0" json:"oldbie-party-fixed-item" xml:"oldbie-party-fixed-item,attr"`
	OldbiePartyFixedItemCount         []int8 `bns:"oldbie-party-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"oldbie-party-fixed-item-count" xml:"oldbie-party-fixed-item-count,attr"`
	MentorFixedItem                   []string `bns:"mentor-fixed-item;repeat:2;max:0" json:"mentor-fixed-item" xml:"mentor-fixed-item,attr"`
	MentorFixedItemCount              []int8 `bns:"mentor-fixed-item-count;repeat:2;min:-128;max:127;default:1" json:"mentor-fixed-item-count" xml:"mentor-fixed-item-count,attr"`
	HongmoonItem                      []string `bns:"hongmoon-item;repeat:2;max:0" json:"hongmoon-item" xml:"hongmoon-item,attr"`
	HongmoonItemCount                 []int16 `bns:"hongmoon-item-count;repeat:2;min:-32768;max:32767;default:1" json:"hongmoon-item-count" xml:"hongmoon-item-count,attr"`
	MembershipItem                    []string `bns:"membership-item;repeat:2;max:0" json:"membership-item" xml:"membership-item,attr"`
	MembershipItemCount               []int16 `bns:"membership-item-count;repeat:2;min:-32768;max:32767;default:1" json:"membership-item-count" xml:"membership-item-count,attr"`
	PccafeItem                        []string `bns:"pccafe-item;repeat:2;max:0" json:"pccafe-item" xml:"pccafe-item,attr"`
	PccafeItemCount                   []int16 `bns:"pccafe-item-count;repeat:2;min:-32768;max:32767;default:1" json:"pccafe-item-count" xml:"pccafe-item-count,attr"`
	DungeonAdditionalRewardItem       []string `bns:"dungeon-additional-reward-item;repeat:4;max:0" json:"dungeon-additional-reward-item" xml:"dungeon-additional-reward-item,attr"`
	DungeonAdditionalRewardItemCount  []int8 `bns:"dungeon-additional-reward-item-count;repeat:4;min:-128;max:127;default:0" json:"dungeon-additional-reward-item-count" xml:"dungeon-additional-reward-item-count,attr"`
	DungeonAdditionalRewardCostA      []string `bns:"dungeon-additional-reward-cost-a;repeat:4;max:0" json:"dungeon-additional-reward-cost-a" xml:"dungeon-additional-reward-cost-a,attr"`
	DungeonAdditionalRewardCostB      []string `bns:"dungeon-additional-reward-cost-b;repeat:4;max:0" json:"dungeon-additional-reward-cost-b" xml:"dungeon-additional-reward-cost-b,attr"`
	SealedDungeonReward               string `bns:"sealed-dungeon-reward;max:0" json:"sealed-dungeon-reward" xml:"sealed-dungeon-reward,attr"`
	SealedDungeonRewardDataId         int32 `bns:"sealed-dungeon-reward-data-id;min:-2147483647;default:0" json:"sealed-dungeon-reward-data-id" xml:"sealed-dungeon-reward-data-id,attr"`
}

// 指定表名
func (Questreward) TableName() string {
	return "QuestrewardData.xml"
}

// 指定版本
func (Questreward) TableVersion() string {
	return "6.1"
}


// QuestrewardPublisher 枚举类型定义
type QuestrewardPublisher string

const (
	QuestrewardPublisher_NONE QuestrewardPublisher = "NONE"
	QuestrewardPublisher_NCK QuestrewardPublisher = "NCK"
	QuestrewardPublisher_NCA QuestrewardPublisher = "NCA"
	QuestrewardPublisher_NCJ QuestrewardPublisher = "NCJ"
	QuestrewardPublisher_NCT QuestrewardPublisher = "NCT"
	QuestrewardPublisher_INV QuestrewardPublisher = "INV"
	QuestrewardPublisher_TX QuestrewardPublisher = "TX"
	QuestrewardPublisher_NCK_NEO_GOLD QuestrewardPublisher = "NCK_NEO_GOLD"
)

func (t *QuestrewardPublisher) UnmarshalText(text []byte) error {
	*t = QuestrewardPublisher(string(text))
	return nil
}


// QuestrewardQuestFirstProgress 枚举类型定义
type QuestrewardQuestFirstProgress string

const (
	QuestrewardQuestFirstProgress_NONE QuestrewardQuestFirstProgress = "none"
	QuestrewardQuestFirstProgress_Y QuestrewardQuestFirstProgress = "y"
	QuestrewardQuestFirstProgress_N QuestrewardQuestFirstProgress = "n"
)

func (t *QuestrewardQuestFirstProgress) UnmarshalText(text []byte) error {
	*t = QuestrewardQuestFirstProgress(string(text))
	return nil
}


// QuestrewardQuestCompletionCountOp 枚举类型定义
type QuestrewardQuestCompletionCountOp string

const (
	QuestrewardQuestCompletionCountOp_EQ QuestrewardQuestCompletionCountOp = "eq"
	QuestrewardQuestCompletionCountOp_NEQ QuestrewardQuestCompletionCountOp = "neq"
	QuestrewardQuestCompletionCountOp_GT QuestrewardQuestCompletionCountOp = "gt"
	QuestrewardQuestCompletionCountOp_GE QuestrewardQuestCompletionCountOp = "ge"
	QuestrewardQuestCompletionCountOp_LT QuestrewardQuestCompletionCountOp = "lt"
	QuestrewardQuestCompletionCountOp_LE QuestrewardQuestCompletionCountOp = "le"
)

func (t *QuestrewardQuestCompletionCountOp) UnmarshalText(text []byte) error {
	*t = QuestrewardQuestCompletionCountOp(string(text))
	return nil
}


// QuestrewardFixed1DifficultyType 枚举类型定义
type QuestrewardFixed1DifficultyType string

const (
	QuestrewardFixed1DifficultyType_NONE QuestrewardFixed1DifficultyType = "none"
	QuestrewardFixed1DifficultyType_EASY QuestrewardFixed1DifficultyType = "easy"
	QuestrewardFixed1DifficultyType_NORMAL QuestrewardFixed1DifficultyType = "normal"
	QuestrewardFixed1DifficultyType_HARD QuestrewardFixed1DifficultyType = "hard"
)

func (t *QuestrewardFixed1DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed1DifficultyType(string(text))
	return nil
}


// QuestrewardFixed2DifficultyType 枚举类型定义
type QuestrewardFixed2DifficultyType string

const (
	QuestrewardFixed2DifficultyType_NONE QuestrewardFixed2DifficultyType = "none"
	QuestrewardFixed2DifficultyType_EASY QuestrewardFixed2DifficultyType = "easy"
	QuestrewardFixed2DifficultyType_NORMAL QuestrewardFixed2DifficultyType = "normal"
	QuestrewardFixed2DifficultyType_HARD QuestrewardFixed2DifficultyType = "hard"
)

func (t *QuestrewardFixed2DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed2DifficultyType(string(text))
	return nil
}


// QuestrewardFixed3DifficultyType 枚举类型定义
type QuestrewardFixed3DifficultyType string

const (
	QuestrewardFixed3DifficultyType_NONE QuestrewardFixed3DifficultyType = "none"
	QuestrewardFixed3DifficultyType_EASY QuestrewardFixed3DifficultyType = "easy"
	QuestrewardFixed3DifficultyType_NORMAL QuestrewardFixed3DifficultyType = "normal"
	QuestrewardFixed3DifficultyType_HARD QuestrewardFixed3DifficultyType = "hard"
)

func (t *QuestrewardFixed3DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed3DifficultyType(string(text))
	return nil
}


// QuestrewardFixed4DifficultyType 枚举类型定义
type QuestrewardFixed4DifficultyType string

const (
	QuestrewardFixed4DifficultyType_NONE QuestrewardFixed4DifficultyType = "none"
	QuestrewardFixed4DifficultyType_EASY QuestrewardFixed4DifficultyType = "easy"
	QuestrewardFixed4DifficultyType_NORMAL QuestrewardFixed4DifficultyType = "normal"
	QuestrewardFixed4DifficultyType_HARD QuestrewardFixed4DifficultyType = "hard"
)

func (t *QuestrewardFixed4DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed4DifficultyType(string(text))
	return nil
}


// QuestrewardFixed5DifficultyType 枚举类型定义
type QuestrewardFixed5DifficultyType string

const (
	QuestrewardFixed5DifficultyType_NONE QuestrewardFixed5DifficultyType = "none"
	QuestrewardFixed5DifficultyType_EASY QuestrewardFixed5DifficultyType = "easy"
	QuestrewardFixed5DifficultyType_NORMAL QuestrewardFixed5DifficultyType = "normal"
	QuestrewardFixed5DifficultyType_HARD QuestrewardFixed5DifficultyType = "hard"
)

func (t *QuestrewardFixed5DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed5DifficultyType(string(text))
	return nil
}


// QuestrewardFixed6DifficultyType 枚举类型定义
type QuestrewardFixed6DifficultyType string

const (
	QuestrewardFixed6DifficultyType_NONE QuestrewardFixed6DifficultyType = "none"
	QuestrewardFixed6DifficultyType_EASY QuestrewardFixed6DifficultyType = "easy"
	QuestrewardFixed6DifficultyType_NORMAL QuestrewardFixed6DifficultyType = "normal"
	QuestrewardFixed6DifficultyType_HARD QuestrewardFixed6DifficultyType = "hard"
)

func (t *QuestrewardFixed6DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed6DifficultyType(string(text))
	return nil
}


// QuestrewardFixed7DifficultyType 枚举类型定义
type QuestrewardFixed7DifficultyType string

const (
	QuestrewardFixed7DifficultyType_NONE QuestrewardFixed7DifficultyType = "none"
	QuestrewardFixed7DifficultyType_EASY QuestrewardFixed7DifficultyType = "easy"
	QuestrewardFixed7DifficultyType_NORMAL QuestrewardFixed7DifficultyType = "normal"
	QuestrewardFixed7DifficultyType_HARD QuestrewardFixed7DifficultyType = "hard"
)

func (t *QuestrewardFixed7DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed7DifficultyType(string(text))
	return nil
}


// QuestrewardFixed8DifficultyType 枚举类型定义
type QuestrewardFixed8DifficultyType string

const (
	QuestrewardFixed8DifficultyType_NONE QuestrewardFixed8DifficultyType = "none"
	QuestrewardFixed8DifficultyType_EASY QuestrewardFixed8DifficultyType = "easy"
	QuestrewardFixed8DifficultyType_NORMAL QuestrewardFixed8DifficultyType = "normal"
	QuestrewardFixed8DifficultyType_HARD QuestrewardFixed8DifficultyType = "hard"
)

func (t *QuestrewardFixed8DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed8DifficultyType(string(text))
	return nil
}


// QuestrewardFixed9DifficultyType 枚举类型定义
type QuestrewardFixed9DifficultyType string

const (
	QuestrewardFixed9DifficultyType_NONE QuestrewardFixed9DifficultyType = "none"
	QuestrewardFixed9DifficultyType_EASY QuestrewardFixed9DifficultyType = "easy"
	QuestrewardFixed9DifficultyType_NORMAL QuestrewardFixed9DifficultyType = "normal"
	QuestrewardFixed9DifficultyType_HARD QuestrewardFixed9DifficultyType = "hard"
)

func (t *QuestrewardFixed9DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed9DifficultyType(string(text))
	return nil
}


// QuestrewardFixed10DifficultyType 枚举类型定义
type QuestrewardFixed10DifficultyType string

const (
	QuestrewardFixed10DifficultyType_NONE QuestrewardFixed10DifficultyType = "none"
	QuestrewardFixed10DifficultyType_EASY QuestrewardFixed10DifficultyType = "easy"
	QuestrewardFixed10DifficultyType_NORMAL QuestrewardFixed10DifficultyType = "normal"
	QuestrewardFixed10DifficultyType_HARD QuestrewardFixed10DifficultyType = "hard"
)

func (t *QuestrewardFixed10DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed10DifficultyType(string(text))
	return nil
}


// QuestrewardFixed11DifficultyType 枚举类型定义
type QuestrewardFixed11DifficultyType string

const (
	QuestrewardFixed11DifficultyType_NONE QuestrewardFixed11DifficultyType = "none"
	QuestrewardFixed11DifficultyType_EASY QuestrewardFixed11DifficultyType = "easy"
	QuestrewardFixed11DifficultyType_NORMAL QuestrewardFixed11DifficultyType = "normal"
	QuestrewardFixed11DifficultyType_HARD QuestrewardFixed11DifficultyType = "hard"
)

func (t *QuestrewardFixed11DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed11DifficultyType(string(text))
	return nil
}


// QuestrewardFixed12DifficultyType 枚举类型定义
type QuestrewardFixed12DifficultyType string

const (
	QuestrewardFixed12DifficultyType_NONE QuestrewardFixed12DifficultyType = "none"
	QuestrewardFixed12DifficultyType_EASY QuestrewardFixed12DifficultyType = "easy"
	QuestrewardFixed12DifficultyType_NORMAL QuestrewardFixed12DifficultyType = "normal"
	QuestrewardFixed12DifficultyType_HARD QuestrewardFixed12DifficultyType = "hard"
)

func (t *QuestrewardFixed12DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed12DifficultyType(string(text))
	return nil
}


// QuestrewardFixed13DifficultyType 枚举类型定义
type QuestrewardFixed13DifficultyType string

const (
	QuestrewardFixed13DifficultyType_NONE QuestrewardFixed13DifficultyType = "none"
	QuestrewardFixed13DifficultyType_EASY QuestrewardFixed13DifficultyType = "easy"
	QuestrewardFixed13DifficultyType_NORMAL QuestrewardFixed13DifficultyType = "normal"
	QuestrewardFixed13DifficultyType_HARD QuestrewardFixed13DifficultyType = "hard"
)

func (t *QuestrewardFixed13DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed13DifficultyType(string(text))
	return nil
}


// QuestrewardFixed14DifficultyType 枚举类型定义
type QuestrewardFixed14DifficultyType string

const (
	QuestrewardFixed14DifficultyType_NONE QuestrewardFixed14DifficultyType = "none"
	QuestrewardFixed14DifficultyType_EASY QuestrewardFixed14DifficultyType = "easy"
	QuestrewardFixed14DifficultyType_NORMAL QuestrewardFixed14DifficultyType = "normal"
	QuestrewardFixed14DifficultyType_HARD QuestrewardFixed14DifficultyType = "hard"
)

func (t *QuestrewardFixed14DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed14DifficultyType(string(text))
	return nil
}


// QuestrewardFixed15DifficultyType 枚举类型定义
type QuestrewardFixed15DifficultyType string

const (
	QuestrewardFixed15DifficultyType_NONE QuestrewardFixed15DifficultyType = "none"
	QuestrewardFixed15DifficultyType_EASY QuestrewardFixed15DifficultyType = "easy"
	QuestrewardFixed15DifficultyType_NORMAL QuestrewardFixed15DifficultyType = "normal"
	QuestrewardFixed15DifficultyType_HARD QuestrewardFixed15DifficultyType = "hard"
)

func (t *QuestrewardFixed15DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed15DifficultyType(string(text))
	return nil
}


// QuestrewardFixed16DifficultyType 枚举类型定义
type QuestrewardFixed16DifficultyType string

const (
	QuestrewardFixed16DifficultyType_NONE QuestrewardFixed16DifficultyType = "none"
	QuestrewardFixed16DifficultyType_EASY QuestrewardFixed16DifficultyType = "easy"
	QuestrewardFixed16DifficultyType_NORMAL QuestrewardFixed16DifficultyType = "normal"
	QuestrewardFixed16DifficultyType_HARD QuestrewardFixed16DifficultyType = "hard"
)

func (t *QuestrewardFixed16DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardFixed16DifficultyType(string(text))
	return nil
}


// QuestrewardOptional1DifficultyType 枚举类型定义
type QuestrewardOptional1DifficultyType string

const (
	QuestrewardOptional1DifficultyType_NONE QuestrewardOptional1DifficultyType = "none"
	QuestrewardOptional1DifficultyType_EASY QuestrewardOptional1DifficultyType = "easy"
	QuestrewardOptional1DifficultyType_NORMAL QuestrewardOptional1DifficultyType = "normal"
	QuestrewardOptional1DifficultyType_HARD QuestrewardOptional1DifficultyType = "hard"
)

func (t *QuestrewardOptional1DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional1DifficultyType(string(text))
	return nil
}


// QuestrewardOptional2DifficultyType 枚举类型定义
type QuestrewardOptional2DifficultyType string

const (
	QuestrewardOptional2DifficultyType_NONE QuestrewardOptional2DifficultyType = "none"
	QuestrewardOptional2DifficultyType_EASY QuestrewardOptional2DifficultyType = "easy"
	QuestrewardOptional2DifficultyType_NORMAL QuestrewardOptional2DifficultyType = "normal"
	QuestrewardOptional2DifficultyType_HARD QuestrewardOptional2DifficultyType = "hard"
)

func (t *QuestrewardOptional2DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional2DifficultyType(string(text))
	return nil
}


// QuestrewardOptional3DifficultyType 枚举类型定义
type QuestrewardOptional3DifficultyType string

const (
	QuestrewardOptional3DifficultyType_NONE QuestrewardOptional3DifficultyType = "none"
	QuestrewardOptional3DifficultyType_EASY QuestrewardOptional3DifficultyType = "easy"
	QuestrewardOptional3DifficultyType_NORMAL QuestrewardOptional3DifficultyType = "normal"
	QuestrewardOptional3DifficultyType_HARD QuestrewardOptional3DifficultyType = "hard"
)

func (t *QuestrewardOptional3DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional3DifficultyType(string(text))
	return nil
}


// QuestrewardOptional4DifficultyType 枚举类型定义
type QuestrewardOptional4DifficultyType string

const (
	QuestrewardOptional4DifficultyType_NONE QuestrewardOptional4DifficultyType = "none"
	QuestrewardOptional4DifficultyType_EASY QuestrewardOptional4DifficultyType = "easy"
	QuestrewardOptional4DifficultyType_NORMAL QuestrewardOptional4DifficultyType = "normal"
	QuestrewardOptional4DifficultyType_HARD QuestrewardOptional4DifficultyType = "hard"
)

func (t *QuestrewardOptional4DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional4DifficultyType(string(text))
	return nil
}


// QuestrewardOptional5DifficultyType 枚举类型定义
type QuestrewardOptional5DifficultyType string

const (
	QuestrewardOptional5DifficultyType_NONE QuestrewardOptional5DifficultyType = "none"
	QuestrewardOptional5DifficultyType_EASY QuestrewardOptional5DifficultyType = "easy"
	QuestrewardOptional5DifficultyType_NORMAL QuestrewardOptional5DifficultyType = "normal"
	QuestrewardOptional5DifficultyType_HARD QuestrewardOptional5DifficultyType = "hard"
)

func (t *QuestrewardOptional5DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional5DifficultyType(string(text))
	return nil
}


// QuestrewardOptional6DifficultyType 枚举类型定义
type QuestrewardOptional6DifficultyType string

const (
	QuestrewardOptional6DifficultyType_NONE QuestrewardOptional6DifficultyType = "none"
	QuestrewardOptional6DifficultyType_EASY QuestrewardOptional6DifficultyType = "easy"
	QuestrewardOptional6DifficultyType_NORMAL QuestrewardOptional6DifficultyType = "normal"
	QuestrewardOptional6DifficultyType_HARD QuestrewardOptional6DifficultyType = "hard"
)

func (t *QuestrewardOptional6DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional6DifficultyType(string(text))
	return nil
}


// QuestrewardOptional7DifficultyType 枚举类型定义
type QuestrewardOptional7DifficultyType string

const (
	QuestrewardOptional7DifficultyType_NONE QuestrewardOptional7DifficultyType = "none"
	QuestrewardOptional7DifficultyType_EASY QuestrewardOptional7DifficultyType = "easy"
	QuestrewardOptional7DifficultyType_NORMAL QuestrewardOptional7DifficultyType = "normal"
	QuestrewardOptional7DifficultyType_HARD QuestrewardOptional7DifficultyType = "hard"
)

func (t *QuestrewardOptional7DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional7DifficultyType(string(text))
	return nil
}


// QuestrewardOptional8DifficultyType 枚举类型定义
type QuestrewardOptional8DifficultyType string

const (
	QuestrewardOptional8DifficultyType_NONE QuestrewardOptional8DifficultyType = "none"
	QuestrewardOptional8DifficultyType_EASY QuestrewardOptional8DifficultyType = "easy"
	QuestrewardOptional8DifficultyType_NORMAL QuestrewardOptional8DifficultyType = "normal"
	QuestrewardOptional8DifficultyType_HARD QuestrewardOptional8DifficultyType = "hard"
)

func (t *QuestrewardOptional8DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional8DifficultyType(string(text))
	return nil
}


// QuestrewardOptional9DifficultyType 枚举类型定义
type QuestrewardOptional9DifficultyType string

const (
	QuestrewardOptional9DifficultyType_NONE QuestrewardOptional9DifficultyType = "none"
	QuestrewardOptional9DifficultyType_EASY QuestrewardOptional9DifficultyType = "easy"
	QuestrewardOptional9DifficultyType_NORMAL QuestrewardOptional9DifficultyType = "normal"
	QuestrewardOptional9DifficultyType_HARD QuestrewardOptional9DifficultyType = "hard"
)

func (t *QuestrewardOptional9DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional9DifficultyType(string(text))
	return nil
}


// QuestrewardOptional10DifficultyType 枚举类型定义
type QuestrewardOptional10DifficultyType string

const (
	QuestrewardOptional10DifficultyType_NONE QuestrewardOptional10DifficultyType = "none"
	QuestrewardOptional10DifficultyType_EASY QuestrewardOptional10DifficultyType = "easy"
	QuestrewardOptional10DifficultyType_NORMAL QuestrewardOptional10DifficultyType = "normal"
	QuestrewardOptional10DifficultyType_HARD QuestrewardOptional10DifficultyType = "hard"
)

func (t *QuestrewardOptional10DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional10DifficultyType(string(text))
	return nil
}


// QuestrewardOptional11DifficultyType 枚举类型定义
type QuestrewardOptional11DifficultyType string

const (
	QuestrewardOptional11DifficultyType_NONE QuestrewardOptional11DifficultyType = "none"
	QuestrewardOptional11DifficultyType_EASY QuestrewardOptional11DifficultyType = "easy"
	QuestrewardOptional11DifficultyType_NORMAL QuestrewardOptional11DifficultyType = "normal"
	QuestrewardOptional11DifficultyType_HARD QuestrewardOptional11DifficultyType = "hard"
)

func (t *QuestrewardOptional11DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional11DifficultyType(string(text))
	return nil
}


// QuestrewardOptional12DifficultyType 枚举类型定义
type QuestrewardOptional12DifficultyType string

const (
	QuestrewardOptional12DifficultyType_NONE QuestrewardOptional12DifficultyType = "none"
	QuestrewardOptional12DifficultyType_EASY QuestrewardOptional12DifficultyType = "easy"
	QuestrewardOptional12DifficultyType_NORMAL QuestrewardOptional12DifficultyType = "normal"
	QuestrewardOptional12DifficultyType_HARD QuestrewardOptional12DifficultyType = "hard"
)

func (t *QuestrewardOptional12DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional12DifficultyType(string(text))
	return nil
}


// QuestrewardOptional13DifficultyType 枚举类型定义
type QuestrewardOptional13DifficultyType string

const (
	QuestrewardOptional13DifficultyType_NONE QuestrewardOptional13DifficultyType = "none"
	QuestrewardOptional13DifficultyType_EASY QuestrewardOptional13DifficultyType = "easy"
	QuestrewardOptional13DifficultyType_NORMAL QuestrewardOptional13DifficultyType = "normal"
	QuestrewardOptional13DifficultyType_HARD QuestrewardOptional13DifficultyType = "hard"
)

func (t *QuestrewardOptional13DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional13DifficultyType(string(text))
	return nil
}


// QuestrewardOptional14DifficultyType 枚举类型定义
type QuestrewardOptional14DifficultyType string

const (
	QuestrewardOptional14DifficultyType_NONE QuestrewardOptional14DifficultyType = "none"
	QuestrewardOptional14DifficultyType_EASY QuestrewardOptional14DifficultyType = "easy"
	QuestrewardOptional14DifficultyType_NORMAL QuestrewardOptional14DifficultyType = "normal"
	QuestrewardOptional14DifficultyType_HARD QuestrewardOptional14DifficultyType = "hard"
)

func (t *QuestrewardOptional14DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional14DifficultyType(string(text))
	return nil
}


// QuestrewardOptional15DifficultyType 枚举类型定义
type QuestrewardOptional15DifficultyType string

const (
	QuestrewardOptional15DifficultyType_NONE QuestrewardOptional15DifficultyType = "none"
	QuestrewardOptional15DifficultyType_EASY QuestrewardOptional15DifficultyType = "easy"
	QuestrewardOptional15DifficultyType_NORMAL QuestrewardOptional15DifficultyType = "normal"
	QuestrewardOptional15DifficultyType_HARD QuestrewardOptional15DifficultyType = "hard"
)

func (t *QuestrewardOptional15DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional15DifficultyType(string(text))
	return nil
}


// QuestrewardOptional16DifficultyType 枚举类型定义
type QuestrewardOptional16DifficultyType string

const (
	QuestrewardOptional16DifficultyType_NONE QuestrewardOptional16DifficultyType = "none"
	QuestrewardOptional16DifficultyType_EASY QuestrewardOptional16DifficultyType = "easy"
	QuestrewardOptional16DifficultyType_NORMAL QuestrewardOptional16DifficultyType = "normal"
	QuestrewardOptional16DifficultyType_HARD QuestrewardOptional16DifficultyType = "hard"
)

func (t *QuestrewardOptional16DifficultyType) UnmarshalText(text []byte) error {
	*t = QuestrewardOptional16DifficultyType(string(text))
	return nil
}


package game

import (
	"bnszs-data/models"
)

// UiCommand 模型
type UiCommand struct {
	models.Record
	Command  UiCommandCommand `bns:"command;key:true;required:true;max:0" json:"command" xml:"command,attr"`
	Name2    string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Icon     string `bns:"icon;max:128" json:"icon" xml:"icon,attr"`
}

// 指定表名
func (UiCommand) TableName() string {
	return "UiCommandData.xml"
}

// 指定版本
func (UiCommand) TableVersion() string {
	return "0.61"
}


// UiCommandCommand 枚举类型定义
type UiCommandCommand string

const (
	UiCommandCommand_NONE UiCommandCommand = "none"
	UiCommandCommand_DEFAULT UiCommandCommand = "default"
	UiCommandCommand_TRANSFORM UiCommandCommand = "transform"
	UiCommandCommand_PREVIEW UiCommandCommand = "preview"
	UiCommandCommand_SEARCH_AUCTION UiCommandCommand = "search-auction"
	UiCommandCommand_DIVIDE UiCommandCommand = "divide"
	UiCommandCommand_DECOMPOSE UiCommandCommand = "decompose"
	UiCommandCommand_POWERBOOK UiCommandCommand = "powerbook"
	UiCommandCommand_HYPERLINK UiCommandCommand = "hyperlink"
	UiCommandCommand_EQUIP UiCommandCommand = "equip"
	UiCommandCommand_UNEQUIP UiCommandCommand = "unequip"
	UiCommandCommand_LOCK UiCommandCommand = "lock"
	UiCommandCommand_UNLOCK UiCommandCommand = "unlock"
	UiCommandCommand_SEAL UiCommandCommand = "seal"
	UiCommandCommand_USE_GROCERY UiCommandCommand = "use-grocery"
	UiCommandCommand_UNSEAL UiCommandCommand = "unseal"
	UiCommandCommand_RANDOMBOX UiCommandCommand = "randombox"
	UiCommandCommand_TALK_TO_ITEM UiCommandCommand = "talk-to-item"
	UiCommandCommand_ATTACH_WEAPONGEM UiCommandCommand = "attach-weapongem"
	UiCommandCommand_DETACH_WEAPONGEM UiCommandCommand = "detach-weapongem"
	UiCommandCommand_DETACH_WEAPON_ENCHANT_GEM UiCommandCommand = "detach-weapon-enchant-gem"
	UiCommandCommand_DETACH_ENCHANT_GEM UiCommandCommand = "detach-enchant-gem"
	UiCommandCommand_USE_PIECE UiCommandCommand = "use-piece"
	UiCommandCommand_TRADE_REGISTER UiCommandCommand = "trade-register"
	UiCommandCommand_TRADE_REGISTER_DIVIDE UiCommandCommand = "trade-register-divide"
	UiCommandCommand_STORE_BUY UiCommandCommand = "store-buy"
	UiCommandCommand_STORE_SELL UiCommandCommand = "store-sell"
	UiCommandCommand_AUCTION_SELL_REGISTER UiCommandCommand = "auction-sell-register"
	UiCommandCommand_DELIVERY_SEND_REGISTER UiCommandCommand = "delivery-send-register"
	UiCommandCommand_MOVE_INVENTORY_TO_WAREHOUSE UiCommandCommand = "move-inventory-to-warehouse"
	UiCommandCommand_MOVE_WAREHOUSE_TO_INVENTORY UiCommandCommand = "move-warehouse-to-inventory"
	UiCommandCommand_MOVE_INVENTORY_TO_WAREHOUSE2 UiCommandCommand = "move-inventory-to-warehouse2"
	UiCommandCommand_MOVE_WAREHOUSE2_TO_INVENTORY UiCommandCommand = "move-warehouse2-to-inventory"
	UiCommandCommand_MOVE_INVENTORY_TO_CLOSET UiCommandCommand = "move-inventory-to-closet"
	UiCommandCommand_MOVE_CLOSET_TO_INVENTORY UiCommandCommand = "move-closet-to-inventory"
	UiCommandCommand_MOVE_INVENTORY_TO_WARDROBE UiCommandCommand = "move-inventory-to-wardrobe"
	UiCommandCommand_MOVE_WARDROBE_TO_INVENTORY UiCommandCommand = "move-wardrobe-to-inventory"
	UiCommandCommand_GROWTH_AUTO_REGISTER UiCommandCommand = "growth-auto-register"
	UiCommandCommand_SPIRIT_AUTO_REGISTER UiCommandCommand = "spirit-auto-register"
	UiCommandCommand_TRANSFORM_REGISTER UiCommandCommand = "transform-register"
	UiCommandCommand_GEMSLOT_ADD_PRESET UiCommandCommand = "gemslot-add-preset"
	UiCommandCommand_GEMSLOT_REMOVE_PRESET UiCommandCommand = "gemslot-remove-preset"
	UiCommandCommand_PRODUCTION_REGISTER UiCommandCommand = "production-register"
	UiCommandCommand_CHAT_WHISPER UiCommandCommand = "chat-whisper"
	UiCommandCommand_CHARACTER_INFO UiCommandCommand = "character-info"
	UiCommandCommand_ADD_FRIEND UiCommandCommand = "add-friend"
	UiCommandCommand_INVITE_GUILD UiCommandCommand = "invite-guild"
	UiCommandCommand_SET_TARGET_MARK UiCommandCommand = "set-target-mark"
	UiCommandCommand_ADD_BLACKLIST UiCommandCommand = "add-blacklist"
	UiCommandCommand_DELETE_BLACKLIST UiCommandCommand = "delete-blacklist"
	UiCommandCommand_DIRECT_MESSAGE UiCommandCommand = "direct-message"
	UiCommandCommand_SOCIAL_FOLLOWING UiCommandCommand = "social-following"
	UiCommandCommand_PARTY_DELEGATE_LEADER UiCommandCommand = "party-delegate-leader"
	UiCommandCommand_PARTY_BANISH_MEMBER UiCommandCommand = "party-banish-member"
	UiCommandCommand_PARTY_AGREEMENT_TO_BANISH_MEMBER UiCommandCommand = "party-agreement-to-banish-member"
	UiCommandCommand_PARTY_WITHDRAW_AGREEMENT_TO_BANISH_MEMBER UiCommandCommand = "party-withdraw-agreement-to-banish-member"
	UiCommandCommand_PARTY_DEDICATED_MEMBER UiCommandCommand = "party-dedicated-member"
	UiCommandCommand_TEAM_LEAVE UiCommandCommand = "team-leave"
	UiCommandCommand_TEAM_DELEGATE_LEADER UiCommandCommand = "team-delegate-leader"
	UiCommandCommand_TEAM_PARTY_LEADER_PROMOTION UiCommandCommand = "team-party-leader-promotion"
	UiCommandCommand_DRAGON_JADE_REFINEMENT UiCommandCommand = "dragon-jade-refinement"
	UiCommandCommand_APPEARANCE_CHANGE_TARGET UiCommandCommand = "appearance-change-target"
	UiCommandCommand_APPEARANCE_CHANGE_APPLYING UiCommandCommand = "appearance-change-applying"
	UiCommandCommand_SHOW_INSPECTOR UiCommandCommand = "show-inspector"
	UiCommandCommand_REMOVE_INSERTED_SLOT UiCommandCommand = "remove-inserted-slot"
	UiCommandCommand_ENTER_INTERDUNGEON_LOBBY UiCommandCommand = "enter-interdungeon-lobby"
	UiCommandCommand_ENTER_DUEL_LOBBY UiCommandCommand = "enter-duel-lobby"
	UiCommandCommand_SHOW_CONTENTS_JOURNAL UiCommandCommand = "show-contents-journal"
	UiCommandCommand_SHOW_WARDROBE UiCommandCommand = "show-wardrobe"
	UiCommandCommand_SEARCH_ITEM_GRAPH UiCommandCommand = "search-item-graph"
	UiCommandCommand_EXPLORE_ITEM_GRAPH UiCommandCommand = "explore-item-graph"
	UiCommandCommand_SET_ITEM_GRAPH_STARTING_POINT UiCommandCommand = "set-item-graph-starting-point"
	UiCommandCommand_CLEAR_ITEM_GRAPH_STARTING_POINT UiCommandCommand = "clear-item-graph-starting-point"
	UiCommandCommand_SET_ITEM_GRAPH_DESTINATION UiCommandCommand = "set-item-graph-destination"
	UiCommandCommand_CLEAR_ITEM_GRAPH_DESTINATION UiCommandCommand = "clear-item-graph-destination"
	UiCommandCommand_SHOW_ITEM_GRAPH_RECIPE UiCommandCommand = "show-item-graph-recipe"
	UiCommandCommand_SHOW_ITEM_GRAPH_VARIATION UiCommandCommand = "show-item-graph-variation"
	UiCommandCommand_CHANGE_ITEM_GRAPH_GROUP UiCommandCommand = "change-item-graph-group"
	UiCommandCommand_RECEIVE_DELIVERY UiCommandCommand = "receive-delivery"
	UiCommandCommand_UNPACK_PACKAGE UiCommandCommand = "unpack-package"
	UiCommandCommand_TELEPORT UiCommandCommand = "teleport"
	UiCommandCommand_PROCESS UiCommandCommand = "process"
	UiCommandCommand_CASH_STORE UiCommandCommand = "cash-store"
	UiCommandCommand_ADD_APPEARANCE_PICTORIAL UiCommandCommand = "add-appearance-pictorial"
	UiCommandCommand_SET_WARDROBE_FAVORITE UiCommandCommand = "set-wardrobe-favorite"
	UiCommandCommand_CLEAR_WARDROBE_FAVORITE UiCommandCommand = "clear-wardrobe-favorite"
	UiCommandCommand_SET_WARDROBE_APPEARANCE_SEED UiCommandCommand = "set-wardrobe-appearance-seed"
	UiCommandCommand_PERSONAL_CUSTOMIZE UiCommandCommand = "personal-customize"
	UiCommandCommand_PERSONAL_CUSTOMIZE_PREVIEW UiCommandCommand = "personal-customize-preview"
	UiCommandCommand_SEWING UiCommandCommand = "sewing"
	UiCommandCommand_SKILLSKIN UiCommandCommand = "skillskin"
	UiCommandCommand_MOVE_INVENTORY_TO_BADGE_DEPOT UiCommandCommand = "move-inventory-to-badge-depot"
	UiCommandCommand_MOVE_BADGE_DEPOT_TO_INVENTORY UiCommandCommand = "move-badge-depot-to-inventory"
	UiCommandCommand_COMPOSE_BADGE UiCommandCommand = "compose-badge"
	UiCommandCommand_ITEM_FUSION_FEED UiCommandCommand = "item-fusion-feed"
	UiCommandCommand_ITEM_FUSION_SPECIAL_FEED UiCommandCommand = "item-fusion-special-feed"
	UiCommandCommand_MOVE_INVENTORY_TO_PREMIUM_DEPOT UiCommandCommand = "move-inventory-to-premium-depot"
	UiCommandCommand_MOVE_PREMIUM_DEPOT_TO_INVENTORY UiCommandCommand = "move-premium-depot-to-inventory"
	UiCommandCommand_APPLY_GUILD UiCommandCommand = "apply-guild"
	UiCommandCommand_BUY_COLLECTION_ITEM_BY_INSTANT_PAYMENT UiCommandCommand = "buy-collection-item-by-instant-payment"
	UiCommandCommand_SLATE UiCommandCommand = "slate"
	UiCommandCommand_SEARCH_MUSEUM_INFO UiCommandCommand = "search-museum-info"
	UiCommandCommand_SHOW_CARD_PAINTING UiCommandCommand = "show-card-painting"
	UiCommandCommand_INVENTORY_TO_CARD_COLLECTION UiCommandCommand = "inventory-to-card-collection"
	UiCommandCommand_CARD_COLLECTION_TO_INVENTORY UiCommandCommand = "card-collection-to-inventory"
	UiCommandCommand_SELECT_COLLECTION_CARD UiCommandCommand = "select-collection-card"
	UiCommandCommand_DESELECT_COLLECTION_CARD UiCommandCommand = "deselect-collection-card"
	UiCommandCommand_BATCHED_USE_GROCERY UiCommandCommand = "batched-use-grocery"
	UiCommandCommand_IMPROVE_SUCCESSION_AUTO_REGISTER UiCommandCommand = "improve-succession-auto-register"
	UiCommandCommand_OPEN_EQUIPMENT_GUIDE UiCommandCommand = "open-equipment-guide"
	UiCommandCommand_OPEN_GUIDE_MOVIE UiCommandCommand = "open-guide-movie"
	UiCommandCommand_INVENTORY_TO_CARD_EXPEDITION UiCommandCommand = "inventory-to-card-expedition"
	UiCommandCommand_CARD_COLLECTION_TO_EXPEDITION UiCommandCommand = "card-collection-to-expedition"
	UiCommandCommand_MOVE_INVENTORY_TO_RELICS UiCommandCommand = "move-inventory-to-relics"
	UiCommandCommand_MOVE_RELICS_TO_INVENTORY UiCommandCommand = "move-relics-to-inventory"
	UiCommandCommand_ADD_COMBINE_RELICS UiCommandCommand = "add-combine-relics"
	UiCommandCommand_ADD_ENHANCE_RELICS UiCommandCommand = "add-enhance-relics"
	UiCommandCommand_ADD_DISASSEMBLE_RELICS UiCommandCommand = "add-disassemble-relics"
	UiCommandCommand_ADD_ITEM_BOOKMARK UiCommandCommand = "add-item-bookmark"
	UiCommandCommand_REMOVE_ITEM_BOOKMARK UiCommandCommand = "remove-item-bookmark"
	UiCommandCommand_ATTACH_STARSTONE UiCommandCommand = "attach-starstone"
	UiCommandCommand_SHOW_ITEM_PROBABILITY UiCommandCommand = "show-item-probability"
	UiCommandCommand_OPEN_WORLDACCOUNT_CARDBOOK UiCommandCommand = "open-worldaccount-cardbook"
	UiCommandCommand_ACHIEVEMENT_SEARCH UiCommandCommand = "achievement-search"
	UiCommandCommand_REGISTER_TO_RELATED_UI UiCommandCommand = "register-to-related-ui"
	UiCommandCommand_SHOW_DECOMPOSE_PROBABILITY UiCommandCommand = "show-decompose-probability"
)

func (t *UiCommandCommand) UnmarshalText(text []byte) error {
	*t = UiCommandCommand(string(text))
	return nil
}


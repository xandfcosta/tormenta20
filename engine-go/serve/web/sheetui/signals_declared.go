package sheetui

// SheetSignalsDeclared é a declaração dos sinais da ficha, sem as chaves, para o `<body>` de TODA página que a mostra: a
// ficha solta e a Mesa, que a abre embutida. É a lista única: o sinal que uma das duas não declarasse nasceria texto vazio,
// e um número que chega como texto derruba a leitura do corpo inteiro. Os do "ou rolei" são TEXTO vazio, e não 0: ver
// `tableDie`.
//
//	ui.Page{Signals: "{" + sheetui.SheetSignalsDeclared() + "}"}
func SheetSignalsDeclared() string {
	return "sheet_version: '', detail: '', new_expertise: '', new_attribute: 'intelligence'," +
		" conditional: ''," +
		" sheet_dialog: '', augment0: 0, augment1: 0, augment2: 0, augment3: 0, augment4: 0, augment5: 0, " + powerAugmentsDeclared() + "," +
		" spell_hand_1: '', spell_hand_2: '', spell_hand_3: '', spell_hand_4: '', spell_hand_5: '', spell_catalyst: '', " + castPreviewDeclared() + ", " + spellPartnersDeclared() + ", blast_total: '', power_hp_total: ''," +
		" spell_search: '', spell_circle: '', spell_school: '', grimoire_search: '', grimoire_circle: ''," +
		" condition_search: '', buff_search: '', buff_circle: '', buff_choice: ''," +
		" item_search: '', item_category: '', tibar_mode: 'receber', tibar_value: 0," +
		" catalog_search: '', catalog_category: '', improvement_spell_search: '', item_qty: 1, item_name: '', item_slots: 1," +
		" item_roll_hp: 0, item_roll_mp: 0, item_improvements: [], item_material: '', improvement_slots: '', improvement_price: '', improvement_full: false, item_enchants: [], item_enchant_against: ''," +
		" power_search: '', choice_search: '', stance_degrees: 0, wild_form: '', wild_tier: '', wild_damage: '', wild_move: '', wild_second: '', wild_weapon_from: '', wild_size_from: ''," +
		" choice_step: '', power_pick_filter: '', race_attributes: [], expertise_d20: '', expertise_trained_only: false, vital_amount: '', vital_temp_amount: '', " + expertiseSpendsDeclared()
}

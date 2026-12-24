package sheet

// Reaches diz se `userID` alcança a ficha do dono `ownerID`: o DONO, e o MESTRE da campanha da cópia, que abre e
// edita a ficha do jogador pelo "Ficha" da fila (decisão do dono). O rascunho é só do jogador: fora de campanha,
// `campaignOwnerID` é zero e não há mestre a perguntar.
//
//	sheet.Reaches(dto.OwnerID, campaignOwnerID, who.ID)
func Reaches(ownerID, campaignOwnerID, userID int64) bool {
	return ownerID == userID || (campaignOwnerID != 0 && campaignOwnerID == userID)
}

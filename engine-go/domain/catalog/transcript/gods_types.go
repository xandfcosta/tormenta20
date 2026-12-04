package transcript

type God struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Major bool   `json:"major"`
	// O Paladino e o Druida escolhem devoto de listas próprias (p82 e p61), e é
	// o catálogo que diz quem entra em cada uma.
	PaladinEligible bool     `json:"paladinoEligible"`
	DruidEligible   bool     `json:"druidaEligible"`
	Portfolio       string   `json:"portfolio"`
	Energy          string   `json:"energia"`
	Symbol          string   `json:"simbolo"`
	FavoredWeapon   *string  `json:"armaPreferida"`
	Devotees        []string `json:"devotos"`
	BookPage        int      `json:"bookPage"`
	UID             string   `json:"uid"`
}

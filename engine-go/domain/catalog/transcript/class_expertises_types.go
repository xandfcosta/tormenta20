package transcript

// ClassExpertiseRule são as perícias de uma classe: as treinadas de saída mais
// quantas o jogador escolhe.
type ClassExpertiseRule struct {
	Fixed       []string `json:"fixed"`
	ChooseCount int      `json:"chooseCount"`
	// ChoosePool e EitherOr completam a LISTA da classe — "uma perícia da
	// lista de ladino" (p74) é a fixa, a piscina e a escolha entre duas.
	ChoosePool []string           `json:"choosePool"`
	EitherOr   *ExpertiseEitherOr `json:"eitherOr,omitempty"`
}

type ExpertiseEitherOr struct {
	Options []string `json:"options"`
}

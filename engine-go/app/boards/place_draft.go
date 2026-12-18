package boards

// NewID cunha um id de peça ou de marcador, com o mesmo cunho da mesa.
//
// Exposto para o RASCUNHO DE LUGAR (`campaign.Commands.EditPlace`): as mutações dele são as funções PURAS deste
// pacote, e elas recebem o cunho de fora porque o servidor é quem numera — dois clientes duplicando ao mesmo tempo
// não podem inventar o mesmo "Zumbi 3".
//
// Um cunho próprio do rascunho seria uma segunda política de identidade sobre as
// mesmas peças, e elas se encontram: a cena montada lá vai para a mesa.
func (bs *Store) NewID() string { return bs.newID() }

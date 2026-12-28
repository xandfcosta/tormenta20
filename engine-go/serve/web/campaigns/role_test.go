package campaigns

import "testing"

// A MESA DE OUTRA PESSOA DIZ DE QUEM ELA É, e não a postura de quem lê. Sem dono escrito, a mesa é a própria.
func TestTheRoleSaysWhoseSomeoneElsesTableIs(t *testing.T) {
	for _, c := range []struct{ role, owner, want string }{
		{"gm", "Bruna", "Mesa de Bruna"},
		{"gm", "", "Mestrando"},
		{"player", "", "Jogando"},
	} {
		if got := roleLabel(c.role, c.owner); got != c.want {
			t.Errorf("papel %q na mesa de %q = %q, queria %q", c.role, c.owner, got, c.want)
		}
	}
}

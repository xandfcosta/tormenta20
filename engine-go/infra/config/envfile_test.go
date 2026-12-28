package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeEnvFile grava o conteúdo num diretório temporário e devolve o caminho.
func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env.test")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("gravar o arquivo de ambiente: %v", err)
	}
	return path
}

// sandboxEnv registra cada chave com o t.Setenv, para o que o teste E o LoadEnvFile escrevem ser desfeito no fim: o
// os.Setenv sozinho vazaria para os testes seguintes do pacote.
func sandboxEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
	}
}

func TestLoadEnvFileExportsWhatTheProcessDoesNotSet(t *testing.T) {
	sandboxEnv(t, "T20_PORT")
	path := writeEnvFile(t, "T20_PORT=3001\n")

	if err := LoadEnvFile(path); err != nil {
		t.Fatalf("LoadEnvFile: %v", err)
	}

	if got := os.Getenv("T20_PORT"); got != "3001" {
		t.Errorf("T20_PORT = %q, queria %q", got, "3001")
	}
}

// O PROCESSO GANHA DO ARQUIVO: `PORT=4000 pnpm start` troca a porta sem editar nada.
func TestLoadEnvFileKeepsTheValueTheProcessAlreadyExported(t *testing.T) {
	t.Setenv("T20_PORT", "4000")
	path := writeEnvFile(t, "T20_PORT=3001\n")

	if err := LoadEnvFile(path); err != nil {
		t.Fatalf("LoadEnvFile: %v", err)
	}

	if got := os.Getenv("T20_PORT"); got != "4000" {
		t.Errorf("T20_PORT = %q, queria o %q que o processo já exportava", got, "4000")
	}
}

// Sem arquivo é a forma da CI e do systemd: tudo já vem exportado.
func TestLoadEnvFileTreatsAMissingFileAsNoConfiguration(t *testing.T) {
	if err := LoadEnvFile(filepath.Join(t.TempDir(), "absent")); err != nil {
		t.Fatalf("o arquivo ausente não pode derrubar a subida: %v", err)
	}
}

// Pular um erro de digitação deixaria no ar um padrão que quem opera acha que trocou: a subida para e aponta a linha.
func TestLoadEnvFileRejectsALineThatIsNotKeyValue(t *testing.T) {
	sandboxEnv(t, "T20_PORT")
	path := writeEnvFile(t, "T20_PORT=3001\nJWT_SECRET\n")

	err := LoadEnvFile(path)

	if err == nil {
		t.Fatal("a linha sem '=' passou")
	}
	if !strings.Contains(err.Error(), ":2:") || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("o erro tem de dizer a linha e o conteúdo dela, e veio %q", err)
	}
}

func TestParseEnvLine(t *testing.T) {
	cases := []struct {
		name, raw, key, value string
		wantErr               bool
	}{
		{name: "simples", raw: "PORT=3001", key: "PORT", value: "3001"},
		{name: "em branco", raw: "   "},
		{name: "comentário", raw: "# PORT=3001"},
		{name: "espaços em volta do par", raw: "  PORT = 3001  ", key: "PORT", value: "3001"},
		{name: "valor vazio", raw: "CORS_ORIGIN=", key: "CORS_ORIGIN"},
		// O DSN e um segredo em base64 têm '=' dentro: só o primeiro divide.
		{name: "valor com =", raw: "DATABASE_URL=file:./t20.db?a=b", key: "DATABASE_URL", value: "file:./t20.db?a=b"},
		{name: "aspas duplas", raw: `CORS_ORIGIN="http://localhost:5173"`, key: "CORS_ORIGIN", value: "http://localhost:5173"},
		{name: "aspas simples guardam os espaços", raw: "NAME=' a '", key: "NAME", value: " a "},
		// Não há comentário no fim da linha: o '#' é do valor, e um segredo que o tenha sobrevive.
		{name: "cerquilha dentro do valor", raw: "JWT_SECRET=ab#cd", key: "JWT_SECRET", value: "ab#cd"},
		{name: "sem igual", raw: "JWT_SECRET", wantErr: true},
		{name: "sem chave", raw: "=3001", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key, value, err := parseEnvLine(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseEnvLine(%q) = (%q, %q, nil), queria um erro", tc.raw, key, value)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseEnvLine(%q): %v", tc.raw, err)
			}
			if key != tc.key || value != tc.value {
				t.Errorf("parseEnvLine(%q) = (%q, %q), queria (%q, %q)", tc.raw, key, value, tc.key, tc.value)
			}
		})
	}
}

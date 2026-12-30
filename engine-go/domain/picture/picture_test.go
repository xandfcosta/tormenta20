package picture

import (
	"bytes"
	"errors"
	"testing"
)

func TestThePictureTypeComesFromTheBytes(t *testing.T) {
	for want, content := range map[string]string{
		"image/jpeg": "\xff\xd8\xff\xe0resto",
		"image/png":  "\x89PNG\r\n\x1a\nresto",
		"image/webp": "RIFF\x10\x00\x00\x00WEBPVP8 ",
	} {
		got, err := Check([]byte(content), MaxCharacterBytes)
		if err != nil || got.MediaType != want {
			t.Errorf("a imagem %s saiu %q (%v)", want, got.MediaType, err)
		}
	}
	for _, content := range []string{"", "<html><script>alert(1)</script>", "<svg onload='x'/>", "RIFF\x10\x00\x00\x00WAVE", "GIF89a"} {
		if _, err := Check([]byte(content), MaxCharacterBytes); !errors.Is(err, ErrNotAPicture) {
			t.Errorf("%q foi aceito como imagem (%v)", content, err)
		}
	}
}

func TestTheSamePictureAlwaysHasTheSameID(t *testing.T) {
	first, _ := Check([]byte("\xff\xd8\xffum"), MaxCharacterBytes)
	again, _ := Check([]byte("\xff\xd8\xffum"), MaxCharacterBytes)
	other, _ := Check([]byte("\xff\xd8\xffdois"), MaxCharacterBytes)
	if first.ID != again.ID || first.ID == other.ID {
		t.Errorf("ids %s, %s e %s", first.ID, again.ID, other.ID)
	}
}

func TestAPictureOverTheCeilingIsRefused(t *testing.T) {
	atCeiling := append([]byte("\xff\xd8\xff"), bytes.Repeat([]byte{1}, MaxCharacterBytes-3)...)
	if _, err := Check(atCeiling, MaxCharacterBytes); err != nil {
		t.Errorf("a imagem no teto foi recusada: %v", err)
	}
	if _, err := Check(append(atCeiling, 1), MaxCharacterBytes); err == nil {
		t.Error("a imagem acima do teto passou")
	}
}

package i18n

import (
	"testing"
)

func TestTranslator_Translate(t *testing.T) {
	translator := NewTranslator(LocaleEN)
	translator.Register(LocaleEN, "greeting", "Hello, %s!")
	translator.Register(LocaleES, "greeting", "Hola")

	if got := translator.Translate(LocaleEN, "greeting"); got != "Hello, %s!" {
		t.Fatalf("expected \"Hello, %%s!\", got %q", got)
	}
	if got := translator.TranslateF(LocaleEN, "greeting", "World"); got != "Hello, World!" {
		t.Fatalf("expected 'Hello, World!', got %q", got)
	}
	if got := translator.Translate(LocaleES, "greeting"); got != "Hola" {
		t.Fatalf("expected 'Hola', got %q", got)
	}
	// Missing key returns key itself
	if got := translator.Translate(LocaleEN, "missing_key"); got != "missing_key" {
		t.Fatalf("expected 'missing_key', got %q", got)
	}
}

func TestTranslator_SupportedLocales(t *testing.T) {
	translator := NewTranslator(LocaleEN)
	translator.Register(LocaleEN, "default", "en")
	translator.Register(LocaleES, "a", "1")
	translator.Register(LocaleFR, "b", "2")
	locales := translator.SupportedLocales()
	if len(locales) != 3 {
		t.Fatalf("expected 3 locales, got %d", len(locales))
	}
	foundEN := false
	foundES := false
	foundFR := false
	for _, l := range locales {
		if l == LocaleEN {
			foundEN = true
		}
		if l == LocaleES {
			foundES = true
		}
		if l == LocaleFR {
			foundFR = true
		}
	}
	if !foundEN || !foundES || !foundFR {
		t.Fatal("expected all locales to be found")
	}
}
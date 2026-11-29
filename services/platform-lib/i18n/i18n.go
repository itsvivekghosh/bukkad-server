package i18n

import (
	"fmt"
	"sync"
)

// Locale represents a language locale.
type Locale string

const (
	LocaleEN Locale = "en"
	LocaleES Locale = "es"
	LocaleFR Locale = "fr"
	LocaleDE Locale = "de"
	LocaleZH Locale = "zh"
	LocaleJA Locale = "ja"
)

// Translator provides translation functionality.
type Translator struct {
	translations map[Locale]map[string]string
	fallback     Locale
	mu           sync.RWMutex
}

// NewTranslator creates a new translator with the given fallback locale.
func NewTranslator(fallback Locale) *Translator {
	return &Translator{
		translations: make(map[Locale]map[string]string),
		fallback:     fallback,
	}
}

// Register adds a translation for a locale and key.
func (t *Translator) Register(locale Locale, key, message string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.translations[locale] == nil {
		t.translations[locale] = make(map[string]string)
	}
	t.translations[locale][key] = message
}

// RegisterBundle adds multiple translations for a locale.
func (t *Translator) RegisterBundle(locale Locale, translations map[string]string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.translations[locale] == nil {
		t.translations[locale] = make(map[string]string)
	}
	for key, message := range translations {
		t.translations[locale][key] = message
	}
}

// Translate returns the translated message for the given locale and key.
func (t *Translator) Translate(locale Locale, key string) string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if msgs, ok := t.translations[locale]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}

	// Fallback to default locale
	if locale != t.fallback {
		if msgs, ok := t.translations[t.fallback]; ok {
			if msg, ok := msgs[key]; ok {
				return msg
			}
		}
	}

	return key
}

// TranslateF returns a formatted translated message.
func (t *Translator) TranslateF(locale Locale, key string, args ...interface{}) string {
	msg := t.Translate(locale, key)
	return fmt.Sprintf(msg, args...)
}

// SupportedLocales returns all locales that have translations.
func (t *Translator) SupportedLocales() []Locale {
	t.mu.RLock()
	defer t.mu.RUnlock()

	locales := make([]Locale, 0, len(t.translations))
	for locale := range t.translations {
		locales = append(locales, locale)
	}
	return locales
}

// NewTranslatorWithBundle creates a translator with fallback and initial bundles.
func NewTranslatorWithBundle(fallback Locale, bundles map[Locale]map[string]string) *Translator {
	t := NewTranslator(fallback)
	for locale, bundle := range bundles {
		t.RegisterBundle(locale, bundle)
	}
	return t
}
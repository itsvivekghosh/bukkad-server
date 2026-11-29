package i18n

import (
	"context"
	"net/http"
	"sync"
)

type Translator interface {
	Translate(ctx context.Context, key string, params ...interface{}) string
	Locale(ctx context.Context) string
}

type Localizer struct {
	translations map[string]map[string]string
	defaultLocale string
	mu           sync.RWMutex
}

func NewLocalizer(defaultLocale string) *Localizer {
	return &Localizer{
		translations: make(map[string]map[string]string),
		defaultLocale: defaultLocale,
	}
}

func (l *Localizer) LoadLocale(locale string, data map[string]string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.translations[locale] == nil {
		l.translations[locale] = make(map[string]string)
	}

	for k, v := range data {
		l.translations[locale][k] = v
	}
	return nil
}

func (l *Localizer) GetTranslation(locale, key string) string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if translations, ok := l.translations[locale]; ok {
		if translation, ok := translations[key]; ok {
			return translation
		}
	}

	// Fallback to default locale
	if translations, ok := l.translations[l.defaultLocale]; ok {
		if translation, ok := translations[key]; ok {
			return translation
		}
	}

	// Fallback to key
	return key
}

func (l *Localizer) Translator(locale string) Translator {
	return &LocaleTranslator{
		localizer: l,
		locale:    locale,
	}
}

func (l *Localizer) GetLocales() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	locales := make([]string, 0, len(l.translations))
	for locale := range l.translations {
		locales = append(locales, locale)
	}
	return locales
}

func (l *Localizer) HasLocale(locale string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	_, ok := l.translations[locale]
	return ok
}

func (l *Localizer) SetDefaultLocale(locale string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.defaultLocale = locale
}

func (l *Localizer) DefaultLocale() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.defaultLocale
}

func (l *Localizer) Close() error {
	return nil
}

type LocaleTranslator struct {
	localizer *Localizer
	locale    string
}

func (t *LocaleTranslator) Translate(ctx context.Context, key string, params ...interface{}) string {
	return t.localizer.GetTranslation(t.locale, key)
}

func (t *LocaleTranslator) Locale(ctx context.Context) string {
	return t.locale
}

func (t *LocaleTranslator) WithLocale(locale string) Translator {
	return &LocaleTranslator{
		localizer: t.localizer,
		locale:    locale,
	}
}

func Middleware(localizer *Localizer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			locale := r.Header.Get("Accept-Language")
			if locale == "" {
				locale = r.URL.Query().Get("lang")
			}
			if locale == "" {
				locale = localizer.DefaultLocale()
			}

			ctx := context.WithValue(r.Context(), "locale", locale)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetLocale(ctx context.Context) string {
	if locale, ok := ctx.Value("locale").(string); ok {
		return locale
	}
	return ""
}

func GetTranslator(ctx context.Context, localizer *Localizer) Translator {
	locale := GetLocale(ctx)
	return localizer.Translator(locale)
}

func MustGetTranslator(ctx context.Context, localizer *Localizer) Translator {
	translator := GetTranslator(ctx, localizer)
	if translator == nil {
		panic("translator not found")
	}
	return translator
}
package hook

import (
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/setting"
)

func TestTheSummaryLanguageIsParsedAsTheSettingsTableParsesIt(t *testing.T) {
	for _, v := range []string{"ja", "pt-BR", "zh-Hans", "zh_CN", "i-klingon", "en", "", "not a tag", "x", "../x", strings.Repeat("a", 40), " ja "} {
		a, aok := parseLanguage(v)
		b, bok := setting.ParseTag(v)
		if a != b || aok != bok {
			t.Errorf("%q: hook %q %v, setting %q %v", v, a, aok, b, bok)
		}
	}
}

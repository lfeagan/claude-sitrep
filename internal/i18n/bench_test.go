package i18n

import "testing"

func BenchmarkLoadEnglish(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if c, err := load("en"); err != nil || len(c) == 0 {
			b.Fatal(err)
		}
	}
}

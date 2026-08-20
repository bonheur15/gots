package performance

import (
	"context"
	"gots"
	"testing"
)

func BenchmarkCompileAndRun(b *testing.B) {
	e, _ := gots.New(gots.Options{})
	source := gots.Source{Name: "bench.ts", Text: "let x = 1 + 2 * 3; x = x + 1;", Kind: gots.SourceScript}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, ex, err := e.RunSource(context.Background(), source)
		if err != nil || ex != nil {
			b.Fatal(err, ex)
		}
	}
}

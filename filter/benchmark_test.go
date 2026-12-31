package filter

import (
	"fmt"
	"testing"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
)

// BenchmarkFilterScroll measures moving one row and redrawing a 20-row
// window. The search itself runs once, before timing starts.
func BenchmarkFilterScroll(b *testing.B) {
	for _, n := range []int{100, 10_000, 100_000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			v := viewport.New(viewport.WithWidth(80), viewport.WithHeight(20))
			m := model{
				viewport:  &v,
				textinput: textinput.New(),
				choices:   make(map[string]string, n),
				indicator: ">",
				cursor:    v.Height() - 1,
			}
			items := make([]string, n)
			for i := range items {
				name := fmt.Sprintf("item-%05d", i)
				m.choices[name] = name
				items[i] = name
			}
			m.matches = exactMatches("item", items)
			_ = m.View()
			b.ReportAllocs()
			for b.Loop() {
				m.CursorDown()
				_ = m.View()
			}
		})
	}
}

package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders stock vs reorder point per item (normalized bars),
// deterministic byte-for-byte. Violet = stock, outline marker = reorder point.
func ChartSVG(items []Item) string {
	s, _ := Plan(items, "en")
	rows := append([]Order(nil), s.All...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Priority > rows[j].Priority })
	colors := map[string]string{"urgent": "#f472b6", "due_soon": "#c084fc", "recurring_due": "#818cf8", "ok": "#7c3aed"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 500" role="img" aria-label="Stock versus reorder point by item">` + "\n")
	b.WriteString(`<rect width="880" height="500" fill="#14092b"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#f3efff">ARA 1248 — Stock vs reorder point</text>` + "\n")
	b.WriteString(`<text x="40" y="72" font-family="monospace" font-size="13" fill="#c4b5fd">bar = current stock · white tick = reorder point (min + daily use × lead time) · scale per item</text>` + "\n")
	for i, o := range rows {
		y := 96 + i*64
		scale := o.ReorderPoint * 1.6
		if o.Stock > scale {
			scale = o.Stock * 1.15
		}
		if scale <= 0 {
			scale = 1
		}
		w := o.Stock / scale * 430
		tick := 330 + o.ReorderPoint/scale*430
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#e9e4ff">%s</text>`, y+21, o.Name))
		b.WriteString(fmt.Sprintf(`<rect x="330" y="%d" width="430" height="30" rx="9" fill="#ffffff" opacity="0.08"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="330" y="%d" width="%.1f" height="30" rx="9" fill="%s"/>`, y, w, colors[o.Status]))
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#ffffff" stroke-width="3"/>`, tick, y-4, tick, y+34))
		b.WriteString(fmt.Sprintf(`<text x="772" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#ffffff">%g / %g</text>`+"\n", y+21, o.Stock, o.ReorderPoint))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

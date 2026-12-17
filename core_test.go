package main

import (
	"os"
	"strings"
	"testing"
)

func TestReorderPointAndQty(t *testing.T) {
	it := DemoItems()[0] // coffee: min 10 + 1.5*4 = 16
	if ReorderPoint(it) != 16 {
		t.Fatalf("reorder point %v", ReorderPoint(it))
	}
	if q := SuggestedQty(it, "urgent"); q != 24 { // target 26.5, deficit 20.5 -> 4 packs of 6
		t.Fatalf("qty %v", q)
	}
}

func TestPlanDemo(t *testing.T) {
	s, err := Plan(DemoItems(), "en")
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || len(s.Orders) != 4 || s.Urgent != 2 || s.DueSoon != 1 || s.RecurringDue != 1 {
		t.Fatalf("%+v", s)
	}
	if s.Orders[0].Name != "Coffee beans 1 kg" || s.Orders[0].Status != "urgent" {
		t.Fatalf("queue head %+v", s.Orders[0])
	}
	// coffee has recurring on top of urgent -> priority above plain urgent
	if s.Orders[0].Priority <= s.Orders[1].Priority {
		t.Fatal("recurring boost missing")
	}
	if len(s.Drafts) != 4 {
		t.Fatalf("drafts %d", len(s.Drafts))
	}
	for _, o := range s.Orders {
		if len(o.Checklist) != 5 || o.SuggestedQty <= 0 {
			t.Fatalf("order incomplete %+v", o)
		}
	}
}

func TestDraftLanguagesAndGrouping(t *testing.T) {
	items := []Item{
		{Supplier: "Acme", SKU: "A", Name: "Alpha", Stock: 0, MinStock: 5, DailyUse: 1, LeadTimeDays: 2, PackSize: 5, UnitPrice: 10},
		{Supplier: "Acme", SKU: "B", Name: "Beta", Stock: 1, MinStock: 5, DailyUse: 1, LeadTimeDays: 2, PackSize: 5, UnitPrice: 2},
	}
	for lang, needle := range map[string]string{"en": "draft order", "pt": "rascunho de pedido", "es": "borrador de pedido"} {
		s, err := Plan(items, lang)
		if err != nil || len(s.Drafts) != 1 || s.Drafts[0].Lines != 2 {
			t.Fatalf("%s %+v %v", lang, s.Drafts, err)
		}
		if !strings.Contains(s.Drafts[0].Message, needle) || !strings.Contains(s.Drafts[0].Message, "Alpha") {
			t.Fatalf("%s draft: %s", lang, s.Drafts[0].Message)
		}
	}
}

func TestPlanErrorsAndOkItem(t *testing.T) {
	if _, err := Plan(nil, "en"); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Plan([]Item{{Supplier: "x", Name: "y", Stock: -1}}, "en"); err == nil {
		t.Fatal("negative should fail")
	}
	s, err := Plan([]Item{{Supplier: "x", Name: "y", Stock: 100, MinStock: 10, DailyUse: 1, LeadTimeDays: 2}}, "zz")
	if err != nil || len(s.Orders) != 0 || s.Lang != "en" || len(s.Drafts) != 0 {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoItems()), ChartSVG(DemoItems())
	if a != b || !strings.Contains(a, "Coffee beans") || !strings.Contains(a, "#14092b") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1248-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "items", "inqueue", "urgentk", "estimated", "queue", "selecthint",
		"draft", "notsent", "copy", "copied", "checklist", "progress", "try", "tryhint", "plan", "limits",
		"urgent", "due_soon", "recurring_due", "ok", "stock", "reorder", "orderqty", "units", "orderby",
		"days", "below_min", "lead_time_risk", "below_reorder", "recurring_due_r", "confirm_price",
		"confirm_lead_time", "human_approval", "schedule_delivery", "follow_up_receipt", "okmsg", "err"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "12480"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}

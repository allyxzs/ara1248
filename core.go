package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Item is one stocked product bought from a supplier.
type Item struct {
	Supplier           string  `json:"supplier"`
	SKU                string  `json:"sku"`
	Name               string  `json:"name"`
	Stock              float64 `json:"stock"`
	MinStock           float64 `json:"min_stock"`
	DailyUse           float64 `json:"daily_use"`
	LeadTimeDays       int     `json:"lead_time_days"`
	PackSize           float64 `json:"pack_size"` // order multiple; 0 means 1
	UnitPrice          float64 `json:"unit_price"`
	LastOrderDaysAgo   int     `json:"last_order_days_ago"`
	RecurringEveryDays int     `json:"recurring_every_days"` // 0 = not recurring
}

// Order is a suggested draft order line. It is a plan only: nothing is sent.
type Order struct {
	Supplier      string   `json:"supplier"`
	SKU           string   `json:"sku"`
	Name          string   `json:"name"`
	Status        string   `json:"status"` // urgent|due_soon|recurring_due|ok
	Priority      int      `json:"priority"`
	Stock         float64  `json:"stock"`
	ReorderPoint  float64  `json:"reorder_point"`
	DaysOfStock   float64  `json:"days_of_stock"`
	OrderByInDays int      `json:"order_by_in_days"`
	SuggestedQty  float64  `json:"suggested_qty"`
	EstimatedCost float64  `json:"estimated_cost"`
	Reasons       []string `json:"reasons"` // below_min|lead_time_risk|below_reorder|recurring_due
	Checklist     []string `json:"checklist"`
}

type SupplierDraft struct {
	Supplier      string  `json:"supplier"`
	Lines         int     `json:"lines"`
	EstimatedCost float64 `json:"estimated_cost"`
	Message       string  `json:"message"`
}

type Summary struct {
	Agent         string          `json:"agent"`
	Date          string          `json:"date"`
	Lang          string          `json:"lang"`
	Count         int             `json:"count"`
	Orders        []Order         `json:"orders"` // only lines that need action, priority first
	All           []Order         `json:"all"`    // every item assessed
	Urgent        int             `json:"urgent"`
	DueSoon       int             `json:"due_soon"`
	RecurringDue  int             `json:"recurring_due"`
	EstimatedCost float64         `json:"estimated_cost"`
	Drafts        []SupplierDraft `json:"drafts"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// ReorderPoint = minimum stock plus what will be used during the lead time.
func ReorderPoint(it Item) float64 {
	return round2(it.MinStock + it.DailyUse*float64(it.LeadTimeDays))
}

// SuggestedQty rounds the deficit up to whole packs, with a 7-day buffer
// beyond the reorder point. A purely recurring order suggests one pack
// cycle (pack size) when stock is otherwise healthy.
func SuggestedQty(it Item, status string) float64 {
	pack := it.PackSize
	if pack <= 0 {
		pack = 1
	}
	target := ReorderPoint(it) + it.DailyUse*7
	deficit := target - it.Stock
	if deficit <= 0 {
		if status == "recurring_due" {
			return pack
		}
		return 0
	}
	qty := math.Ceil(deficit/pack) * pack
	if qty < pack {
		qty = pack
	}
	return round2(qty)
}

func assess(it Item) Order {
	rp := ReorderPoint(it)
	days := 999.0
	if it.DailyUse > 0 {
		days = round2(it.Stock / it.DailyUse)
	}
	recurring := it.RecurringEveryDays > 0 && it.LastOrderDaysAgo >= it.RecurringEveryDays
	var reasons []string
	status, priority := "ok", 0
	switch {
	case it.Stock <= it.MinStock || days <= float64(it.LeadTimeDays):
		status, priority = "urgent", 3
		if it.Stock <= it.MinStock {
			reasons = append(reasons, "below_min")
		}
		if days <= float64(it.LeadTimeDays) {
			reasons = append(reasons, "lead_time_risk")
		}
	case it.Stock <= rp:
		status, priority = "due_soon", 2
		reasons = append(reasons, "below_reorder")
	case recurring:
		status, priority = "recurring_due", 1
	}
	if recurring && status != "recurring_due" {
		reasons = append(reasons, "recurring_due")
		priority++ // a recurring cycle on top of low stock moves up the queue
	}
	if reasons == nil {
		reasons = []string{}
	}
	orderBy := 0
	if days < 900 {
		orderBy = int(math.Floor(days - float64(it.LeadTimeDays)))
		if orderBy < 0 {
			orderBy = 0
		}
	} else {
		orderBy = 999
	}
	qty := 0.0
	if status != "ok" {
		qty = SuggestedQty(it, status)
	}
	checklist := []string{}
	if status != "ok" {
		checklist = []string{"confirm_price", "confirm_lead_time", "human_approval", "schedule_delivery", "follow_up_receipt"}
	}
	return Order{
		Supplier: it.Supplier, SKU: it.SKU, Name: it.Name, Status: status, Priority: priority,
		Stock: it.Stock, ReorderPoint: rp, DaysOfStock: days, OrderByInDays: orderBy,
		SuggestedQty: qty, EstimatedCost: round2(qty * it.UnitPrice),
		Reasons: reasons, Checklist: checklist,
	}
}

var draftText = map[string]struct{ hello, intro, confirm, closing string }{
	"en": {"Hello %s team,", "We are preparing a draft order (pending our internal approval) for:", "Please confirm current price, availability and lead time before we confirm anything.", "Thank you! — draft generated locally by ARA 1248, not sent automatically."},
	"pt": {"Olá, equipe %s,", "Estamos preparando um rascunho de pedido (pendente da nossa aprovação interna) para:", "Por favor confirme preço atual, disponibilidade e prazo antes de confirmarmos qualquer coisa.", "Obrigado! — rascunho gerado localmente pelo ARA 1248, não enviado automaticamente."},
	"es": {"Hola, equipo de %s,", "Estamos preparando un borrador de pedido (pendiente de nuestra aprobación interna) para:", "Por favor confirma precio actual, disponibilidad y plazo antes de que confirmemos nada.", "¡Gracias! — borrador generado localmente por ARA 1248, no enviado automáticamente."},
}

// Plan assesses every item and builds the automation queue: draft order
// lines, follow-up checklists and per-supplier message drafts.
// It never contacts a supplier; sending stays a human decision.
func Plan(items []Item, lang string) (Summary, error) {
	if len(items) == 0 {
		return Summary{}, fmt.Errorf("no items")
	}
	if _, ok := draftText[lang]; !ok {
		lang = "en"
	}
	s := Summary{Agent: "ara1248", Date: "2026-12-17", Lang: lang, Count: len(items),
		Orders: []Order{}, All: []Order{}, Drafts: []SupplierDraft{}}
	for _, it := range items {
		if it.Supplier == "" || it.Name == "" {
			return Summary{}, fmt.Errorf("item without supplier or name")
		}
		if it.Stock < 0 || it.MinStock < 0 || it.DailyUse < 0 || it.UnitPrice < 0 ||
			it.LeadTimeDays < 0 || it.PackSize < 0 || it.LastOrderDaysAgo < 0 || it.RecurringEveryDays < 0 {
			return Summary{}, fmt.Errorf("negative value in %s", it.Name)
		}
		o := assess(it)
		s.All = append(s.All, o)
		if o.Status != "ok" {
			s.Orders = append(s.Orders, o)
			s.EstimatedCost += o.EstimatedCost
			switch o.Status {
			case "urgent":
				s.Urgent++
			case "due_soon":
				s.DueSoon++
			case "recurring_due":
				s.RecurringDue++
			}
		}
	}
	s.EstimatedCost = round2(s.EstimatedCost)
	sort.SliceStable(s.Orders, func(i, j int) bool {
		if s.Orders[i].Priority != s.Orders[j].Priority {
			return s.Orders[i].Priority > s.Orders[j].Priority
		}
		if s.Orders[i].OrderByInDays != s.Orders[j].OrderByInDays {
			return s.Orders[i].OrderByInDays < s.Orders[j].OrderByInDays
		}
		return s.Orders[i].Name < s.Orders[j].Name
	})
	sort.SliceStable(s.All, func(i, j int) bool { return s.All[i].Priority > s.All[j].Priority })

	// Group actionable lines into one message draft per supplier.
	bySupplier := map[string][]Order{}
	var names []string
	for _, o := range s.Orders {
		if _, seen := bySupplier[o.Supplier]; !seen {
			names = append(names, o.Supplier)
		}
		bySupplier[o.Supplier] = append(bySupplier[o.Supplier], o)
	}
	sort.Strings(names)
	t := draftText[lang]
	for _, name := range names {
		lines := bySupplier[name]
		var b strings.Builder
		var cost float64
		fmt.Fprintf(&b, t.hello+"\n\n%s\n", name, t.intro)
		for _, o := range lines {
			fmt.Fprintf(&b, "- %s (%s): %g units\n", o.Name, o.SKU, o.SuggestedQty)
			cost += o.EstimatedCost
		}
		fmt.Fprintf(&b, "\n%s\n%s", t.confirm, t.closing)
		s.Drafts = append(s.Drafts, SupplierDraft{Supplier: name, Lines: len(lines),
			EstimatedCost: round2(cost), Message: b.String()})
	}
	return s, nil
}

func DemoItems() []Item {
	return []Item{
		{Supplier: "Café Serra Alta", SKU: "CAF-1KG", Name: "Coffee beans 1 kg", Stock: 6, MinStock: 10, DailyUse: 1.5, LeadTimeDays: 4, PackSize: 6, UnitPrice: 42.90, LastOrderDaysAgo: 21, RecurringEveryDays: 14},
		{Supplier: "Papelaria Central", SKU: "PAP-A4", Name: "A4 paper ream", Stock: 38, MinStock: 20, DailyUse: 3, LeadTimeDays: 3, PackSize: 10, UnitPrice: 24.50, LastOrderDaysAgo: 9, RecurringEveryDays: 30},
		{Supplier: "MedSupply", SKU: "GLV-M", Name: "Nitrile gloves (box)", Stock: 12, MinStock: 15, DailyUse: 2, LeadTimeDays: 6, PackSize: 12, UnitPrice: 31.00, LastOrderDaysAgo: 18, RecurringEveryDays: 0},
		{Supplier: "LimpaTudo", SKU: "DET-5L", Name: "Detergent 5 L", Stock: 9, MinStock: 6, DailyUse: 0.8, LeadTimeDays: 5, PackSize: 4, UnitPrice: 58.00, LastOrderDaysAgo: 32, RecurringEveryDays: 30},
		{Supplier: "Caixas & Cia", SKU: "BOX-M", Name: "Shipping box M", Stock: 420, MinStock: 200, DailyUse: 25, LeadTimeDays: 7, PackSize: 100, UnitPrice: 3.20, LastOrderDaysAgo: 12, RecurringEveryDays: 0},
		{Supplier: "Papelaria Central", SKU: "TON-HP", Name: "Toner cartridge", Stock: 3, MinStock: 2, DailyUse: 0.15, LeadTimeDays: 5, PackSize: 1, UnitPrice: 289.00, LastOrderDaysAgo: 63, RecurringEveryDays: 60},
	}
}

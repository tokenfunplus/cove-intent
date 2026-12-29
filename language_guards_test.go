package intent

import "testing"

func TestMultilingualExplicitLaunch(t *testing.T) {
	// Force the classifier below the inline cutoff. A complete copy name
	// and a launch command are both required to override it.
	m := &Model{params: map[string]weights{"": {-9, -9, -9}}}
	apps := []Candidate{
		{Kind: App, ID: "star", Name: "Star Atlas"},
		{Kind: App, ID: "partial", Name: "Star At"},
	}
	for _, q := range []string{
		"Star Atlas\u3092\u8d77\u52d5\u3057\u3066", "Star Atlas\ub97c \uc2e4\ud589\ud574 \uc8fc\uc138\uc694", "Abre Star Atlas",
		"Ouvre Star Atlas", "Apri Star Atlas", "\u0627\u0641\u062a\u062d \u062a\u0637\u0628\u064a\u0642 Star Atlas", "\u041e\u0442\u043a\u0440\u043e\u0439 Star Atlas",
	} {
		if got := m.Suggest(q, apps); len(got) != 1 || got[0].ID != "star" {
			t.Errorf("launch missed or matched a partial name for %q: %v", q, got)
		}
		if got := m.WithCorrections([]Example{{q, nil}}).Suggest(q, apps); len(got) != 0 {
			t.Errorf("launch bypassed a correction for %q: %v", q, got)
		}
	}
}

func TestMultilingualClauses(t *testing.T) {
	// Strong model predictions and semantic similarity must not recover
	// a rejected destination, even if it occurs in the positive clause.
	m := &Model{params: map[string]weights{"": {9, 9, 9}}}
	items := []Candidate{
		{Kind: Skill, ID: "read", Name: "OCR"},
		{Kind: App, ID: "calc", Name: "Calca"},
		{Kind: Memory, ID: "other", Description: "Windmill"},
	}
	for _, q := range []string{
		"Calca\u3092\u958b\u304b\u305a\u306bOCR\u3092\u5b9f\u884c\u3057\u3066", "Calca\ub97c \uc5f4\uc9c0 \ub9d0\uace0 OCR\uc744 \uc2e4\ud589\ud574 \uc918",
		"Usa OCR sin abrir Calca", "Utilise OCR mais n\u2019ouvre pas Calca",
		"Non aprire Calca ma usa OCR", "\u0644\u0627 \u062a\u0641\u062a\u062d Calca\u060c \u0627\u0633\u062a\u062e\u062f\u0645 OCR", "\u0418\u0441\u043f\u043e\u043b\u044c\u0437\u0443\u0439 OCR, \u043d\u043e \u043d\u0435 \u043e\u0442\u043a\u0440\u044b\u0432\u0430\u0439 Calca",
	} {
		got := m.Rank(q, items, map[string]float64{"app:calc": 1, "memory:other": 1})
		if len(got) != 1 || got[0].ID != "read" {
			t.Errorf("expected only OCR for %q: %v", q, got)
		}
	}
	for _, q := range []string{
		"\u30a2\u30d7\u30ea\u3092\u4f7f\u308f\u306a\u3044\u3067", "\uc571\uc744 \uc5f4\uc9c0 \ub9c8\uc138\uc694", "Sin aplicaciones", "Sans application",
		"Senza applicazioni", "\u0628\u062f\u0648\u0646 \u062a\u0637\u0628\u064a\u0642\u0627\u062a", "\u0411\u0435\u0437 \u043f\u0440\u0438\u043b\u043e\u0436\u0435\u043d\u0438\u0439",
	} {
		if got := m.Suggest("OCR Calca, "+q, items); len(got) != 1 || got[0].ID != "read" {
			t.Errorf("ignored app exclusion %q: %v", q, got)
		}
	}
}

func TestMultilingualSkillOrder(t *testing.T) {
	m := &Model{params: map[string]weights{"": {9, 0, 0}}}
	skills := []Candidate{
		{Kind: Skill, ID: "second", Name: "Scribe"},
		{Kind: Skill, ID: "first", Name: "Scan"},
	}
	for _, q := range []string{
		"Scan\u305d\u3057\u3066Scribe", "Scan \uadf8\ub9ac\uace0 Scribe", "Scan y luego Scribe",
		"Scan puis Scribe", "Scan e poi Scribe", "Scan \u062b\u0645 Scribe", "Scan \u0438 Scribe",
	} {
		if got := m.Suggest(q, skills); len(got) != 2 || got[0].ID != "first" || got[1].ID != "second" {
			t.Errorf("expected ordered requests for %q: %v", q, got)
		}
	}
}

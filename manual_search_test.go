package intent

import "testing"

func TestManualIncidentalMentions(t *testing.T) {
	model := Bundled()
	for _, prompt := range []string{
		"I left my receipt at the bakery yesterday.",
		"My receipt disappeared.",
		"The receipt got wet.",
		"I love Calca.",
		"El OCR falla.",
		"\u6628\u65e5\u30d1\u30f3\u5c4b\u306b\u30ec\u30b7\u30fc\u30c8\u3092\u5fd8\u308c\u3066\u304d\u3061\u3083\u3063\u305f\u3002",
		"\u00bfPor qu\u00e9 a veces falla el OCR con la letra peque\u00f1a?",
		"Le logiciel Calca fonctionne-t-il aussi hors ligne ?",
		"Quanto \u00e8 affidabile la lettura OCR di un vecchio giornale?",
	} {
		for _, got := range [][]Match{model.Rank(prompt, catalog, nil), model.Suggest(prompt, catalog)} {
			if len(got) != 0 {
				t.Errorf("incidental mention in %q produced %v", prompt, got)
			}
		}
	}
	const request = "My receipt is damaged. Record an expense for me."
	for _, got := range [][]Match{model.Rank(request, catalog, nil), model.Suggest(request, catalog)} {
		if len(got) != 1 || got[0].ID != "account" {
			t.Errorf("lost explicit expense request: %v", got)
		}
	}
	const recall = "\u6211\u4ee5\u524d\u628a\u6253\u8f66\u8d39\u5f52\u5728\u54ea\u4e00\u7c7b\u6765\u7740\uff1f"
	if got := model.Rank(recall, catalog, nil); len(got) != 1 || got[0].ID != "taxi" {
		t.Errorf("recalling an expense category should only match the memory: %v", got)
	}
}

func TestManualLookupWithoutLearnedIntent(t *testing.T) {
	// Give the classifier a low prior and no known words.
	model := &Model{params: map[string]weights{"": {-8, -8, -8}}}
	const name = "Night Sky Field Guide"
	const example = "plot a route to the observatory"
	items := []Candidate{{Kind: App, ID: "sky", Name: name, Examples: []string{example}}}
	for _, q := range []string{name, example, "Can you open " + name + "?", "\u00bfPuedes abrir " + name + "?"} {
		if got := model.Rank(q, items, nil); len(got) != 1 || got[0].ID != "sky" {
			t.Errorf("manual lookup missed %q: %v", q, got)
		}
	}
	for q, id := range map[string]string{"OCR": "ocr", "Calca": "math", "caf\u00e9": "coffee", "oat milk": "coffee"} {
		if got := model.Rank(q, catalog, nil); len(got) != 1 || got[0].ID != id {
			t.Errorf("short lookup missed %q: %v", q, got)
		}
	}
	const extra = "I saw Night Sky Field Guide in a bookstore"
	if got := model.Rank(extra, items, nil); len(got) != 0 {
		t.Errorf("a passing mention matched: %v", got)
	}
	trained := model.WithCorrections([]Example{{extra, []Kind{App}}})
	if got := trained.Rank(extra, items, nil); len(got) != 1 || got[0].ID != "sky" {
		t.Errorf("correction lost: %v", got)
	}
	const query = "Prepara un mapa de estrellas para esta noche"
	if got := model.Rank(query, items, map[string]float64{"app:sky": .95}); len(got) != 1 || got[0].ID != "sky" {
		t.Errorf("semantic search lost: %v", got)
	}
}

func TestQuestionsAboutToolLimitations(t *testing.T) {
	model := Bundled()
	for _, q := range []string{
		"Why does OCR miss letters on a crumpled ticket?",
		"\u4e3a\u4ec0\u4e48 OCR \u8bc6\u522b\u4e0d\u51fa\u65e7\u4e66\u4e0a\u7684\u6587\u5b57\uff1f",
		"\u306a\u305cOCR\u306f\u624b\u66f8\u304d\u306e\u6587\u5b57\u3092\u9593\u9055\u3048\u308b\u306e\uff1f",
		"\uc65c OCR\uc740 \uc190\uae00\uc528\ub97c \uc798 \ubabb \uc77d\uc5b4?",
		"\u00bfPor qu\u00e9 falla el OCR en papel mojado?",
		"Pourquoi l\u2019OCR se trompe sur des textes manuscrits ?",
		"Perch\u00e9 OCR sbaglia i numeri delle targhe?",
		"\u0644\u0645\u0627\u0630\u0627 \u064a\u062e\u0637\u0626 OCR \u0641\u064a \u0642\u0631\u0627\u0621\u0629 \u0627\u0644\u0623\u0631\u0642\u0627\u0645\u061f",
		"\u041f\u043e\u0447\u0435\u043c\u0443 OCR \u0438\u0441\u043a\u0430\u0436\u0430\u0435\u0442 \u0440\u0443\u043a\u043e\u043f\u0438\u0441\u043d\u044b\u0439 \u0442\u0435\u043a\u0441\u0442?",
	} {
		if len(model.Rank(q, catalog, nil)) != 0 || len(model.Suggest(q, catalog)) != 0 {
			t.Errorf("explanation produced an action for %q", q)
		}
	}
	const query = "Busca en mis documentos por qu\u00e9 falla el OCR"
	if got := model.Suggest(query, catalog); len(got) != 1 || got[0].ID != "search-documents" {
		t.Errorf("lost a document search for an explanation: %v", got)
	}
}

func TestSearchTopicAndSecondCommand(t *testing.T) {
	model := Bundled()
	const single = "Search my documents for why OCR fails on handwriting"
	const pair = "Search my documents for the contract and then transcribe the recording"
	for _, matches := range [][]Match{model.Suggest(single, catalog), model.Rank(single, catalog, nil)} {
		if len(matches) != 1 || matches[0].ID != "search-documents" {
			t.Errorf("search topic routed as an action: %v", matches)
		}
	}
	got := model.Suggest(pair, catalog)
	if len(got) != 2 || got[0].ID != "search-documents" || got[1].ID != "transcribe" {
		t.Errorf("lost the second action: %v", got)
	}
	if got := model.Rank(pair, catalog, nil); len(got) != 2 {
		t.Errorf("manual search lost the second action: %v", got)
	}
}

func hasBoth(got []Match, first, second string) bool {
	return len(got) == 2 && (got[0].ID == first && got[1].ID == second ||
		got[0].ID == second && got[1].ID == first)
}

func TestCommandsAfterSearchTopicsAndQuestions(t *testing.T) {
	m := Bundled()
	for _, tc := range []struct{ prompt, first, second string }{
		{"Search my documents for the invoice, transcribe this recording.", "search-documents", "transcribe"},
		{"Search my documents for why OCR fails. Transcribe this recording.", "search-documents", "transcribe"},
		{"Why can't I sleep? Transcribe the recording and remove the background.", "transcribe", "remove-background"},
	} {
		inline := m.Suggest(tc.prompt, catalog)
		manual := m.Rank(tc.prompt, catalog, nil)
		if len(inline) != 2 || inline[0].ID != tc.first || inline[1].ID != tc.second ||
			!hasBoth(manual, tc.first, tc.second) {
			t.Errorf("wrong commands after %q: inline %v, manual %v", tc.prompt, inline, manual)
		}
	}
	for _, tc := range []struct{ prompt, want string }{
		{"Why can't I access Calca? Open Tree House.", "park"},
		{"Search my documents for the contract. Do not open Calca.", "search-documents"},
		{"Search my documents for 'contract. Open Calca.'", "search-documents"},
	} {
		for _, got := range [][]Match{m.Suggest(tc.prompt, catalog), m.Rank(tc.prompt, catalog, nil)} {
			if len(got) != 1 || got[0].ID != tc.want {
				t.Errorf("unexpected request for %q: %v", tc.prompt, got)
			}
		}
	}
}

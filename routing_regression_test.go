package intent

import "testing"

func TestCorrectionUsesRoutingSpelling(t *testing.T) {
	for _, pair := range [][2]string{
		{"Ouvre Caf\u00e9", "Ouvre Cafe\u0301"},
		{"\uff2f\uff50\uff45\uff4e Star Atlas", "Open Star Atlas"},
		{"Star Atlas\u3092\u958b\u3044\u3066", "Star Atlas \u3092\u958b\u3044\u3066"},
		{"Star Atlas\ub97c \uc5f4\uc5b4 \uc918", "Star Atlas \ub97c \uc5f4\uc5b4 \uc918"},
		{"\u0627\u0641\u062a\u062d \u062a\u0637\u0628\u064a\u0642 Star Atlas", "\u0627\u0650\u0641\u0652\u062a\u064e\u062d \u062a\u0637\u0628\u064a\u0642 Star Atlas"},
		{"\u041e\u0442\u043a\u0440\u043e\u0439 \u0401\u043b\u043a\u0443", "\u041e\u0442\u043a\u0440\u043e\u0439 \u0415\u043b\u043a\u0443"},
	} {
		apps := []Candidate{{Kind: App, ID: "atlas", Name: "Star Atlas"}, {Kind: App, ID: "coffee", Name: "Caf\u00e9"}, {Kind: App, ID: "tree", Name: "\u0401\u043b\u043a\u0443"}}
		allow := Example{pair[0], []Kind{App}}
		deny := Example{pair[1], nil}
		blocked := Bundled().WithCorrections([]Example{allow, deny})
		restored := Bundled().WithCorrections([]Example{deny, allow})
		for _, q := range pair {
			if !blocked.SuppressesSuggestions(q) || restored.SuppressesSuggestions(q) || len(blocked.Suggest(q, apps)) != 0 || len(blocked.Rank(q, apps, nil)) != 0 {
				t.Errorf("suppression lost for %q", q)
			}
			if len(restored.Suggest(q, apps)) != 1 || len(Bundled().Suggest(q, apps)) != 1 {
				t.Errorf("last label or isolated base lost for %q", q)
			}
		}
	}
}

func TestMultilingualSpecificAction(t *testing.T) {
	model := Bundled()
	for _, tc := range []struct{ query, id string }{
		{"Draw a dog with a transparent background", "generate-image"},
		{"\u753b\u4e00\u53ea\u900f\u660e\u80cc\u666f\u7684\u5c0f\u72d7", "generate-image"},
		{"\u041e\u0442\u043a\u0440\u043e\u0439 \u043d\u0435 Calca, \u0430 Tree House.", "park"},
		{"Transcribe the non-English recording", "transcribe"},
		{"Remove the backdrop from my profile picture", "remove-background"},
		{"Pull the text out of the attached photo of a map", "ocr"},
		{"Calculate sin(30)", "math"},
		{"Log receipt No. 23", "account"},
		{"\u3053\u306e\u6587\u66f8\u304b\u3089\u6587\u5b57\u3092\u62bd\u51fa\u3057\u3066", "ocr"},
		{"\uc774 \ud30c\uc77c\uc5d0\uc11c \ud14d\uc2a4\ud2b8\ub97c \ucd94\ucd9c\ud574 \uc918", "ocr"},
		{"\uc774 \uc0ac\uc9c4\uc744 \ud14d\uc2a4\ud2b8\ub85c \ubcc0\ud658\ud574 \uc918", "ocr"},
		{"\u062d\u0648\u0651\u0644 \u0647\u0630\u0647 \u0627\u0644\u0635\u0648\u0631\u0629 \u0625\u0644\u0649 \u0646\u0635", "ocr"},
		{"\u062d\u0648\u0651\u0644 \u0647\u0630\u0647 \u0627\u0644\u0635\u0648\u0631\u0629 \u0625\u0644\u0649 \u0646\u0635 \u0628\u0627\u0633\u062a\u062e\u062f\u0627\u0645 OCR", "ocr"},
		{"Dibuja un gato con fondo transparente", "generate-image"},
		{"Dessine un chat avec un arri\u00e8re-plan vert", "generate-image"},
		{"Transcribe this audio instead of opening Calca", "transcribe"},
	} {
		for _, got := range [][]Match{model.Suggest(tc.query, catalog), model.Rank(tc.query, catalog, nil)} {
			if len(got) != 1 || got[0].ID != tc.id {
				t.Errorf("%q got %v, expected only %s", tc.query, got, tc.id)
			}
		}
	}
}

func TestMultilingualDeclinedOrTranslated(t *testing.T) {
	model := Bundled()
	for _, q := range []string{
		"Ne lance surtout plus Calca", "Calca\u3092\u958b\u304f\u5fc5\u8981\u306f\u3042\u308a\u307e\u305b\u3093", "Calca\ub97c \uc5f4 \ud544\uc694\uac00 \uc5c6\uc5b4\uc694",
		"Traduce al ingl\u00e9s: abre Calca", "\u041f\u0435\u0440\u0435\u0432\u0435\u0434\u0438 \u043d\u0430 \u0430\u043d\u0433\u043b\u0438\u0439\u0441\u043a\u0438\u0439: \u043e\u0442\u043a\u0440\u043e\u0439 Calca",
		"Please translate: open Calca", "\u6b21\u306e\u6587\u3092\u82f1\u8a33\u3057\u3066\uff1aCalca\u3092\u958b\u3044\u3066",
		"\u7528\u82f1\u8bed\u600e\u4e48\u8bf4\u300c\u6253\u5f00 Calca\u300d", "How would you say 'open Calca' in Spanish?",
	} {
		if len(model.Suggest(q, catalog)) != 0 || len(model.Rank(q, catalog, map[string]float64{"app:math": 1})) != 0 {
			t.Errorf("declined or translated request matched for %q", q)
		}
	}
}

func TestMemorySharedVerbIsNotTopic(t *testing.T) {
	model := Bundled()
	for _, tc := range []struct{ query, other string }{
		{"Do you remember how I drink coffee?", "I drink tea in the evening."},
		{"\u79c1\u306e\u597d\u304d\u306a\u30b3\u30fc\u30d2\u30fc\u306e\u98f2\u307f\u65b9\u3092\u899a\u3048\u3066\u308b\uff1f", "\u79c1\u306e\u597d\u304d\u306a\u6599\u7406\u306f\u5bff\u53f8\u3067\u3059\u3002"},
		{"\ub0b4\uac00 \ucee4\ud53c\ub97c \uc5b4\ub5bb\uac8c \ub9c8\uc2dc\ub294\uc9c0 \uae30\uc5b5\ud574?", "\ucc28\ub97c \ub9c8\uc2dc\ub294\uc9c0 \ud655\uc778\ud574\uc694."},
		{"\u00bfRecuerdas c\u00f3mo tomo el caf\u00e9?", "Tomo el t\u00e9 con lim\u00f3n."},
		{"Tu te souviens de la fa\u00e7on dont je prends mon caf\u00e9 ?", "Je prends un th\u00e9 le matin."},
		{"Ti ricordi come prendo il caff\u00e8?", "Prendo il t\u00e8 con lo zucchero."},
		{"\u0647\u0644 \u062a\u062a\u0630\u0643\u0631 \u0643\u064a\u0641 \u0623\u0634\u0631\u0628 \u0627\u0644\u0642\u0647\u0648\u0629\u061f", "\u0623\u0634\u0631\u0628 \u0627\u0644\u0634\u0627\u064a \u0645\u0639 \u0627\u0644\u0633\u0643\u0631."},
		{"\u041f\u043e\u043c\u043d\u0438\u0448\u044c, \u043a\u0430\u043a \u044f \u043f\u044c\u044e \u043a\u043e\u0444\u0435?", "\u042f \u043f\u044c\u044e \u0447\u0430\u0439 \u0441 \u043b\u0438\u043c\u043e\u043d\u043e\u043c."},
	} {
		items := []Candidate{
			{Kind: Memory, ID: "other", Description: tc.other},
			{Kind: Memory, ID: "topic", Description: "I order black coffee."},
		}
		for _, got := range [][]Match{model.Suggest(tc.query, items), model.Rank(tc.query, items, nil)} {
			if len(got) != 1 || got[0].ID != "topic" {
				t.Errorf("wrong memory for %q: %v", tc.query, got)
			}
		}
	}
}

func TestAppNameBoundaries(t *testing.T) {
	m := &Model{params: map[string]weights{"": {-9, 9, -9}}}
	for _, tc := range []struct{ name, query, partial string }{
		{"\u30e1\u30e2", "\u30e1\u30e2\u3092\u8d77\u52d5\u3057\u3066", "\u30e1\u30e2\u30ea\u30fc\u3092\u8d77\u52d5\u3057\u3066"},
		{"\uba54\ubaa8", "\uba54\ubaa8\ub97c \uc5f4\uc5b4 \uc918", "\uba54\ubaa8\ub9ac\ub97c \uc5f4\uc5b4 \uc918"},
		{"\uacc4\uc0b0", "\uacc4\uc0b0\uc744 \uc2e4\ud589\ud574", "\uacc4\uc0b0\uae30\ub97c \uc2e4\ud589\ud574"},
	} {
		apps := []Candidate{{Kind: App, ID: "only", Name: tc.name}}
		if len(m.Suggest(tc.query, apps)) != 1 || len(m.Rank(tc.query, apps, nil)) != 1 {
			t.Errorf("missed %q", tc.query)
		}
		if len(m.Suggest(tc.partial, apps)) != 0 || len(m.Rank(tc.partial, apps, nil)) != 0 {
			t.Errorf("matched a partial app name in %q", tc.partial)
		}
	}
}

func TestQuotedArguments(t *testing.T) {
	model := Bundled()
	for _, tc := range []struct{ q, id string }{
		{"Search my documents for 'button label'.", "search-documents"},
		{"Please open \u201cTree House\u201d.", "park"},
		{"\u300cTree House\u300d\u3092\u8d77\u52d5\u3057\u3066\u304f\u308c\u308b\uff1f", "park"},
		{"\u2018Tree House\u2019\ub97c \uc5f4\uc5b4 \uc8fc\uc138\uc694.", "park"},
		{"Ouvre \u00ab Tree House \u00bb, s'il te pla\u00eet.", "park"},
		{"Search my documents for 'open Tree House'.", "search-documents"},
		{"\u30ed\u30fc\u30ab\u30eb\u6587\u66f8\u3067\u300cTree House\u3092\u958b\u3044\u3066\u300d\u3092\u691c\u7d22\u3057\u3066\u3002", "search-documents"},
		{"\u041d\u0430\u0439\u0434\u0438 \u00ab\u043e\u0442\u043a\u0440\u043e\u0439 Tree House\u00bb \u0432 \u043c\u043e\u0438\u0445 \u0434\u043e\u043a\u0443\u043c\u0435\u043d\u0442\u0430\u0445.", "search-documents"},
		{"Busca \u00ababre Tree House\u00bb en mis documentos.", "search-documents"},
		{"\u0627\u0628\u062d\u062b \u0639\u0646 \u00ab\u0627\u0641\u062a\u062d Tree House\u00bb \u0641\u064a \u0645\u0633\u062a\u0646\u062f\u0627\u062a\u064a.", "search-documents"},
	} {
		for _, got := range [][]Match{model.Suggest(tc.q, catalog), model.Rank(tc.q, catalog, map[string]float64{"app:park": 1})} {
			if len(got) != 1 || got[0].ID != tc.id {
				t.Errorf("unexpected result for %q: %v", tc.q, got)
			}
		}
	}
}

func TestBackgroundEditsAndRefusals(t *testing.T) {
	model := Bundled()
	for _, tc := range []struct{ request, declined string }{
		{"I want a copy of this logo without a background.", "Don't give this photo to me without a background."},
		{"\u8fd9\u5f20\u56fe\u6807\u4e0d\u8981\u80cc\u666f\uff0c\u53ea\u7559\u4e0b\u6807\u5fd7\u3002", "\u4e0d\u8981\u53bb\u6389\u8fd9\u5f20\u7167\u7247\u7684\u80cc\u666f\u3002"},
		{"\u3053\u306e\u30ed\u30b4\u3092\u80cc\u666f\u306a\u3057\u306b\u3057\u3066\u304f\u3060\u3055\u3044\u3002", "\u3053\u306e\u5199\u771f\u3092\u80cc\u666f\u306a\u3057\u306b\u3057\u306a\u3044\u3067\u3002"},
		{"\ub85c\uace0\ub9cc \ubc30\uacbd \uc5c6\uc774 \ub0a8\uaca8 \uc918.", "\ubc30\uacbd\uc744 \uc5c6\uc560\uc9c0 \ub9c8\uc138\uc694."},
		{"D\u00e9jame este logo sin fondo.", "No quiero esta foto sin fondo."},
		{"Je veux ce logo sans arri\u00e8re-plan.", "Je ne veux pas ce logo sans arri\u00e8re-plan."},
		{"Vorrei questo logo senza sfondo.", "Non fare una copia senza sfondo."},
		{"\u0421\u0434\u0435\u043b\u0430\u0439 \u043c\u043d\u0435 \u044d\u0442\u043e\u0442 \u043b\u043e\u0433\u043e\u0442\u0438\u043f \u0431\u0435\u0437 \u0444\u043e\u043d\u0430.", "\u041d\u0435 \u0434\u0435\u043b\u0430\u0439 \u043c\u043d\u0435 \u044d\u0442\u043e\u0442 \u043b\u043e\u0433\u043e\u0442\u0438\u043f \u0431\u0435\u0437 \u0444\u043e\u043d\u0430."},
		{"\u0623\u0631\u064a\u062f \u0647\u0630\u0627 \u0627\u0644\u0634\u0639\u0627\u0631 \u0628\u062f\u0648\u0646 \u062e\u0644\u0641\u064a\u0629.", "\u0644\u0627 \u0623\u0631\u064a\u062f \u0647\u0630\u0647 \u0627\u0644\u0635\u0648\u0631\u0629 \u0628\u062f\u0648\u0646 \u062e\u0644\u0641\u064a\u0629."},
	} {
		for _, got := range [][]Match{model.Suggest(tc.request, catalog), model.Rank(tc.request, catalog, nil)} {
			if len(got) != 1 || got[0].ID != "remove-background" {
				t.Errorf("missed edit for %q: %v", tc.request, got)
			}
		}
		if len(model.Suggest(tc.declined, catalog)) != 0 || len(model.Rank(tc.declined, catalog, map[string]float64{"skill:remove-background": 1})) != 0 {
			t.Errorf("suggested a declined edit for %q", tc.declined)
		}
	}
}

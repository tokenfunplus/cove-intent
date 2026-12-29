package intent

import "testing"

// Exercise the published weights directly, before catalog matching, aliases,
// corrections or suppression rules can influence the winning label.
func TestMultilingualScores(t *testing.T) {
	model, revision, err := Decode(bundledData)
	if err != nil || Format != "cove-intent-v2" || revision < 2 {
		t.Fatalf("expected a multilingual v2 release, got %s revision %d: %v", Format, revision, err)
	}
	seen := map[string]bool{}
	for _, e := range trainingExamples() {
		seen[normalize(e.Text)] = true
	}
	for _, c := range []struct{ language, skill, app, memory, chat string }{
		{"en",
			"Transcribe the recording of Friday's workshop.",
			"Calculate the final price for eight tickets.",
			"Do you remember my usual coffee order at work?",
			"Why do leaves change color in autumn?"},
		{"zh",
			"\u8bf7\u628a\u6628\u5929\u7684\u91c7\u8bbf\u5f55\u97f3\u8f6c\u5199\u6210\u6587\u5b57\u3002",
			"\u5e2e\u6211\u8bb0\u4e00\u7b14\u5468\u672b\u7684\u8d2d\u7269\u652f\u51fa\u3002",
			"\u8fd8\u8bb0\u5f97\u6211\u559c\u6b22\u559d\u54ea\u79cd\u5496\u5561\u5417\uff1f",
			"\u79cb\u5929\u7684\u6811\u53f6\u4e3a\u4ec0\u4e48\u4f1a\u53d8\u8272\uff1f"},
		{"ja",
			"\u5148\u9031\u306e\u53d6\u6750\u306e\u9332\u97f3\u3092\u6587\u5b57\u8d77\u3053\u3057\u3057\u3066\u3002",
			"\u4e09\u4eba\u5206\u306e\u5408\u8a08\u91d1\u984d\u3092\u8a08\u7b97\u3057\u3066\u3002",
			"\u79c1\u306e\u597d\u304d\u306a\u30b3\u30fc\u30d2\u30fc\u3092\u899a\u3048\u3066\u308b\uff1f",
			"\u79cb\u306b\u306a\u308b\u3068\u8449\u306e\u8272\u304c\u5909\u308f\u308b\u306e\u306f\u306a\u305c\uff1f"},
		{"ko",
			"\uc5b4\uc81c \uc778\ud130\ubdf0 \ub179\uc74c\uc744 \ud14d\uc2a4\ud2b8\ub85c \ubcc0\ud658\ud574 \uc918.",
			"\uc138 \uc0ac\ub78c\uc758 \uc2dd\ube44\ub97c \uacc4\uc0b0\ud574 \uc918.",
			"\ub0b4\uac00 \uc88b\uc544\ud558\ub294 \ucee4\ud53c\ub97c \uae30\uc5b5\ud574?",
			"\uac00\uc744\uc5d0\ub294 \uc65c \ub098\ubb47\uc78e \uc0c9\uae54\uc774 \ubcc0\ud560\uae4c?"},
		{"es",
			"Transcribe la grabaci\u00f3n del taller de ayer.",
			"Calcula el precio de ocho entradas.",
			"\u00bfRecuerdas cu\u00e1l es mi caf\u00e9 favorito?",
			"\u00bfPor qu\u00e9 cambian de color las hojas en oto\u00f1o?"},
		{"fr",
			"Enl\u00e8ve le fond de cette photo de famille.",
			"Calcule le co\u00fbt total de huit billets.",
			"Tu te souviens de mon caf\u00e9 pr\u00e9f\u00e9r\u00e9 ?",
			"Pourquoi les feuilles changent-elles de couleur en automne ?"},
		{"it",
			"Trascrivi la registrazione della lezione di ieri.",
			"Calcola il prezzo di otto biglietti.",
			"Ti ricordi qual \u00e8 il mio caff\u00e8 preferito?",
			"Perch\u00e9 le foglie cambiano colore in autunno?"},
		{"ar",
			"\u0627\u0633\u062a\u062e\u0631\u062c \u0627\u0644\u0646\u0635 \u0645\u0646 \u0635\u0648\u0631\u0629 \u0627\u0644\u0645\u0644\u0635\u0642.",
			"\u0627\u062d\u0633\u0628 \u0627\u0644\u062a\u0643\u0644\u0641\u0629 \u0627\u0644\u0625\u062c\u0645\u0627\u0644\u064a\u0629 \u0644\u062b\u0645\u0627\u0646\u064a \u062a\u0630\u0627\u0643\u0631.",
			"\u0647\u0644 \u062a\u062a\u0630\u0643\u0631 \u0646\u0648\u0639 \u0627\u0644\u0642\u0647\u0648\u0629 \u0627\u0644\u0645\u0641\u0636\u0644 \u0644\u062f\u064a\u061f",
			"\u0644\u0645\u0627\u0630\u0627 \u064a\u062a\u063a\u064a\u0631 \u0644\u0648\u0646 \u0623\u0648\u0631\u0627\u0642 \u0627\u0644\u0623\u0634\u062c\u0627\u0631 \u0641\u064a \u0627\u0644\u062e\u0631\u064a\u0641\u061f"},
		{"ru",
			"\u0423\u0434\u0430\u043b\u0438 \u0444\u043e\u043d \u0441 \u0444\u043e\u0442\u043e\u0433\u0440\u0430\u0444\u0438\u0438 \u0432\u0435\u043b\u043e\u0441\u0438\u043f\u0435\u0434\u0430.",
			"\u041f\u043e\u0441\u0447\u0438\u0442\u0430\u0439 \u043e\u0431\u0449\u0443\u044e \u0441\u0442\u043e\u0438\u043c\u043e\u0441\u0442\u044c \u0432\u043e\u0441\u044c\u043c\u0438 \u0431\u0438\u043b\u0435\u0442\u043e\u0432.",
			"\u041f\u043e\u043c\u043d\u0438\u0448\u044c, \u043a\u0430\u043a\u043e\u0439 \u043a\u043e\u0444\u0435 \u044f \u043f\u0440\u0435\u0434\u043f\u043e\u0447\u0438\u0442\u0430\u044e?",
			"\u041f\u043e\u0447\u0435\u043c\u0443 \u043e\u0441\u0435\u043d\u044c\u044e \u043b\u0438\u0441\u0442\u044c\u044f \u043c\u0435\u043d\u044f\u044e\u0442 \u0446\u0432\u0435\u0442?"},
	} {
		t.Run(c.language, func(t *testing.T) {
			for _, q := range []struct {
				text string
				want Kind
			}{{c.skill, Skill}, {c.app, App}, {c.memory, Memory}, {c.chat, ""}} {
				key := normalize(q.text)
				if key == "" || seen[key] {
					t.Fatalf("empty, duplicated or trained prompt %q", q.text)
				}
				seen[key] = true
				scores := model.Scores(q.text)
				// Match the inline classifier cutoff without requiring a catalog.
				best, got := 0.40, Kind("")
				for _, kind := range kinds {
					if scores[kind] >= best {
						got, best = kind, scores[kind]
					}
				}
				if got != q.want {
					t.Errorf("%q led with %q, want %q (scores %v)", q.text, got, q.want, scores)
				}
			}
		})
	}
}

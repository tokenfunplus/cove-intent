package intent

import (
	"slices"
	"strings"
	"testing"
)

// Use the same English catalog across languages except for one saved fact.
// Keep the prompts separate from training and test both paths without embeddings.
func TestMultilingualRouting(t *testing.T) {
	model := Bundled()
	trained := map[string]bool{}
	for _, example := range trainingExamples() {
		trained[normalizeQuery(example.Text)] = true
	}
	targets := [...]string{
		"ocr", "transcribe", "remove-background", "generate-image", "search-documents",
		"account", "math", "cards", "park", "coffee", "account ocr",
	}
	for _, locale := range []struct {
		language, coffee                 string
		requests                         [len(targets)]string
		discussion, refusal, translation string
	}{
		{"en", "I drink coffee with cinnamon.", [len(targets)]string{
			"Please extract text from this concert ticket.",
			"Transcribe the rehearsal recording.",
			"Remove the background from the guitar photo.",
			"Draw a fox in a green scarf.",
			"Search my documents for the deposit deadline.",
			"Log the airport bus fare in my ledger.",
			"Calculate the cost of four hotel nights.",
			"Review Japanese flashcards before class.",
			"Please open Tree House for the weekend.",
			"Do you remember how I like my coffee?",
			"OCR this train receipt and add it to my ledger.",
		}, "What is OCR used for in archives?", "Don't open Calca today.", "Translate 'open Tree House' into Portuguese."},
		{"zh", "\u6211\u559d\u5496\u5561\u4f1a\u52a0\u8089\u6842\u3002", [len(targets)]string{
			"\u5e2e\u6211\u8bc6\u522b\u622a\u56fe\u4e0a\u7684\u8f66\u6b21\u548c\u6587\u5b57\u3002",
			"\u8bf7\u628a\u5f69\u6392\u5f55\u97f3\u8f6c\u6210\u6587\u5b57\u3002",
			"\u5e2e\u6211\u53bb\u6389\u5409\u4ed6\u7167\u7247\u7684\u80cc\u666f\u3002",
			"\u753b\u4e00\u53ea\u6234\u7eff\u56f4\u5dfe\u7684\u72d0\u72f8\u3002",
			"\u5728\u672c\u5730\u6587\u6863\u91cc\u67e5\u627e\u62bc\u91d1\u7684\u652f\u4ed8\u671f\u9650\u3002",
			"\u5e2e\u6211\u8bb0\u4e00\u7b14\u673a\u573a\u5927\u5df4\u7684\u652f\u51fa\u3002",
			"\u7b97\u4e00\u4e0b\u4f4f\u56db\u665a\u9152\u5e97\u7684\u603b\u8d39\u7528\u3002",
			"\u8bfe\u524d\u590d\u4e60\u65e5\u8bed\u5355\u8bcd\u3002",
			"\u8bf7\u5e2e\u6211\u6253\u5f00 Tree House\u3002",
			"\u8fd8\u8bb0\u5f97\u6211\u559c\u6b22\u600e\u4e48\u559d\u5496\u5561\u5417\uff1f",
			"\u8bc6\u522b\u8fd9\u5f20\u5c0f\u7968\u4e0a\u7684\u6587\u5b57\u7136\u540e\u8bb0\u8d26\u3002",
		}, "\u6863\u6848\u9986\u4e3a\u4ec0\u4e48\u9700\u8981\u6587\u5b57\u8bc6\u522b\uff1f", "\u4eca\u5929\u522b\u6253\u5f00 Calca\u3002", "\u628a\u201c\u6253\u5f00 Tree House\u201d\u7ffb\u8bd1\u6210\u8461\u8404\u7259\u8bed\u3002"},
		{"ja", "\u30b3\u30fc\u30d2\u30fc\u306b\u306f\u30b7\u30ca\u30e2\u30f3\u3092\u5165\u308c\u307e\u3059\u3002", [len(targets)]string{
			"\u3053\u306e\u30c1\u30b1\u30c3\u30c8\u306e\u753b\u50cf\u304b\u3089\u6587\u5b57\u3092\u62bd\u51fa\u3057\u3066\u3002",
			"\u30ea\u30cf\u30fc\u30b5\u30eb\u306e\u9332\u97f3\u3092\u6587\u5b57\u8d77\u3053\u3057\u3057\u3066\u3002",
			"\u30ae\u30bf\u30fc\u306e\u5199\u771f\u306e\u80cc\u666f\u3092\u524a\u9664\u3057\u3066\u3002",
			"\u7dd1\u306e\u30de\u30d5\u30e9\u30fc\u3092\u3057\u305f\u30ad\u30c4\u30cd\u3092\u63cf\u3044\u3066\u3002",
			"\u30ed\u30fc\u30ab\u30eb\u6587\u66f8\u304b\u3089\u6577\u91d1\u306e\u652f\u6255\u671f\u9650\u3092\u63a2\u3057\u3066\u3002",
			"\u7a7a\u6e2f\u30d0\u30b9\u306e\u904b\u8cc3\u3092\u5bb6\u8a08\u7c3f\u306b\u8a18\u9332\u3057\u3066\u3002",
			"\u30db\u30c6\u30eb\u306b\u56db\u6cca\u3059\u308b\u8cbb\u7528\u3092\u8a08\u7b97\u3057\u3066\u3002",
			"\u6388\u696d\u306e\u524d\u306b\u65e5\u672c\u8a9e\u306e\u5358\u8a9e\u3092\u5fa9\u7fd2\u3057\u305f\u3044\u3002",
			"Tree House\u3092\u958b\u3044\u3066\u304f\u3060\u3055\u3044\u3002",
			"\u79c1\u306e\u597d\u304d\u306a\u30b3\u30fc\u30d2\u30fc\u306e\u98f2\u307f\u65b9\u3092\u899a\u3048\u3066\u308b\uff1f",
			"\u3053\u306e\u30ec\u30b7\u30fc\u30c8\u3092OCR\u3067\u8aad\u307f\u53d6\u3063\u3066\u5bb6\u8a08\u7c3f\u306b\u8a18\u9332\u3057\u3066\u3002",
		}, "\u56f3\u66f8\u9928\u3067\u306f\u306a\u305cOCR\u3092\u4f7f\u3046\u306e\uff1f", "\u4eca\u65e5\u306fCalca\u3092\u958b\u304b\u306a\u3044\u3067\u3002", "\u300cTree House\u3092\u958b\u3044\u3066\u300d\u3092\u30dd\u30eb\u30c8\u30ac\u30eb\u8a9e\u306b\u7ffb\u8a33\u3057\u3066\u3002"},
		{"ko", "\ucee4\ud53c\uc5d0 \uacc4\ud53c\ub97c \ub123\uc5b4 \ub9c8\uc154\uc694.", [len(targets)]string{
			"\uc774 \ud2f0\ucf13 \uc0ac\uc9c4\uc5d0\uc11c \uae00\uc790\ub97c \ucd94\ucd9c\ud574 \uc918.",
			"\ub9ac\ud5c8\uc124 \ub179\uc74c\uc744 \ud14d\uc2a4\ud2b8\ub85c \ubcc0\ud658\ud574 \uc918.",
			"\uae30\ud0c0 \uc0ac\uc9c4\uc5d0\uc11c \ubc30\uacbd\uc744 \uc81c\uac70\ud574 \uc918.",
			"\ucd08\ub85d\uc0c9 \ubaa9\ub3c4\ub9ac\ub97c \ud55c \uc5ec\uc6b0\ub97c \uadf8\ub824 \uc918.",
			"\ub85c\uceec \ubb38\uc11c\uc5d0\uc11c \ubcf4\uc99d\uae08 \ub0a9\ubd80 \uae30\ud55c\uc744 \ucc3e\uc544 \uc918.",
			"\uacf5\ud56d\ubc84\uc2a4 \uc694\uae08\uc744 \uac00\uacc4\ubd80\uc5d0 \uae30\ub85d\ud574 \uc918.",
			"\ud638\ud154\uc5d0\uc11c \ub098\ud758 \ubb35\ub294 \ube44\uc6a9\uc744 \uacc4\uc0b0\ud574 \uc918.",
			"\uc218\uc5c5 \uc804\uc5d0 \uc77c\ubcf8\uc5b4 \ub2e8\uc5b4\ub97c \ubcf5\uc2b5\ud558\uace0 \uc2f6\uc5b4.",
			"Tree House\ub97c \uc5f4\uc5b4 \uc918.",
			"\ub0b4\uac00 \ucee4\ud53c\ub97c \uc5b4\ub5bb\uac8c \ub9c8\uc2dc\ub294\uc9c0 \uae30\uc5b5\ud574?",
			"\uc774 \uc601\uc218\uc99d\uc744 OCR\ub85c \uc77d\uace0 \uac00\uacc4\ubd80\uc5d0 \uc9c0\ucd9c\uc744 \uae30\ub85d\ud574 \uc918.",
		}, "\ub3c4\uc11c\uad00\uc5d0\uc11c\ub294 \uc65c OCR\uc744 \uc0ac\uc6a9\ud574?", "\uc624\ub298\uc740 Calca\ub97c \uc5f4\uc9c0 \ub9c8.", "\u2018Tree House\ub97c \uc5f4\uc5b4 \uc918\u2019\ub97c \ud3ec\ub974\ud22c\uac08\uc5b4\ub85c \ubc88\uc5ed\ud574 \uc918."},
		{"es", "Tomo el caf\u00e9 con canela.", [len(targets)]string{
			"Extrae el texto de esta entrada de concierto.",
			"Transcribe la grabaci\u00f3n del ensayo.",
			"Quita el fondo de la foto de la guitarra.",
			"Dibuja un zorro con una bufanda verde.",
			"Busca en mis documentos el plazo para pagar la fianza.",
			"Registra el gasto del autob\u00fas al aeropuerto.",
			"Calcula el coste de cuatro noches de hotel.",
			"Quiero repasar el vocabulario japon\u00e9s antes de clase.",
			"Abre Tree House para el fin de semana.",
			"\u00bfRecuerdas c\u00f3mo tomo el caf\u00e9?",
			"Lee este recibo con OCR y registra el gasto del tren.",
		}, "\u00bfPor qu\u00e9 usan OCR las bibliotecas?", "No abras Calca hoy.", "Traduce \u00ababre Tree House\u00bb al portugu\u00e9s."},
		{"fr", "Je prends mon caf\u00e9 avec de la cannelle.", [len(targets)]string{
			"Extrais le texte de ce billet de concert.",
			"Transcris l\u2019enregistrement de la r\u00e9p\u00e9tition.",
			"Supprime l\u2019arri\u00e8re-plan de la photo de la guitare.",
			"Dessine un renard avec une \u00e9charpe verte.",
			"Cherche la date limite de paiement dans mes documents.",
			"Enregistre la d\u00e9pense du bus pour l\u2019a\u00e9roport.",
			"Calcule le prix de quatre nuits \u00e0 l\u2019h\u00f4tel.",
			"Je veux r\u00e9viser le vocabulaire japonais avant le cours.",
			"Ouvre Tree House pour ce week-end.",
			"Tu te souviens de la fa\u00e7on dont je prends mon caf\u00e9 ?",
			"Lis ce re\u00e7u avec l\u2019OCR et enregistre la d\u00e9pense du train.",
		}, "Pourquoi les biblioth\u00e8ques utilisent-elles l\u2019OCR ?", "N\u2019ouvre pas Calca aujourd\u2019hui.", "Traduis \u00ab ouvre Tree House \u00bb en portugais."},
		{"it", "Bevo il caff\u00e8 con la cannella.", [len(targets)]string{
			"Estrai il testo da questo biglietto del concerto.",
			"Trascrivi la registrazione delle prove.",
			"Rimuovi lo sfondo dalla foto della chitarra.",
			"Disegna una volpe con una sciarpa verde.",
			"Cerca nei miei documenti la scadenza del deposito.",
			"Registra la spesa per l\u2019autobus per l\u2019aeroporto.",
			"Calcola il costo di quattro notti in albergo.",
			"Voglio ripassare i vocaboli giapponesi prima della lezione.",
			"Apri Tree House per il fine settimana.",
			"Ti ricordi come prendo il caff\u00e8?",
			"Leggi questa ricevuta con OCR e registra la spesa del treno.",
		}, "Perch\u00e9 le biblioteche usano l\u2019OCR?", "Non aprire Calca oggi.", "Traduci \u00abapri Tree House\u00bb in portoghese."},
		{"ar", "\u0623\u0634\u0631\u0628 \u0627\u0644\u0642\u0647\u0648\u0629 \u0645\u0639 \u0627\u0644\u0642\u0631\u0641\u0629.", [len(targets)]string{
			"\u0627\u0633\u062a\u062e\u0631\u062c \u0627\u0644\u0646\u0635 \u0645\u0646 \u062a\u0630\u0643\u0631\u0629 \u0627\u0644\u062d\u0641\u0644 \u0647\u0630\u0647.",
			"\u062d\u0648\u0651\u0644 \u062a\u0633\u062c\u064a\u0644 \u0627\u0644\u0628\u0631\u0648\u0641\u0629 \u0625\u0644\u0649 \u0646\u0635.",
			"\u0623\u0632\u0644 \u0627\u0644\u062e\u0644\u0641\u064a\u0629 \u0645\u0646 \u0635\u0648\u0631\u0629 \u0627\u0644\u063a\u064a\u062a\u0627\u0631.",
			"\u0627\u0631\u0633\u0645 \u062b\u0639\u0644\u0628\u0627 \u064a\u0631\u062a\u062f\u064a \u0648\u0634\u0627\u062d\u0627 \u0623\u062e\u0636\u0631.",
			"\u0627\u0628\u062d\u062b \u0641\u064a \u0645\u0633\u062a\u0646\u062f\u0627\u062a\u064a \u0639\u0646 \u0645\u0648\u0639\u062f \u062f\u0641\u0639 \u0627\u0644\u062a\u0623\u0645\u064a\u0646.",
			"\u0633\u062c\u0651\u0644 \u0645\u0635\u0631\u0648\u0641 \u062d\u0627\u0641\u0644\u0629 \u0627\u0644\u0645\u0637\u0627\u0631.",
			"\u0627\u062d\u0633\u0628 \u062a\u0643\u0644\u0641\u0629 \u0623\u0631\u0628\u0639 \u0644\u064a\u0627\u0644 \u0641\u064a \u0627\u0644\u0641\u0646\u062f\u0642.",
			"\u0623\u0631\u064a\u062f \u0645\u0631\u0627\u062c\u0639\u0629 \u0627\u0644\u0645\u0641\u0631\u062f\u0627\u062a \u0627\u0644\u064a\u0627\u0628\u0627\u0646\u064a\u0629 \u0642\u0628\u0644 \u0627\u0644\u062f\u0631\u0633.",
			"\u0627\u0641\u062a\u062d \u062a\u0637\u0628\u064a\u0642 Tree House \u0644\u0639\u0637\u0644\u0629 \u0646\u0647\u0627\u064a\u0629 \u0627\u0644\u0623\u0633\u0628\u0648\u0639.",
			"\u0647\u0644 \u062a\u062a\u0630\u0643\u0631 \u0643\u064a\u0641 \u0623\u0634\u0631\u0628 \u0627\u0644\u0642\u0647\u0648\u0629\u061f",
			"\u0627\u0642\u0631\u0623 \u0647\u0630\u0627 \u0627\u0644\u0625\u064a\u0635\u0627\u0644 \u0628\u0627\u0633\u062a\u062e\u062f\u0627\u0645 OCR \u0648\u0633\u062c\u0651\u0644 \u0645\u0635\u0631\u0648\u0641 \u0627\u0644\u0642\u0637\u0627\u0631.",
		}, "\u0644\u0645\u0627\u0630\u0627 \u062a\u0633\u062a\u062e\u062f\u0645 \u0627\u0644\u0645\u0643\u062a\u0628\u0627\u062a \u062a\u0642\u0646\u064a\u0629 OCR\u061f", "\u0644\u0627 \u062a\u0641\u062a\u062d Calca \u0627\u0644\u064a\u0648\u0645.", "\u062a\u0631\u062c\u0645 \u00ab\u0627\u0641\u062a\u062d Tree House\u00bb \u0625\u0644\u0649 \u0627\u0644\u0628\u0631\u062a\u063a\u0627\u0644\u064a\u0629."},
		{"ru", "\u042f \u043f\u044c\u044e \u043a\u043e\u0444\u0435 \u0441 \u043a\u043e\u0440\u0438\u0446\u0435\u0439.", [len(targets)]string{
			"\u0418\u0437\u0432\u043b\u0435\u043a\u0438 \u0442\u0435\u043a\u0441\u0442 \u0441 \u0431\u0438\u043b\u0435\u0442\u0430 \u043d\u0430 \u043a\u043e\u043d\u0446\u0435\u0440\u0442.",
			"\u0420\u0430\u0441\u0448\u0438\u0444\u0440\u0443\u0439 \u0437\u0430\u043f\u0438\u0441\u044c \u0440\u0435\u043f\u0435\u0442\u0438\u0446\u0438\u0438.",
			"\u0423\u0434\u0430\u043b\u0438 \u0444\u043e\u043d \u0441 \u0444\u043e\u0442\u043e\u0433\u0440\u0430\u0444\u0438\u0438 \u0433\u0438\u0442\u0430\u0440\u044b.",
			"\u041d\u0430\u0440\u0438\u0441\u0443\u0439 \u043b\u0438\u0441\u0443 \u0432 \u0437\u0435\u043b\u0451\u043d\u043e\u043c \u0448\u0430\u0440\u0444\u0435.",
			"\u041d\u0430\u0439\u0434\u0438 \u0432 \u043c\u043e\u0438\u0445 \u0434\u043e\u043a\u0443\u043c\u0435\u043d\u0442\u0430\u0445 \u0441\u0440\u043e\u043a \u0432\u043d\u0435\u0441\u0435\u043d\u0438\u044f \u0437\u0430\u043b\u043e\u0433\u0430.",
			"\u0417\u0430\u043f\u0438\u0448\u0438 \u0440\u0430\u0441\u0445\u043e\u0434 \u043d\u0430 \u0430\u0432\u0442\u043e\u0431\u0443\u0441 \u0434\u043e \u0430\u044d\u0440\u043e\u043f\u043e\u0440\u0442\u0430.",
			"\u0420\u0430\u0441\u0441\u0447\u0438\u0442\u0430\u0439 \u0441\u0442\u043e\u0438\u043c\u043e\u0441\u0442\u044c \u0447\u0435\u0442\u044b\u0440\u0451\u0445 \u043d\u043e\u0447\u0435\u0439 \u0432 \u0433\u043e\u0441\u0442\u0438\u043d\u0438\u0446\u0435.",
			"\u0425\u043e\u0447\u0443 \u043f\u043e\u0432\u0442\u043e\u0440\u0438\u0442\u044c \u044f\u043f\u043e\u043d\u0441\u043a\u0438\u0435 \u0441\u043b\u043e\u0432\u0430 \u043f\u0435\u0440\u0435\u0434 \u0443\u0440\u043e\u043a\u043e\u043c.",
			"\u041e\u0442\u043a\u0440\u043e\u0439 Tree House \u043d\u0430 \u0432\u044b\u0445\u043e\u0434\u043d\u044b\u0435.",
			"\u041f\u043e\u043c\u043d\u0438\u0448\u044c, \u043a\u0430\u043a \u044f \u043f\u044c\u044e \u043a\u043e\u0444\u0435?",
			"\u0420\u0430\u0441\u043f\u043e\u0437\u043d\u0430\u0439 \u044d\u0442\u043e\u0442 \u0447\u0435\u043a \u0447\u0435\u0440\u0435\u0437 OCR \u0438 \u0437\u0430\u043f\u0438\u0448\u0438 \u0440\u0430\u0441\u0445\u043e\u0434 \u043d\u0430 \u043f\u043e\u0435\u0437\u0434.",
		}, "\u0417\u0430\u0447\u0435\u043c \u0431\u0438\u0431\u043b\u0438\u043e\u0442\u0435\u043a\u0438 \u0438\u0441\u043f\u043e\u043b\u044c\u0437\u0443\u044e\u0442 OCR?", "\u041d\u0435 \u043e\u0442\u043a\u0440\u044b\u0432\u0430\u0439 Calca \u0441\u0435\u0433\u043e\u0434\u043d\u044f.", "\u041f\u0435\u0440\u0435\u0432\u0435\u0434\u0438 \u00ab\u043e\u0442\u043a\u0440\u043e\u0439 Tree House\u00bb \u043d\u0430 \u043f\u043e\u0440\u0442\u0443\u0433\u0430\u043b\u044c\u0441\u043a\u0438\u0439."},
	} {
		t.Run(locale.language, func(t *testing.T) {
			items := slices.Clone(catalog)
			for i := range items {
				if items[i].ID == "coffee" {
					items[i].Description = locale.coffee
				}
			}
			for i, prompt := range locale.requests {
				if trained[normalizeQuery(prompt)] {
					t.Errorf("%s request overlaps training data", targets[i])
				}
				for mode, matches := range map[string][]Match{
					"manual": model.Rank(prompt, items, nil),
					"inline": model.Suggest(prompt, items),
				} {
					var ids []string
					for _, match := range matches {
						ids = append(ids, match.ID)
					}
					slices.Sort(ids)
					if strings.Join(ids, " ") != targets[i] {
						t.Errorf("%s: got %v, want %s", mode, matches, targets[i])
					}
				}
			}
			for name, prompt := range map[string]string{
				"discussion": locale.discussion, "refusal": locale.refusal, "translation": locale.translation,
			} {
				if trained[normalizeQuery(prompt)] {
					t.Errorf("%s overlaps training data", name)
				}
				if matches := model.Rank(prompt, items, nil); len(matches) != 0 {
					t.Errorf("%s triggered manual matches: %v", name, matches)
				}
				if matches := model.Suggest(prompt, items); len(matches) != 0 {
					t.Errorf("%s triggered inline suggestions: %v", name, matches)
				}
			}
		})
	}
}

func TestMultilingualMemoryTopics(t *testing.T) {
	// A matching pronoun or preference alone must never select the other
	// saved facts. The catalog can be in a different language from the draft.
	model := Bundled()
	items := []Candidate{
		{Kind: Memory, ID: "drink", Description: "I order black coffee."},
		{Kind: Memory, ID: "pet", Description: "My cat is called Pepper."},
		{Kind: Memory, ID: "other", Description: "\u79c1\u306e\u597d\u304d\u306a\u672c\u306f\u96ea\u56fd\u3067\u3059\u3002"},
		{Kind: Memory, ID: "food", Description: "Mi plato favorito es la paella."},
		{Kind: Memory, ID: "color", Description: "Ma couleur pr\u00e9f\u00e9r\u00e9e est le bleu."},
	}
	for _, tc := range []struct{ prompt, want string }{
		{"\u79c1\u306e\u732b\u306e\u540d\u524d\u3092\u899a\u3048\u3066\u3044\u307e\u3059\u304b", "pet"},
		{"\ub0b4\uac00 \uc88b\uc544\ud558\ub294 \ucee4\ud53c\uac00 \ubb50\uc600\uc9c0", "drink"},
		{"\u00bfRecuerdas mi caf\u00e9 favorito?", "drink"},
		{"Quel est mon cafe\u0301 pre\u0301fe\u0301re\u0301 ?", "drink"},
		{"Ti ricordi il nome del mio gatto?", "pet"},
		{"\u0647\u0644 \u062a\u062a\u0630\u0643\u0631 \u0642\u0647\u0648\u062a\u064a \u0627\u0644\u0645\u0641\u0636\u0644\u0629\u061f", "drink"},
		{"\u041a\u0430\u043a\u043e\u0439 \u043a\u043e\u0444\u0435 \u044f \u043e\u0431\u044b\u0447\u043d\u043e \u043f\u044c\u044e?", "drink"},
	} {
		got := model.Suggest(tc.prompt, items)
		if len(got) != 1 || got[0].ID != tc.want {
			t.Errorf("expected only %s for %q, got %v", tc.want, tc.prompt, got)
		}
	}
}

func TestMultilingualAppActions(t *testing.T) {
	model := Bundled()
	items := []Candidate{
		{Kind: App, ID: "calendar", Name: "Work", Actions: []string{"schedule.prepare"}},
		{Kind: App, ID: "reading", Name: "Study", Actions: []string{"inbox.add"}},
	}
	for _, tc := range []struct{ prompt, want string }{
		{"\u660e\u65e5\u306e\u4f1a\u8b70\u3092\u30ab\u30ec\u30f3\u30c0\u30fc\u306b\u8ffd\u52a0\u3057\u3066", "calendar"},
		{"\ub0b4\uc77c \ud68c\uc758 \uc77c\uc815\uc744 \uc7a1\uc544\uc918", "calendar"},
		{"Guarda este art\u00edculo para leer m\u00e1s tarde", "reading"},
		{"Planifie une r\u00e9union pour demain", "calendar"},
		{"Salva questo articolo per leggerlo dopo", "reading"},
		{"\u0627\u062d\u0641\u0638 \u0647\u0630\u0647 \u0627\u0644\u0645\u0642\u0627\u0644\u0629 \u0644\u0644\u0642\u0631\u0627\u0621\u0629 \u0644\u0627\u062d\u0642\u0627", "reading"},
		{"\u0414\u043e\u0431\u0430\u0432\u044c \u044d\u0442\u043e \u0432 \u0441\u043f\u0438\u0441\u043e\u043a \u0434\u043b\u044f \u0447\u0442\u0435\u043d\u0438\u044f", "reading"},
	} {
		if got := model.Suggest(tc.prompt, items); len(got) != 1 || got[0].ID != tc.want {
			t.Errorf("expected %s for %q, got %v", tc.want, tc.prompt, got)
		}
		if got := model.Suggest(tc.prompt, nil); len(got) > 0 {
			t.Errorf("empty catalog yielded %v", got)
		}
	}
}

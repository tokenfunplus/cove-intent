package intent

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Catalog matching tolerates omitted accents, Arabic vowel marks and
// acronyms next to particles. Use the same keys for personal
// corrections. The trainer includes both original and folded spellings.
func normalizeQuery(text string) string {
	if len(text) == utf8.RuneCountInString(text) {
		return normalize(text)
	}
	var out strings.Builder
	out.Grow(len(text))
	var previous *unicode.RangeTable
	for _, c := range text {
		if c >= 0xff01 && c <= 0xff5e {
			c -= 0xfee0
		}
		if c == '\u0640' || (c >= '\u064b' && c <= '\u065f') || c == '\u0670' ||
			(c >= '\u0300' && c <= '\u0308') || c == '\u0327' {
			continue
		}
		c = unicode.ToLower(c)
		switch c {
		case 'á', 'à', 'â', 'ä':
			c = 'a'
		case 'é', 'è', 'ê', 'ë':
			c = 'e'
		case 'í', 'ì', 'î', 'ï':
			c = 'i'
		case 'ó', 'ò', 'ô', 'ö':
			c = 'o'
		case 'ú', 'ù', 'û', 'ü':
			c = 'u'
		case 'ç':
			c = 'c'
		case 'ё':
			c = 'е'
		case 'أ', 'إ', 'آ', 'ٱ':
			c = 'ا'
		}
		script := wordScript(c)
		if script == nil {
			previous = nil
			continue
		}
		if out.Len() > 0 && script != previous {
			out.WriteByte(' ')
		}
		out.WriteRune(c)
		previous = script
	}
	return out.String()
}

// Separating kana from adjacent particles keeps e.g. a product name
// searchable. A prolonged sound mark belongs to the katakana word.
func wordScript(c rune) *unicode.RangeTable {
	switch {
	case !unicode.IsLetter(c) && !unicode.IsDigit(c):
		return nil
	case c < utf8.RuneSelf:
		return unicode.Latin
	case unicode.Is(unicode.Han, c):
		return unicode.Han
	case unicode.Is(unicode.Hiragana, c):
		return unicode.Hiragana
	case unicode.Is(unicode.Katakana, c) || c == '\u30fc':
		return unicode.Katakana
	case unicode.Is(unicode.Hangul, c):
		return unicode.Hangul
	case unicode.Is(unicode.Arabic, c):
		return unicode.Arabic
	case unicode.Is(unicode.Cyrillic, c):
		return unicode.Cyrillic
	default:
		return unicode.Latin
	}
}

// CJK compounds and verb endings can occur inside a word. Require
// complete words in space-delimited scripts, without padding every lookup.
func mentions(text, phrase string) bool {
	if phrase == "" {
		return false
	}
	first, _ := utf8.DecodeRuneInString(phrase)
	switch wordScript(first) {
	case unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul:
		return strings.Contains(text, phrase)
	}
	return wholePhrase(text, phrase, false)
}

// An app name in katakana or Hangul is a complete word, even though
// action cues can be stems. Korean object particles can attach to it.
func mentionsName(text, name string) bool {
	if name == "" {
		return false
	}
	first, _ := utf8.DecodeRuneInString(name)
	last, _ := utf8.DecodeLastRuneInString(name)
	if unicode.Is(unicode.Katakana, first) || unicode.Is(unicode.Hangul, first) {
		return wholePhrase(text, name, unicode.Is(unicode.Hangul, last))
	}
	return mentions(text, name)
}

func wholePhrase(text, phrase string, korean bool) bool {
	for start := 0; start < len(text); {
		i := strings.Index(text[start:], phrase)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(phrase)
		if korean {
			if suffix, size := utf8.DecodeRuneInString(text[end:]); suffix == '을' || suffix == '를' || suffix == '은' || suffix == '는' || suffix == '이' || suffix == '가' {
				end += size
			}
		}
		if (i == 0 || text[i-1] == ' ') && (end == len(text) || text[end] == ' ') {
			return true
		}
		start = i + 1
	}
	return false
}

// Function words are useful to the classifier, but sharing one with
// a saved fact or app description is not evidence of its subject.
var framingWords = func() map[string]bool {
	words := make(map[string]bool)
	for _, group := range []string{
		"この その \u79c1 \u81ea\u5206 いつも いつもの には です ます でした だっけ てる えてる が \u597dき \u4ee5\u524d \u666e\u6bb5 \u4fdd\u5b58 えて ください お\u9858 って して から いた どんな",
		"내 내가 나는 나의 제 제가 저는 평소 평소에 좋아하는 선호하는 자주 보통 항상 어떻게 기억해 기억나 뭐였지 줘 주세요 알려줘 하는지",
		"el los la las lo un una unos de del con que como por para en cual es era son se mi mis tu tus te me al esta este yo gusta favorito favorita prefiero sobre recuerdas habitual",
		"le les la des du une dans aux avec que qu de en ce pour mon ma mes ton tu vous je suis aime se te souviens est et de au quel quelle était préféré préférée habituel",
		"il lo gli la le una uno un in di del della dei da con per mio mia miei mie mi che cosa come era quale ricordi ti io preferito preferita piace al",
		"أنا من على هذا هذه في عن إلى هو هي ما هل كيف كان التي الذي أحب أريد المفضل لدي عندي تتذكر عادة مع",
		"как какой какая какое какие что где это или на из для мне у меня мой моя мое мои был была было были обычно любимый люблю помнишь напомни про я ты",
	} {
		for word := range strings.FieldsSeq(normalizeQuery(group)) {
			words[word] = true
		}
	}
	return words
}()

// Only memory retrieval uses these equivalents. Match whole terms, including
// inflected forms, so generic preference words never select an unrelated fact.
var memoryTopic = func() map[string]string {
	topics := map[string]string{}
	for _, group := range []string{
		"coffee \u5496\u5561 コーヒー 커피 café caffè قهوة القهوة قهوتي кофе",
		"milk \u725b\u5976 ミルク \u725b\u4e73 우유 leche lait latte حليب الحليب молоко молоком",
		"breakfast \u65e9\u9910 \u65e9\u996d \u671d\u98df 아침식사 desayuno colazione الفطور الإفطار завтрак",
		"lunch \u5348\u9910 \u5348\u996d \u663c\u98df 점심 almuerzo déjeuner pranzo الغداء обед",
		"cat cats kitten \u732b \u732b\u54aa \u5c0f\u732b \u53ea\u732b \u5bb6\u732b ネコ ねこ 고양이 gato gata gatto gatta قطتي القط قطة кот кота кошка кошку кошки",
		"dog dogs puppy \u72ac \u5c0f\u72d7 \u72d7\u72d7 \u53ea\u72d7 イヌ 강아지 perro chien cane كلبي الكلب собака собаку собаки",
		"pet pets \u5ba0\u7269 ペット 반려동물 mascota حيواني питомец питомца",
		"tea \u8336\u53f6 \u7d05\u8336 홍차 الشاي чай",
		"taxi taxis cab \u6253\u8f66 タクシー 택시 تاكسي التاكسي такси",
		"commute \u901a\u52e4 출퇴근 pendolarismo التنقل",
		"flight \u822a\u73ed フライト 항공편 vuelo vol volo الرحلة рейс",
		"train \u706b\u8f66 \u96fb\u8eca 기차 tren treno القطار поезд",
		"budget \u9884\u7b97 \u4e88\u7b97 예산 presupuesto الميزانية ميزانيتي бюджет",
		"language \u8bed\u8a00 \u8a00\u8a9e 언어 idioma langue lingua اللغة لغتي язык",
		"nickname \u6635\u79f0 ニックネーム 별명 apodo surnom soprannome لقبي прозвище",
		"address \u5730\u5740 \u4f4f\u6240 주소 dirección adresse indirizzo العنوان عنواني адрес",
	} {
		canonical, _, _ := strings.Cut(group, " ")
		for word := range strings.FieldsSeq(normalizeQuery(group)) {
			topics[word] = canonical
			// Inflect only known nouns. Blindly stripping a final syllable
			// would also shorten names and unrelated Korean words.
			if first, _ := utf8.DecodeRuneInString(word); unicode.Is(unicode.Hangul, first) {
				for _, particle := range []string{"을", "를", "이", "가", "은", "는", "의", "에", "로", "으로", "와", "과"} {
					topics[word+particle] = canonical
				}
			}
		}
	}
	return topics
}()

// A standalone Han noun between Japanese particles has no bigram.
// Retain it only if it names a known topic. Ignore generic single letters.
func scanMemoryTerms(text string, visit func(string)) {
	scanTerms(text, func(term string) {
		if !informative(term) {
			return
		}
		if topic := memoryTopic[term]; topic != "" {
			term = topic
		}
		visit(term)
	})
	for word := range strings.FieldsSeq(text) {
		if word == "\u732b" || word == "\u72ac" {
			visit(memoryTopic[word])
		}
	}
}

func memoryTerms(text string) map[string]bool {
	out := make(map[string]bool)
	scanMemoryTerms(text, func(term string) { out[term] = true })
	return out
}

// When a question names a known subject, one shared verb like "drink"
// must not crowd out a relevant memory. Keep the remaining words for
// ranking more specific matches within that subject.
func missesTopic(query, matched map[string]bool) bool {
	if len(matched) != 1 {
		return false
	}
	for term := range matched {
		if memoryTopic[term] != "" {
			return false
		}
	}
	for term := range query {
		if memoryTopic[term] != "" {
			return true
		}
	}
	return false
}

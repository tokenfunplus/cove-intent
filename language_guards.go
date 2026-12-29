package intent

import (
	"regexp"
	"strings"
)

// Normalize once so cues have the same apostrophe, accent and script
// boundaries as catalog lookups. These lists are independent of the fitted weights.
type phrases []string

func newPhrases(groups ...string) phrases {
	var cues phrases
	for _, group := range groups {
		for phrase := range strings.SplitSeq(group, "|") {
			cues = append(cues, normalizeQuery(phrase))
		}
	}
	return cues
}

func (cues phrases) matches(text string) bool {
	for _, phrase := range cues {
		if mentions(text, phrase) {
			return true
		}
	}
	return false
}

var wordingCues = newPhrases(
	"how do you say|how would you say|how do i say|\u600e\u4e48\u8bf4|\u600e\u4e48\u8bb2|\u82f1\u8a33|\u4f55と\u8a00|\u4f55て\u8a00|어떻게 말",
	"cómo dirías|comment dirais|comment dire|come diresti|как перевести",
	"\u7ffb\u8a33|\u8a33して|\u8a33す|\u610f\u5473|\u8a00い\u63dbえ|どう\u8a00う|ボタン|と\u8a00われ|と\u805eかれ",
	"번역|뜻|의미|문구|버튼|라고 했|뭐라고 답",
	"traduce|traducir|traducción|significa|cómo se dice|frase|botón|dijo",
	"traduis|traduire|traduisez|traduction|signifie|veut dire|comment dit-on|bouton|a dit",
	"traduci|tradurre|traduzione|significa|come si dice|frase|pulsante|ha detto",
	"ترجم|ترجمة|معنى|يعني|كيف أقول|عبارة|زر|قال",
	"переведи|переведите|перевод|перевести|значит|означает|как сказать|фраза|кнопка|сказал",
)

// A receipt can be the subject of a report. In that position the noun
// alone is weak evidence, but an explicit expense request still counts.
var receiptSubject = regexp.MustCompile(`^(my|the|this|that|our) receipts? `)

// These phrases describe the desired output of an edit or a drawing.
// They do not cancel an action. Check other negations independently.
var backgroundFree = newPhrases(
	"without a background|without the background|\u4e0d\u8981\u80cc\u666f|\u65e0\u80cc\u666f|\u80cc\u666fなし|배경 없이",
	"sin fondo|sans arrière-plan|sans fond|senza sfondo|بدون خلفية|без фона",
)

// Require a request when "without" describes an image. A standalone
// fragment split from "I don't want ... without a background" stays declined.
var editRequests = newPhrases(
	"want|need|make|give|create|leave|keep|\u8bf7|\u5e2e|\u53ea\u7559|\u53ea\u4fdd\u7559|\u505a\u6210|して|ください|남겨|만들어",
	"quiero|déjame|haz|dame|je veux|je voudrais|donne|fais|vorrei|lascia|fammi",
	"أريد|اجعل|сделай|нужно|хочу",
)

var transparentBackground = newPhrases("transparent background|\u900f\u660e\u80cc\u666f|\u80cc\u666f\u900f\u660e|fond transparent|fondo transparente|sfondo trasparente|خلفية شفافة|прозрачный фон")
var existingBackground = newPhrases(
	"has a transparent background|had a transparent background|background is transparent",
	"\u80cc\u666f\u662f\u900f\u660e|\u80cc\u666f\u5df2\u7ecf\u900f\u660e|\u80cc\u666f\u5df2\u7ecf\u662f\u900f\u660e|\u5df2\u7ecf\u662f\u900f\u660e\u80cc\u666f|\u80cc\u666f\u672c\u6765\u5c31\u662f\u900f\u660e|\u900f\u660e\u7684\u80cc\u666f",
)
var changeBackground = newPhrases("\u53bb\u6389|\u53bb\u9664|\u79fb\u9664|\u62a0|\u6362\u6210|\u53d8\u6210|\u6539\u6210|\u505a\u6210|\u8bf7\u628a|\u5e2e\u6211|remove|cut out|make|replace|give")

// Describing an existing background or specifying a drawing's appearance
// does not request a separate background edit.
func describesBackground(text string) bool {
	return (transparentBackground.matches(text) && generatingImage(text)) ||
		(existingBackground.matches(text) && !changeBackground.matches(text))
}

func generatingImage(text string) bool {
	return capabilityCues["generate-image"].matches(text) || phrases(skillAliases["generate-image"]).matches(text)
}

var negativeEndings = newPhrases(
	"\u6ca1\u5fc5\u8981|\u6ca1\u6709\u5fc5\u8981|\u5148\u522b\u505a|\u522b\u505a|\u7121\u9700|\u5fc5\u8981はありません|\u5fc5\u8981がない|\u5fc5\u8981はない|필요가 없",
	"avoid using|avoid opening|avoid running|evita|evite|evitez|inutile de|inutile d|تجنب|нет необходимости",
	"instead of|rather than",
	"ないで|しない|しなくて|なくていい|ずに|ではなく|じゃなく|やめて|いらない",
	"지 마|지마|지 말|지말|지 않|말고|필요 없|필요없",
)

var declinedCues = map[Kind]phrases{
	App: newPhrases(
		"app|apps|\u5e94\u7528|アプリ|앱|어플|애플리케이션",
		"aplicación|aplicaciones|appli|application|applications|applicazione|applicazioni",
		"تطبيق|تطبيقات|التطبيق|التطبيقات|приложение|приложения|приложений",
	),
	Skill: newPhrases(
		"tools|skills|\u5de5\u5177|\u6280\u80fd|ツール|スキル|도구|기능",
		"herramienta|herramientas|outil|outils|strumento|strumenti",
		"أداة|أدوات|الأدوات|инструмент|инструменты|инструментов",
	),
	Memory: newPhrases(
		"memory|memories|\u8bb0\u5fc6|\u8a18\u61b6|メモリ|기억|메모리",
		"memoria|recuerdos|mémoire|souvenirs|ricordi",
		"ذاكرة|الذاكرة|الذكريات|память|памяти|воспоминания",
	),
}

// Split a contrast into two requests. Keep "without" and its equivalents
// with the declined clause, including verb endings in Japanese and Korean.
var clauseBreaks = strings.NewReplacer(
	" instead of ", ",instead of ", " rather than ", ",rather than ",
	" but ", ",", " instead ", ",", " without ", ",without ", "\u4f46\u662f", ",", "\u800c\u662f", ",",
	"ではなくて", "ではなくて,", "じゃなくて", "じゃなくて,", "ではなく", "ではなく,", "じゃなく", "じゃなく,", "ずに", "ずに,", "ないで", "ないで,",
	"말고", "말고,", "하지만", ",", "대신", ",",
	" pero ", ",", " sino ", ",", " sin ", ",sin ",
	" mais ", ",", " sans ", ",sans ", " senza ", ",senza ",
	" لكن ", ",", " ولكن ", ",", " بل ", ",", " بدون ", ",بدون ", " دون ", ",دون ",
	" но ", ",", " а ", ",", " без ", ",без ",
)

var launchPrefixes = newPhrases(
	"show me|could you open|can you open|puedes abrir|peux-tu ouvrir|pouvez-vous ouvrir|puoi aprire",
	"هل يمكنك فتح|هل تستطيع فتح|можешь открыть|можешь сейчас открыть",
	"abre|ábreme|inicia|por favor abre|abre la aplicación",
	"ouvre|ouvrez|lance|lancez|ouvre l’application",
	"apri|avvia|per favore apri|apri l’app",
	"افتح|افتح تطبيق|شغل|شغل تطبيق|من فضلك افتح",
	"открой|откройте|запусти|запустите|пожалуйста открой|открой приложение",
)

// A suffix must consume the rest of the command. An app name alone
// at the beginning of a question is not a direct launch request.
var launchSuffixes = newPhrases(
	"を\u8d77\u52d5してくれる|を\u958bいてくれる|열어 줄래|실행해 줄래",
	"を\u958bいて|を\u958bいてください|を\u8d77\u52d5|を\u8d77\u52d5して|を\u8d77\u52d5してください",
	"열어|열어줘|열어 줘|열어 주세요|열어주세요|실행해|실행해 줘|실행해줘|실행해 주세요|실행해주세요",
)

var frenchRelative = newPhrases("dont je|dont j|dont tu|dont il|dont elle|dont nous|dont vous|dont on")

// These words also occur as modifiers, abbreviations and function names.
// Remove just those uses, then check for a separate refusal in the same text.
var nonRefusals = regexp.MustCompile(`(?i)\b(?:no\.\s*\pN+|non[-‐‑]\pL+|sin\s*\(|with no\b)`)

// Text quoted as an example or as the argument to another task must not
// contribute a separate command. Match paired quotes, not contractions.
var quotedText = regexp.MustCompile(`"[^"]+"|“[^”]+”|‘[^’]+’|«[^»]+»|「[^」]+」|『[^』]+』|\x60[^\x60]+\x60|(?:^|[\s:])'[^'\n]+'`)

func outsideQuotes(raw, text string) string {
	if !strings.ContainsAny(raw, "\"“‘«「『'`") {
		return raw
	}
	return quotedText.ReplaceAllStringFunc(raw, func(quoted string) string {
		name := strings.Trim(quoted, " \t\n\r\"'“”‘’«»「」『』`")
		if requestsCopy(text, name) {
			return quoted
		}
		return " "
	})
}

// A leading request for an explanation can include strong tool vocabulary.
// Restrict this check to the beginning so a search can still ask for a topic.
func asksWhy(text string) bool {
	if strings.HasPrefix(text, "\u4e3a\u4ec0\u4e48") || strings.HasPrefix(text, "なぜ") || strings.HasPrefix(text, "どうして") {
		return true
	}
	first, rest, _ := strings.Cut(text, " ")
	switch first {
	case "why", "왜", "pourquoi", "perche", "لماذا", "почему":
		return rest != ""
	case "por":
		return strings.HasPrefix(rest, "que ")
	}
	return false
}

var requestSeparators = []string{
	" and then ", " then ", " and ", "\u7136\u540e", "\u63a5\u7740", "\u518d\u5e2e\u6211",
	"それから", "そして", "\u6b21 に", "그리고", "그다음", "그 다음",
	" y luego ", " luego ", " y ", " puis ", " ensuite ", " et ", " e poi ", " poi ", " e ",
	" ثم ", " وبعدها ", " а затем ", " затем ", " и ",
}

// A tool mentioned in the topic of a document search is not another
// request. A second explicit command is still evaluated by Suggest.
var searchIntroductions = newPhrases(
	"search my documents for|search my local files for|search the library for",
	"busca en mis documentos|busca en mis archivos|cherche dans mes documents|cherche dans mes fichiers",
	"cerca nei miei documenti|cerca nei miei file|ابحث في مستنداتي عن|найди в моих документах",
)

func searchRequest(text string) string {
	for _, intro := range searchIntroductions {
		if tail, ok := strings.CutPrefix(text, intro); ok && strings.HasPrefix(tail, " ") &&
			(asksWhy(tail[1:]) || strings.HasSuffix(intro, " for") || strings.HasSuffix(intro, " عن")) {
			for _, sep := range requestSeparators {
				if strings.Contains(tail, sep) {
					return text
				}
			}
			return intro
		}
	}
	return text
}

// A search topic or a why question ends before a separate command.
// Check raw punctuation before normalization erases the boundary. A comma
// may introduce a command after a search, but can be part of a question.
var topicEnd = regexp.MustCompile(`[.,]\s|[;!?\n\x{3002}\x{ff01}\x{ff1f}\x{ff0c}\x{ff1b}\x{060c}\x{061b}\x{061f}]`)

func topicRequests(raw, text string) (string, string) {
	search := searchRequest(text)
	why := asksWhy(text)
	if search == text && !why {
		return text, ""
	}
	boundary := topicEnd.FindStringIndex(raw)
	if boundary == nil {
		return search, ""
	}
	rest := normalizeQuery(raw[boundary[1]:])
	if rest == "" {
		return search, ""
	}
	if why {
		if strings.ContainsAny(raw[boundary[0]:boundary[1]], ",\uff0c\u060c") {
			return text, ""
		}
		return searchRequest(rest), ""
	}
	return search, rest
}

func skillRequests(raw, text string) (string, string) {
	first, second := topicRequests(raw, text)
	if second != "" || asksWhy(first) {
		return first, second
	}
	for _, sep := range requestSeparators {
		if left, right, ok := strings.Cut(first, sep); ok && left != "" && right != "" {
			return left, right
		}
	}
	return first, ""
}

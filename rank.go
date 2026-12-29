package intent

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

// A quoted instruction in a translation, label or explanation is usually
// an example, even if it contains an exact tool or app name.
func discussesWording(raw, text string) bool {
	if i := strings.IndexAny(raw, ":\uff1a"); i > 0 {
		// A translation prompt may introduce an unquoted command.
		prefix := normalizeQuery(raw[:i])
		if mentions(prefix, "translate") || mentions(prefix, "\u7ffb\u8bd1") || wordingCues.matches(prefix) {
			return true
		}
	}
	if strings.Count(raw, "'") < 2 && !strings.ContainsAny(raw, "\"\u201c\u201d\u2018\u201e\u00ab\u00bb\u300c\u300d\u300e\u300f`") {
		return false
	}
	for _, cue := range []string{
		"translate", "translation", "phrase", "wording", "label", "reword", "rephrase", "button", "meaning", "reply", "respond", "said", "asked",
		"\u600e\u4e48\u56de", "\u56de\u590d", "\u56de\u7b54", "\u56de\u5e94", "\u4ed6\u8bf4", "\u5979\u8bf4", "\u540c\u4e8b\u8bf4", "\u5bf9\u65b9\u8bf4", "\u63d0\u5230",
		"\u7ffb\u8bd1", "\u8fd9\u53e5\u8bdd", "\u8fd9\u4e2a\u8bcd", "\u6587\u6848", "\u63aa\u8f9e", "\u6309\u94ae", "\u6539\u5199", "\u4ec0\u4e48\u610f\u601d",
	} {
		if mentions(text, cue) {
			return true
		}
	}
	return wordingCues.matches(text)
}

func negated(raw, text string) bool {
	if mentions(text, "no") || mentions(text, "non") || mentions(text, "sin") {
		// Ignore abbreviations, hyphenated modifiers and the sine function.
		// Preserve separate refusals that occur elsewhere in the same clause.
		text = normalizeQuery(nonRefusals.ReplaceAllString(raw, " "))
	}
	for _, edit := range backgroundFree {
		if mentions(text, edit) && (editRequests.matches(text) || generatingImage(text)) {
			text = strings.ReplaceAll(text, edit, " ")
		}
	}
	for _, phrase := range []string{
		"don t", "never", "without", "no need", "not", "stop suggesting",
		"\u4e0d\u8981", "\u4e0d\u7528", "\u522b\u7528", "\u4e0d\u60f3", "\u4e0d\u9700\u8981", "\u65e0\u9700", "\u522b\u6253\u5f00", "\u522b\u518d", "\u522b\u5e2e", "\u522b\u7ed9", "\u522b\u8bb0", "\u522b\u753b", "\u522b\u628a", "\u4e0d\u5fc5", "\u7981\u6b62",
	} {
		if mentions(text, phrase) {
			return true
		}
	}
	// French "dont" before a subject is a relative pronoun.
	if mentions(text, "dont") && !frenchRelative.matches(text) {
		return true
	}
	// French "ne ... plus" and "ne ... ni" can also use an elided prefix.
	if (mentions(text, "ne") || mentions(text, "n")) &&
		(mentions(text, "plus") || mentions(text, "ni") || mentions(text, "aucun") || mentions(text, "aucune")) {
		return true
	}
	// Most negations are whole words. Only suffixes can be attached to
	// the verb, e.g. Korean polite and informal prohibitions.
	for word := range strings.FieldsSeq(text) {
		switch word {
		case "no", "non", "sin", "ни", "nunca", "pas", "jamais", "sans", "senza",
			"لا", "ولا", "لن", "بدون", "دون", "не", "никогда", "без":
			return true
		}
	}
	return negativeEndings.matches(text)
}

// Keep positive clauses usable when a user declines a related task. Do not
// feed the original query's semantic matches back into this filtered request.
func clauses(raw, text string) (requested, declined string) {
	if !negated(raw, text) {
		return text, ""
	}
	var yes, no []string
	split := clauseBreaks.Replace(strings.ToLower(raw))
	// Italian "ma" also means "my" in French.
	if mentions(text, "non") || mentions(text, "senza") {
		split = strings.ReplaceAll(split, " ma ", ",")
	}
	for _, clause := range strings.FieldsFunc(split, func(c rune) bool {
		return strings.ContainsRune(",;.!?\n\uff0c\uff1b\u3002\uff01\uff1f\u3001\u060c\u061b\u061f", c)
	}) {
		if text := normalizeQuery(clause); negated(clause, text) {
			no = append(no, text)
		} else if text != "" {
			yes = append(yes, text)
		}
	}
	// In Russian "open not X, but Y", the launch verb is shared.
	// Carry it over only for an explicit contrast with one positive clause.
	if len(yes) == 1 && len(no) == 1 && strings.Contains(text, " а ") {
		if verb, _, ok := strings.Cut(no[0], " не "); ok && slices.Contains(launchPrefixes, verb) {
			return verb + " " + yes[0], no[0]
		}
	}
	return strings.Join(yes, " "), strings.Join(no, " ")
}

func declinesKind(text string, kind Kind) bool {
	return declinedCues[kind].matches(text)
}

// Ordinary framing words aren't by themselves evidence for a specific item.
// They remain available to the classifier as contextual features.
func informative(term string) bool {
	switch term {
	case "i", "me", "my", "the", "this", "that", "a", "an", "is", "am", "to", "and", "or", "from", "for", "of", "in",
		"it", "on", "by", "with", "as", "if", "be", "are", "was", "what", "when", "why",
		"how", "can", "you", "your", "could", "would", "will", "do", "does", "please",
		"help", "about", "out", "up", "at", "today", "more", "get", "make", "open", "find", "choose",
		"use", "show", "tell", "like", "want", "prefer", "favorite", "preferred", "remember", "usual",
		"saved", "memory", "app", "apps", "local", "usually", "previous", "normally", "regular", "always",
		"\u8fd9\u5f20", "\u90a3\u5f20", "\u6211\u7684", "\u4f60\u7684", "\u8bf7\u5e2e", "\u5e2e\u6211", "\u6211\u60f3", "\u4ec0\u4e48",
		"\u559c\u6b22", "\u8bb0\u5f97", "\u4e4b\u524d", "\u504f\u597d", "\u6253\u5f00", "\u5e94\u7528",
		"\u4e00\u4e0b", "\u600e\u4e48", "\u4eca\u5929", "\u5e2e\u5fd9", "\u53ef\u4ee5", "\u8fd9\u4e2a",
		"\u9700\u8981", "\u4f7f\u7528", "\u8f6c\u6587", "\u6211\u559c", "\u4f60\u8fd8",
		"\u8fd8\u8bb0", "\u7684\u662f", "\u53eb\u4ec0":
		return false
	}
	_, size := utf8.DecodeRuneInString(term)
	return len(term) > size && !framingWords[term]
}

func relevantTerms(tokens []string) map[string]bool {
	relevant := make(map[string]bool)
	for _, t := range tokens {
		if informative(t) {
			relevant[t] = true
		}
	}
	return relevant
}

// Evidence comes only from the supplied catalog, never from learned labels
// alone. In particular, a request for a memory cannot surface arbitrary facts.
func lexical(query string, termsInQuery map[string]bool, item Candidate, partial bool) float64 {
	matches := make(map[string]bool)
	record := func(term string) {
		if termsInQuery[term] {
			matches[term] = true
		}
	}
	collect := func(normal string) { scanTerms(normal, record) }
	if item.Kind != Memory {
		name := normalizeQuery(item.Name)
		if query == name || (partial && mentionsName(query, name)) {
			return 1
		}
		collect(name)
		for _, example := range slices.Concat(item.SuggestFor, item.Examples) {
			cue := normalizeQuery(example)
			// A complete example is as strong as a name. Manual search
			// must also find new apps outside the training vocabulary.
			if query == cue {
				return 1
			}
			if partial && cue != name && mentions(query, cue) {
				return 0.97
			}
			collect(cue)
		}
		aliasScore := func(id string, aliases []string) float64 {
			if len(aliases) == 0 {
				return 0
			}
			if slices.Contains(capabilityCues[id], query) || slices.Contains(aliases, query) {
				return 1
			}
			if !partial {
				return 0
			}
			for _, cue := range aliases {
				if (cue == "receipt" || cue == "receipts") && receiptSubject.MatchString(query) {
					continue
				}
				if mentions(query, cue) {
					return 0.9
				}
				collect(cue)
			}
			if matchesCapability(id, query) {
				return 0.9
			}
			return 0
		}
		var score float64
		switch item.Kind {
		case Skill:
			score = aliasScore(item.ID, skillAliases[item.ID])
		case App:
			for _, action := range item.Actions {
				score = max(score, aliasScore(action, actionAliases[action]))
			}
		}
		if score != 0 {
			return score
		}
		collect(normalizeQuery(item.Description))
	} else {
		scanMemoryTerms(normalizeQuery(item.Description), record)
		if missesTopic(termsInQuery, matches) {
			return 0
		}
	}
	// Covering all content words is strong evidence. For a short saved
	// fact even a single topic can suffice, such as a pet or project name.
	if len(matches) > 0 && len(matches) == len(termsInQuery) && (item.Kind == Memory || len(matches) > 1) {
		return 1
	}
	if !partial {
		return 0
	}
	switch n := len(matches); n {
	case 0:
		return 0
	case 1:
		if item.Kind == Memory {
			return 0.80
		}
		return 0.32
	default:
		return min(0.96, 0.72+0.05*float64(n))
	}
}

// A direct launch request can name a newly installed copy the classifier
// has never seen. Require a complete name at the start of the command.
func requestsCopy(text, name string) bool {
	name = normalizeQuery(name)
	if name == "" {
		return false
	}
	for _, verb := range []string{"open ", "launch ", "bring up ", "please open ", "please launch ", "please bring up ", "\u6253\u5f00", "\u542f\u52a8", "\u5e2e\u6211\u6253\u5f00", "\u7528"} {
		if rest, ok := strings.CutPrefix(text, verb); ok {
			rest = strings.TrimSpace(rest)
			return rest == name || strings.HasPrefix(rest, name+" ")
		}
	}
	for _, verb := range launchPrefixes {
		if rest, ok := strings.CutPrefix(text, verb); ok && strings.HasPrefix(rest, " ") {
			rest = rest[1:]
			if rest == name || strings.HasPrefix(rest, name+" ") {
				return true
			}
		}
	}
	if suffix, ok := strings.CutPrefix(text, name); ok {
		suffix = strings.TrimSpace(suffix)
		// Korean object particles may be attached to the app name.
		if rest, ok := strings.CutPrefix(suffix, "을"); ok {
			suffix = strings.TrimSpace(rest)
		} else if rest, ok := strings.CutPrefix(suffix, "를"); ok {
			suffix = strings.TrimSpace(rest)
		}
		return slices.Contains(launchSuffixes, suffix)
	}
	return false
}

// Rank returns at most two candidates of each kind. Scores blend independent
// intent predictions with catalog evidence and are not confidence estimates.
// Optional semantic keys are "<kind>:<id>" and values are cosine similarities.
func (m *Model) Rank(query string, catalog []Candidate, semantic map[string]float64) []Match {
	return m.rank(query, catalog, semantic, false)
}

// SuppressesSuggestions reports an explicit "ordinary chat" correction, not
// an uncertain prediction. The composer also uses it for local task buttons.
func (m *Model) SuppressesSuggestions(query string) bool {
	labels, ok := m.corrections[normalizeQuery(query)]
	return ok && labels == (weights{})
}

// Suggest is the conservative, lexical-only mode for inline recommendations.
// It requires both a relevant item and support from the learned classifier.
func (m *Model) Suggest(query string, catalog []Candidate) []Match {
	matches := m.rank(query, catalog, nil, true)
	// A tie between two tools can be intentional when each is named in
	// its own request. Never disambiguate duplicate App copies this way.
	normalized := normalizeQuery(query)
	left, right := skillRequests(query, normalized)
	if right == "" {
		return matches
	}
	if _, corrected := m.corrections[normalized]; corrected || negated(query, normalized) || discussesWording(query, normalized) || outsideQuotes(query, normalized) != query {
		return matches
	}
	var skills []Candidate
	for _, item := range catalog {
		if item.Kind == Skill {
			skills = append(skills, item)
		}
	}
	a, b := m.rank(left, skills, nil, true), m.rank(right, skills, nil, true)
	if len(a) == 1 && len(b) == 1 && a[0].ID != b[0].ID {
		other := slices.DeleteFunc(matches, func(match Match) bool { return match.Kind == Skill })
		return append(other, a[0], b[0])
	}
	return matches
}

func (m *Model) rank(query string, catalog []Candidate, semantic map[string]float64, inline bool) []Match {
	normalized := normalizeQuery(query)
	labels, corrected := m.corrections[normalized]
	if !corrected {
		outer := outsideQuotes(query, normalized)
		if outer != query {
			normalized = normalizeQuery(outer)
			semantic = nil
		}
		if discussesWording(query, normalized) {
			return nil
		}
		query = outer
	}
	raw := query
	query, declined := clauses(query, normalized)
	if query == "" {
		return nil
	}
	var excluded map[string]bool
	if declined != "" {
		semantic = nil
		excluded = relevantTerms(terms(declined))
	}
	if !corrected {
		if declined != "" {
			// The raw text still contains the refused clause.
			raw = ""
		}
		if request, next := topicRequests(raw, query); request != query {
			query = request
			if next != "" {
				query += " " + next
			}
			semantic = nil
		}
	}
	tokens := terms(query)
	// The original weights rely on lexical evidence for three-word
	// lookups such as "OCR this receipt". Keep this exception local to v1.
	shortLookup := len(tokens) <= 2 || (m.legacy && len(tokens) == 3)
	relevant := relevantTerms(tokens)
	if !corrected {
		labels = m.predict(append(tokens, ""))
	}
	explanation := !corrected && asksWhy(query)
	var matches []Match
	var topics, excludedTopics map[string]bool
	for _, c := range catalog {
		index := slices.Index(kinds[:], c.Kind)
		if index < 0 || c.ID == "" || (corrected && labels[index] == 0) {
			continue
		}
		if explanation && c.Kind != Memory && normalizeQuery(c.Name) != query {
			continue
		}
		if !corrected && c.Kind == Skill && c.ID == "remove-background" && describesBackground(query) {
			continue
		}
		intent := labels[index]
		if c.Kind == App && !corrected {
			// A new domain can supply its own examples. Only complete, specific
			// requests bypass the classifier, never loose keyword matches.
			if requestsCopy(query, c.Name) || (len(relevant) >= 2 && declined == "" &&
				slices.ContainsFunc(c.SuggestFor, func(example string) bool { return normalizeQuery(example) == query })) {
				intent = 1
			}
		}
		supported := intent >= 0.40
		if inline && !supported {
			continue
		}
		words, unwanted := relevant, excluded
		if c.Kind == Memory {
			if topics == nil {
				topics = memoryTerms(query)
				if declined != "" {
					excludedTopics = memoryTerms(declined)
				}
			}
			words, unwanted = topics, excludedTopics
		}
		if declined != "" && (declinesKind(declined, c.Kind) || lexical(declined, unwanted, c, true) >= 0.80) {
			continue
		}
		var similarity float64
		if semantic != nil {
			similarity = semantic[string(c.Kind)+":"+c.ID]
		}
		validSimilarity := similarity >= 0.65 && similarity <= 1.000001
		// Manual search also accepts short keyword lookups. In a longer
		// sentence without a corresponding intent, a passing mention of a
		// name or alias is insufficient. Keep full matches and semantic
		// retrieval available for terms unknown to the classifier.
		evidence := lexical(query, words, c, supported || validSimilarity || shortLookup)
		if corrected && evidence > 0 {
			evidence = max(0.80, evidence)
		}
		// Ignore weak or invalid cosines. Strong semantic matches can bridge
		// languages. Agreement with the lexical match adds a small boost.
		if validSimilarity {
			evidence = min(1, max(evidence, similarity/0.90)+0.1*min(evidence, similarity))
		}
		// Full catalog evidence clears the cutoff on its own. A learned
		// label by itself never does, even with an explicit correction.
		score := 0.6*evidence + 0.4*intent
		// An explicit alias or name can support a short request. A looser
		// lexical match also needs a stronger intent signal.
		if inline && (evidence < 0.80 || (evidence < 0.90 && intent < 0.50)) {
			continue
		}
		if score >= 0.60 {
			matches = append(matches, Match{c.Kind, c.ID, score})
		}
	}
	slices.SortFunc(matches, func(a, b Match) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID))
	})
	// Inline tools must have a clear winner. All equally strong App
	// matches belong in the chooser, even if more than two copies tie.
	var bestApp, bestSkill float64
	var tiedSkills bool
	if inline {
		for _, match := range matches {
			switch match.Kind {
			case App:
				bestApp = max(bestApp, match.Score)
			case Skill:
				if bestSkill == 0 {
					bestSkill = match.Score
				} else if bestSkill == match.Score {
					tiedSkills = true
				}
			}
		}
	}
	counts := map[Kind]int{}
	top := matches[:0]
	for _, match := range matches {
		if inline && match.Kind == App {
			if match.Score == bestApp {
				top = append(top, match)
			}
			continue
		}
		if inline && match.Kind == Skill && (counts[Skill] != 0 || tiedSkills) {
			continue
		}
		if counts[match.Kind] < 2 {
			top = append(top, match)
			counts[match.Kind]++
		}
	}
	return top
}

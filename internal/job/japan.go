package job

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Japan is where people ask how much of the language they need.
const Japan = "Japan"

// How much Japanese a job needs, the least first. Empty: not said.
const (
	NoJapanese   = "none"
	SomeJapanese = "some" // enough for a conversation
	GoodJapanese = "good" // at work, or as a native
)

// What a job says about people who come from abroad. Empty: nothing.
const (
	Helps  = "yes" // a visa, or the move
	Refuse = "no"  // only people who live or may work there already
)

var (
	sentence = regexp.MustCompile(`[\n。;]+|\.\s+`)
	needless = regexp.MustCompile(
		`(?i)\bno japanese\b|japanese (language )?(skills? |ability |proficiency )?(is |are )?(not|isn.t|never) (strictly )?(required|necessary|needed|mandatory|a must)|(not?|don.t|without) (need|require|speak|speaking|have to speak)\w* (any )?japanese|zero japanese|日本語(力|能力|スキル)?(は|が)?(不要|不問|必要ありません)`,
	)
	either = regexp.MustCompile(
		`(?i)(english( language)?( skills?)? or japanese|japanese or english|english and/or japanese|japanese and/or english|日本語(または|もしくは|か|or)英語|英語(または|もしくは|か|or)日本語)`,
	)
	bonus = regexp.MustCompile(
		`(?i)\b(plus|bonus|nice.to.have|preferred|preferable|advantage\w*|beneficial|desirable|welcome|helpful|optional|good.to.have|not required)\b|歓迎|尚可|望ましい|あれば|任意`,
	)
	fluent = regexp.MustCompile(
		`(?i)\b(native|fluen\w+|business|proficien\w+|professional|advanced|excellent|strong|bilingual|n1|n2|b2|c1|c2)\b|ネイティブ|ビジネス|母国語|母語|流暢|堪能`,
	)
	talk      = regexp.MustCompile(`(?i)\b(conversation\w*|basic|daily|n3|n4|n5|b1|a2)\b|日常会話|会話レベル`)
	demand    = regexp.MustCompile(`必須|求められ`)
	asksFor   = regexp.MustCompile(`(?i)\b(require\w*|must|need\w*|ability|able to|skills?|speak\w*|communicat\w*|level)\b|必須|レベル|できる`)
	aLanguage = regexp.MustCompile(
		`(?i)japanese (government|market|compan\w+|law|labou?r|yen|follows|business(es)?|customers?|clients?|users?|public|holidays?|industr\w+|enterprises?|version|text|lessons?|class\w*|course\w*|language (lessons?|class\w*|training|support|stud\w+))|(follows|below|written) in japanese|(learn|study)\w* japanese|range of japanese[^.\n]*|日本語(学習|レッスン|研修)`,
	)
	extras = regexp.MustCompile(`(?i)nice.to.have|preferred|bonus|plus|good to have|desirable|歓迎|尚可`)
	musts  = regexp.MustCompile(`(?i)require|must|minimum|qualification|what you|who you|you have|language|必須|応募資格|語学`)

	refuses = regexp.MustCompile(
		`(?i)(unable|not able|cannot|can.t|can not|do not|don.t|not|won.t|no) [^.\n]{0,40}(visa|relocat|sponsor)|(visa|relocat|sponsor)\w*[^.\n]{0,40}\b(not|unavailable|n.t) |without (visa |the need for )?sponsor|resid(e|ency|ing|ents?) (in|of) japan[^.\n]{0,20}(only|required)|(only|must)[^.\n]{0,40}resid(e|ing|ents?) (in|of) japan|must (already )?(have|hold) [^.\n]{0,40}(right to work|work (permit|authori[sz]ation|visa)|valid visa)`,
	)
	helps = regexp.MustCompile(
		`(?i)visa\W{0,3}(and |& |/ ?|or )?(relocation )?(sponsor|support|assist|help|application)|(sponsor|support|assist|help|provide|offer|cover)\w*[^.\n]{0,40}\bvisas?\b|relocation\W{0,3}(and |& |/ ?|or )?(visa )?(support|assist|package|allowance|bonus|help|budget|cost|expens|benefit|is available)|(support|assist|help|offer|provide|cover)\w*[^.\n]{0,40}\brelocat|apply from abroad|ビザ(の)?(サポート|支援|取得|発給|スポンサー)|就労ビザ[^\n]{0,10}(支援|サポート)`,
	)
)

// Japanese is how much of the language an offer asks for. What it only likes to
// see doesn't count, and what it asks for in one of two languages neither.
func Japanese(text string) string {
	level, none, wish := 0, false, false
	for _, s := range sentence.Split(text, -1) {
		s = strings.TrimSpace(s)
		listed := strings.HasPrefix(s, "-") || strings.HasPrefix(s, "–") || strings.HasPrefix(s, "・") || strings.HasPrefix(s, "*") || strings.HasPrefix(s, "•")
		if s == "" {
			continue
		}
		if !listed && len([]rune(s)) < 60 && !strings.Contains(strings.ToLower(s), "japanese") && !strings.Contains(s, "日本語") &&
			(extras.MatchString(s) || musts.MatchString(s)) {
			wish = extras.MatchString(s) // the title of a list, or as good as one
		}
		if !strings.Contains(strings.ToLower(s), "japanese") && !strings.Contains(s, "日本語") {
			continue
		}
		switch rest := aLanguage.ReplaceAllString(s, " "); {
		case needless.MatchString(s):
			none = true
		case !strings.Contains(strings.ToLower(rest), "japanese") && !strings.Contains(rest, "日本語"):
		case demand.MatchString(rest) && fluent.MatchString(rest):
			level = 2
		case either.MatchString(rest), bonus.MatchString(rest), wish && (fluent.MatchString(rest) || talk.MatchString(rest)):
			none = true
		case fluent.MatchString(rest):
			level = 2
		case talk.MatchString(rest):
			level = max(level, 1)
		case asksFor.MatchString(rest):
			level = max(level, 1)
		}
	}
	switch {
	case level == 2:
		return GoodJapanese
	case level == 1:
		return SomeJapanese
	case none:
		return NoJapanese
	case inJapanese(text):
		return GoodJapanese
	}
	return ""
}

// inJapanese tells whether an offer is only in Japanese.
func inJapanese(text string) bool {
	japanese, latin := 0, 0
	for _, r := range text {
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han):
			japanese++
		case unicode.IsLetter(r):
			latin++
		}
	}
	return japanese > 200 && japanese > latin
}

// Abroad is what an offer says about people who come from another country. A
// refusal counts more: the help is then for somebody else.
func Abroad(text string) string {
	switch {
	case refuses.MatchString(text):
		return Refuse
	case helps.MatchString(text):
		return Helps
	}
	return ""
}

// far fills in what the text says about the language and the move.
func (j *Job) far() {
	if j.Abroad == "" {
		j.Abroad = Abroad(j.Text)
	}
	if j.Japanese == "" && slices.Contains(j.Places, Japan) {
		j.Japanese = Japanese(j.Title + "\n" + j.Text)
	}
}

// speaks tells whether the job fits someone who knows this much Japanese.
func (j Job) speaks(most string) bool {
	switch most {
	case NoJapanese:
		return j.Japanese == "" || j.Japanese == NoJapanese
	case SomeJapanese:
		return j.Japanese != GoodJapanese
	}
	return true
}

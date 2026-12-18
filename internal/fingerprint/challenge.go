package fingerprint

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"strings"
)

//go:embed languages.json
var languagesJSON []byte

// Challenge is one probe: a prompt asking for a set number of random integers
// and the expected count the reply is scored against.
type Challenge struct {
	ID            string `json:"id"`
	ExpectedCount int    `json:"expected_count"`
	Prompt        string `json:"prompt"`
}

type languageTemplate struct {
	Space      string   `json:"space"`
	Openings   []string `json:"openings"`
	Actions    []string `json:"actions"`
	Request    string   `json:"request"` // contains {action} and {count}
	Rules      string   `json:"rules"`
	Endings    []string `json:"endings"`
	Separators []string `json:"separators"`
	Start      string   `json:"start"`
}

var languages map[string]languageTemplate

func loadLanguages() map[string]languageTemplate {
	if languages != nil {
		return languages
	}
	var m map[string]languageTemplate
	if err := json.Unmarshal(languagesJSON, &m); err != nil {
		panic("fingerprint: invalid languages.json: " + err.Error())
	}
	languages = m
	return m
}

var languageOrder = []string{"zh", "en", "ja", "ko", "fr", "ru", "de", "es", "pt", "it", "vi"}

// GenerateChallenges builds count challenges with distinct expected counts
// drawn from 292..332, matching the upstream generator's range and template
// variety.
func GenerateChallenges(count int) []Challenge {
	if count < 1 {
		count = 1
	}
	if count > 41 {
		count = 41
	}
	langs := loadLanguages()
	available := make([]int, 0, 41)
	for n := 292; n <= 332; n++ {
		available = append(available, n)
	}
	out := make([]Challenge, 0, count)
	for i := 0; i < count; i++ {
		pick := randInt(len(available))
		length := available[pick]
		available = append(available[:pick], available[pick+1:]...)
		lang := orderLanguage(langs, i)
		action := lang.Actions[randInt(len(lang.Actions))]
		request := strings.ReplaceAll(strings.ReplaceAll(lang.Request, "{action}", action), "{count}", itoa(length))
		parts := []string{
			lang.Openings[randInt(len(lang.Openings))],
			request,
			lang.Rules,
			lang.Endings[randInt(len(lang.Endings))],
			lang.Separators[randInt(len(lang.Separators))],
			lang.Start,
		}
		out = append(out, Challenge{
			ID:            "probe-" + itoa(i+1) + "-" + randomHex(8),
			ExpectedCount: length,
			Prompt:        strings.Join(parts, lang.Space),
		})
	}
	return out
}

// orderLanguage picks a language per challenge, rotating through the upstream
// order with a random offset so a single round still varies.
func orderLanguage(langs map[string]languageTemplate, _ int) languageTemplate {
	// The upstream chooses uniformly at random per challenge; keep that but
	// guard against a language missing from the embedded table.
	for attempt := 0; attempt < 16; attempt++ {
		name := languageOrder[randInt(len(languageOrder))]
		if l, ok := langs[name]; ok {
			return l
		}
	}
	for _, n := range languageOrder {
		if l, ok := langs[n]; ok {
			return l
		}
	}
	return languageTemplate{}
}

func randInt(n int) int {
	if n <= 0 {
		return 0
	}
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0
	}
	v := int(b[0])<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3])
	if v < 0 {
		v = -v
	}
	return v % n
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return strings.Repeat("0", n*2)
	}
	return hex.EncodeToString(b)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

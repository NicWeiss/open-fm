package covers

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// (Deluxe Edition), [Remastered 2011] ... are not a part of the name
	editionPattern = regexp.MustCompile(`(?i)\s*[\(\[][^\)\]]*(deluxe|edition|remaster|version|expanded|anniversary|bonus|explicit)[^\)\]]*[\)\]]`)
	suffixPattern  = regexp.MustCompile(`(?i)\s*-\s*(single|ep)$`)
	// "A, B", "A & B", "A feat. B": the first artist is enough
	artistSplit = regexp.MustCompile(`(?i)\s*(,|&|\bfeat\.?|\bft\.?|\bfeaturing\b|/)\s*`)
)

// Normalize prepares a name for the comparison.
func Normalize(value string) string {
	value = editionPattern.ReplaceAllString(value, "")
	value = suffixPattern.ReplaceAllString(value, "")
	value = strings.ToLower(value)

	var builder strings.Builder
	space := false
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			space = false
		} else if !space && builder.Len() > 0 {
			builder.WriteByte(' ')
			space = true
		}
	}

	return strings.TrimSpace(builder.String())
}

// ratio is the similarity of two strings (0..1) by the Levenshtein distance.
func ratio(a string, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 && len(rb) == 0 {
		return 1
	}

	previous := make([]int, len(rb)+1)
	current := make([]int, len(rb)+1)
	for j := range previous {
		previous[j] = j
	}

	for i := 1; i <= len(ra); i++ {
		current[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			current[j] = min(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
		}
		previous, current = current, previous
	}

	return 1 - float64(previous[len(rb)])/float64(max(len(ra), len(rb)))
}

// compact removes the spaces: "Sub-Urban Tribe" is "Suburban Tribe".
func compact(value string) string {
	return strings.ReplaceAll(value, " ", "")
}

// SameTitle compares the names of the albums.
func SameTitle(a string, b string) bool {
	a, b = Normalize(a), Normalize(b)
	if a == "" || b == "" {
		return false
	}
	if a == b || compact(a) == compact(b) {
		return true
	}

	// "Signals" and "Signals (Live)" are the same, but "Up" is not "Given Up"
	short, long := a, b
	if len([]rune(short)) > len([]rune(long)) {
		short, long = long, short
	}
	if len([]rune(short)) >= 5 && strings.HasPrefix(long, short+" ") {
		return true
	}

	return ratio(a, b) >= 0.85
}

var (
	romans = map[string]string{"ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9", "x": "10"}
	// the words of the soundtrack names which are written differently everywhere
	noise = map[string]bool{
		"original": true, "soundtrack": true, "ost": true, "score": true, "music": true, "from": true, "the": true,
		"game": true, "video": true, "motion": true, "picture": true, "television": true, "tv": true, "series": true,
	}
)

// relaxedWords normalizes the name for the soft comparison.
func relaxedWords(value string) string {
	words := make([]string, 0)
	for _, word := range strings.Fields(Normalize(value)) {
		if digit, ok := romans[word]; ok {
			word = digit
		}
		if !noise[word] {
			words = append(words, word)
		}
	}

	return strings.Join(words, " ")
}

// SimilarTitle is the relaxed comparison of the second pass: one name
// contains the other, most of the words are common or the names are close.
func SimilarTitle(a string, b string) bool {
	if SameTitle(a, b) {
		return true
	}

	a, b = relaxedWords(a), relaxedWords(b)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}

	ca, cb := compact(a), compact(b)
	if len([]rune(ca)) > len([]rune(cb)) {
		ca, cb = cb, ca
	}
	if len([]rune(ca)) >= 4 && strings.Contains(cb, ca) {
		return true
	}

	wordsA, wordsB := strings.Fields(a), strings.Fields(b)
	set := make(map[string]bool, len(wordsA))
	for _, word := range wordsA {
		set[word] = true
	}
	common := 0
	union := len(set)
	seen := map[string]bool{}
	for _, word := range wordsB {
		if seen[word] {
			continue
		}
		seen[word] = true
		if set[word] {
			common++
		} else {
			union++
		}
	}
	if union > 0 && float64(common)/float64(union) >= 0.5 {
		return true
	}

	return ratio(a, b) >= 0.7
}

// artists splits "A, B feat. C" into the artists.
func artists(value string) []string {
	result := []string{value}
	for _, part := range artistSplit.Split(value, -1) {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}

	return result
}

// SameArtist compares the artists: one common artist is enough,
// "Ben Foster & Murray Gold" matches "Murray Gold".
func SameArtist(a string, b string) bool {
	for _, x := range artists(a) {
		for _, y := range artists(b) {
			if SameTitle(x, y) {
				return true
			}
		}
	}

	return false
}

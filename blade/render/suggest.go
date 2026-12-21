package render

import "strings"

// fileLister is the part of vfs.FS that lists files. A renderer's fs that
// cannot list (some unit tests hand it a bare reader) simply offers no hint.
type fileLister interface {
	List(prefix string) []string
}

// suggestMaxDistance is how many letters a tag may be off by and still be
// offered as what was meant: <LayoutMain> for <LayoutsMain> is one.
const suggestMaxDistance = 2

// nearestComponent names the component tag of the site's that is spelled
// closest to tag, when one is within suggestMaxDistance letters (case aside),
// or "" when none is. Only runs for a component that was not found, so the
// walk of the components folder costs nothing on a page that renders.
func nearestComponent(files []string, componentsRoot, tag string) string {
	want := strings.ToLower(tag)
	best, bestDist := "", suggestMaxDistance+1
	for _, file := range files {
		name := componentTagOf(strings.TrimPrefix(file, componentsRoot))
		if name == "" {
			continue
		}
		d := editDistance(want, strings.ToLower(name))
		if d == 0 {
			return "" // the same tag: its trouble is not the spelling
		}
		if d < bestDist {
			best, bestDist = name, d
		}
	}
	return best
}

// componentTagOf turns a component file, relative to the components folder,
// into the tag that names it: layouts/main.html is LayoutsMain and
// sections/feature-list.blade.php is SectionsFeatureList.
func componentTagOf(rel string) string {
	switch {
	case strings.HasSuffix(rel, ".blade.php"):
		rel = strings.TrimSuffix(rel, ".blade.php")
	case strings.HasSuffix(rel, ".html"):
		rel = strings.TrimSuffix(rel, ".html")
	default:
		return ""
	}
	var b strings.Builder
	for _, word := range strings.FieldsFunc(rel, func(r rune) bool { return r == '/' || r == '-' }) {
		b.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	return b.String()
}

// editDistance is the Levenshtein distance between two short ASCII strings.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

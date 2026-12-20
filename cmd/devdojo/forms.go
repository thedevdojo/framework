package main

import (
	"encoding/json"
	"html"
	"regexp"
	"sort"
	"strings"

	"github.com/thedevdojo/framework/blade/render"
	"github.com/thedevdojo/framework/site"
	"github.com/thedevdojo/framework/vfs"
)

// emptyForm is the tag a form renders to (<FormContact />), with nothing in
// it: what DevDojo draws the form into when it hands the page out.
var emptyForm = regexp.MustCompile(`(?i)(<form\b(?:"[^"]*"|[^">])*?\s` + render.FormAttribute + `="([a-z][a-z0-9-]*)"(?:"[^"]*"|[^">])*>)\s*(</form>)`)

// withFormPreviews puts a box where each form will be, so a page looked at on
// this machine shows that a form is there rather than a blank. The form itself
// is drawn by DevDojo.
func withFormPreviews(page string, files vfs.FS, layout site.Layout) string {
	if !strings.Contains(page, render.FormAttribute) {
		return page
	}
	return emptyForm.ReplaceAllStringFunc(page, func(tag string) string {
		m := emptyForm.FindStringSubmatch(tag)
		path := layout.Forms() + m[2] + ".json"
		raw, ok := files.Read(path)
		if !ok {
			return tag
		}
		name := m[2]
		var form struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(raw, &form) == nil && strings.TrimSpace(form.Name) != "" {
			name = form.Name
		}
		return m[1] + `<div style="padding:2rem;border:1px dashed currentColor;border-radius:.5rem;text-align:center;opacity:.6">` +
			`<strong>` + html.EscapeString(name) + `</strong><br>This form shows here on DevDojo (` + html.EscapeString(path) + `)</div>` + m[3]
	})
}

// formsIn lists the forms the pages of a build show, each once.
func formsIn(pages map[string]string) []string {
	seen := map[string]bool{}
	for _, page := range pages {
		for _, m := range emptyForm.FindAllStringSubmatch(page, -1) {
			seen[m[2]] = true
		}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

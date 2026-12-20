package main

import (
	"strings"
	"testing"

	"github.com/thedevdojo/framework/site"
	"github.com/thedevdojo/framework/vfs"
)

func TestAFormShowsABoxWhileServing(t *testing.T) {
	files := vfs.Mem{"src/forms/contact.json": `{"name":"Say <Hi>"}`, "src/pages/index.html": "x"}
	got := withFormPreviews(`<p>a</p><form class="x>y" data-design="contact"></form><form data-design="gone"></form><form data-design="contact"><input></form>`, files, site.Detect(files))
	if strings.Count(got, "This form shows here") != 1 || !strings.Contains(got, "Say &lt;Hi&gt;") {
		t.Errorf("got %s", got)
	}
	if !strings.Contains(got, `<form data-design="gone"></form><form data-design="contact"><input></form>`) {
		t.Errorf("a form with no file, or with something in it, was changed: %s", got)
	}
}

func TestABuildNamesItsForms(t *testing.T) {
	got := formsIn(map[string]string{"a": `<form data-design="b"></form>`, "b": `<form data-design="a"></form><form data-design="b"></form>`})
	if strings.Join(got, ",") != "a,b" {
		t.Errorf("got %v", got)
	}
}

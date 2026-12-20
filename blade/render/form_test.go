package render

import (
	"reflect"
	"strings"
	"testing"

	"github.com/thedevdojo/framework/vfs"
)

func TestAFormTagRendersTheTagItsFormIsDrawnInto(t *testing.T) {
	site := func(page string, more map[string]string) map[string]string {
		files := map[string]string{
			"src/pages/index.html":         page,
			"src/forms/contact.json":       `{"v":1}`,
			"src/forms/quote-request.json": `{"v":1}`,
			"src/forms/top-10.json":        `{"v":1}`,
			"src/data/site.json":           `{"look":"a \"b\" <c>"}`,
		}
		for p, body := range more {
			files[p] = body
		}
		return files
	}
	for _, c := range []struct {
		name, page, want string
		more             map[string]string
	}{
		{name: "self closing", page: `<FormContact />`, want: `<form data-design="contact"></form>`},
		{name: "a pair", page: `<FormContact>gone</FormContact>`, want: `<form data-design="contact"></form>`},
		{name: "two words", page: `<FormQuoteRequest />`, want: `<form data-design="quote-request"></form>`},
		{name: "a dashed spelling", page: `<FormTop-10 />`, want: `<form data-design="top-10"></form>`},
		{name: "a dotted spelling", page: `<Form.Contact />`, want: `<form data-design="contact"></form>`},
		{name: "attributes", page: `<FormContact class="mt-4" id="say" data-design="other" />`, want: `<form data-design="contact" class="mt-4" id="say"></form>`},
		{name: "a bound attribute", page: `<FormContact :title="site.look" />`, want: `<form data-design="contact" title="a &quot;b&quot; &lt;c&gt;"></form>`},
		{name: "a component wins", page: `<FormContact />`, want: `mine`,
			more: map[string]string{"src/components/form/contact.html": "mine"}},
		{name: "a dashed component wins", page: `<FormContact />`, want: `mine`,
			more: map[string]string{"src/components/form-contact.html": "mine"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, diags := htmlPage(t, site(c.page, c.more))
			requireClean(t, diags)
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestABladeTagNamesAForm(t *testing.T) {
	for _, root := range []string{"src/", "resources/"} {
		entry := root + "pages/index.blade.php"
		res := Compile(vfs.Mem{
			entry:                       `<x-form-contact class="a"/><x-form.contact></x-form.contact>`,
			root + "forms/contact.json": `{}`,
		}, []string{entry}, Options{})
		requireClean(t, res.Diagnostics)
		want := `<form data-design="contact" class="a"></form><form data-design="contact"></form>`
		if got := res.Files["index.html"]; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
		if deps := strings.Join(res.Deps["index.html"], " "); !strings.Contains(deps, root+"forms/contact.json") {
			t.Errorf("the form is not a dependency: %s", deps)
		}
	}
}

func TestAFormThatIsNotThereIsAnErrorThatNamesIt(t *testing.T) {
	res := compileHTML(t, map[string]string{"src/pages/index.html": "<main>\n<FormContat />"})
	if len(res.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v", res.Diagnostics)
	}
	d := res.Diagnostics[0]
	if d.Kind != KindError || d.Line != 2 || !strings.HasPrefix(d.Message, "form <FormContat> not found — looked for src/forms/contat.json") {
		t.Errorf("diagnostic = %+v", d)
	}
	want := []string{"src/pages/index.html", "src/components/form/contat.html", "src/components/form/contat.blade.php",
		"src/components/form-contat.html", "src/components/form-contat.blade.php", "src/forms/contat.json"}
	if got := res.Deps["index.html"]; !reflect.DeepEqual(got, want) {
		t.Errorf("deps = %v", got)
	}
}

func TestNamesThatOnlyLookLikeForms(t *testing.T) {
	for _, page := range []string{`<Form />`, `<Formula />`, `<FormsContact />`} {
		_, diags := htmlPage(t, map[string]string{"src/pages/index.html": page, "src/forms/contact.json": `{}`})
		if len(diags) != 1 || !strings.HasPrefix(diags[0].Message, "component <") {
			t.Errorf("%s: %+v", page, diags)
		}
	}
}

func TestLintSaysWhatAFormTagHides(t *testing.T) {
	lint := func(page string, more ...string) []Diagnostic {
		files := vfs.Mem{"src/pages/index.html": page, "src/forms/contact.json": `{}`}
		for _, p := range more {
			files[p] = "x"
		}
		return Analyze(files, []string{"src/pages/index.html"})
	}
	if got := lint("<FormContact class=\"a\" />\n<FormContact>\n</FormContact>"); len(got) != 0 {
		t.Errorf("clean tags warned: %+v", got)
	}
	if got := lint(`<FormContact><p>Hi</p></FormContact>`); len(got) != 1 || !strings.Contains(got[0].Message, "not printed") {
		t.Errorf("content: %+v", got)
	}
	if got := lint(`<FormContact />`, "src/components/form-contact.html"); len(got) != 1 || !strings.Contains(got[0].Message, "not src/forms/contact.json") {
		t.Errorf("two files: %+v", got)
	}
}

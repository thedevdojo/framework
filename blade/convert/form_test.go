package convert

import (
	"testing"

	"github.com/thedevdojo/framework/blade/render"
	"github.com/thedevdojo/framework/vfs"
)

func TestAFormTagIsConvertedBothWays(t *testing.T) {
	const form = "src/forms/quote-request.json"
	html := vfs.Mem{form: `{}`, "src/pages/index.html": `<FormQuoteRequest class="a" />`}
	blade := vfs.Mem{form: `{}`, "src/pages/index.blade.php": `<x-form-quote-request class="a" />`}

	for _, c := range []struct {
		from     vfs.Mem
		to       Syntax
		path, at string
	}{
		{html, Blade, "src/pages/index.blade.php", blade["src/pages/index.blade.php"]},
		{blade, Studio, "src/pages/index.html", html["src/pages/index.html"]},
	} {
		res := Site(c.from, c.to, render.Options{})
		if len(res.Problems) != 0 {
			t.Fatalf("%s: %+v", c.to, res.Problems)
		}
		if got := res.Files[c.path]; got != c.at {
			t.Errorf("%s: got %q, want %q", c.to, got, c.at)
		}
	}
}

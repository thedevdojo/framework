package render

import (
	"github.com/thedevdojo/framework/blade/ast"
	"github.com/thedevdojo/framework/blade/expr"
	"github.com/thedevdojo/framework/blade/scanner"
	"github.com/thedevdojo/framework/site"
)

// FormAttribute is what the tag a form renders to carries: the form's key.
// DevDojo draws the form into that tag when it hands the page out.
const FormAttribute = "data-design"

// formFile is the form a component tag names when no component of that name
// exists: <FormContact /> and <x-form-contact /> are src/forms/contact.json.
func formFile(layout site.Layout, node *ast.Component) (path, key string, ok bool) {
	for _, base := range componentBases(node) {
		if path, key, ok = layout.FormFile(base); ok {
			return path, key, true
		}
	}
	return "", "", false
}

// renderForm writes the tag a form is drawn into, and reports whether the
// component tag names one. The engine does not draw the form itself: what it
// asks is a JSON file only its host knows how to draw, so the tag is empty, and
// whatever was written between the component's tags is not printed.
//
// The file is a dependency whether or not it is there, as a component's is.
func (r *renderer) renderForm(node *ast.Component) bool {
	path, key, ok := formFile(r.ctx.siteLayout(), node)
	if !ok {
		return false
	}
	r.ctx.deps.add(path)
	if _, exists := r.ctx.fs.Read(path); !exists {
		return false
	}

	// The attributes are printed as a component prints {attributes}: bound ones
	// evaluated where the tag stands. Which form it is, is the tag's to say.
	attrs := make([]scanner.Attr, 0, len(node.Attrs))
	for _, a := range node.Attrs {
		if a.Name != FormAttribute {
			attrs = append(attrs, a)
		}
	}
	extra := ""
	if len(attrs) > 0 {
		if bag, isBag := buildComponentScope(r, propSet{}, attrs, "", nil)["attributes"].(*expr.AttrBag); isBag {
			text, err := bag.HTMLString()
			if err != nil {
				r.diagExprError(err, node.P)
			} else if text != "" {
				extra = " " + text
			}
		}
	}
	r.sb.WriteString("<form " + FormAttribute + "=\"" + key + "\"" + extra + "></form>")
	return true
}

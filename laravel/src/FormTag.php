<?php

namespace Devdojo\Framework;

use Illuminate\Support\Facades\Blade;
use Illuminate\View\Component;

/**
 * `<x-form-contact />` is the form at src/forms/contact.json, in real Blade as
 * in the engine: it renders to `<form data-design="contact"></form>`, the tag
 * DevDojo draws the form into when it hands a page out.
 *
 * Laravel looks a component up by its name, and a form is not a view. So a tag
 * that names a form, and no component of the site, is rewritten to this one
 * before the view is compiled. A site's own component of the same name wins.
 */
class FormTag extends Component
{
    public const COMPONENT = 'devdojo-framework-form';

    /** Teach Blade the form tags of one site. */
    public static function register(SiteLayout $layout): void
    {
        Blade::component(self::class, self::COMPONENT);
        Blade::prepareStringsForCompilationUsing(fn (string $view) => self::rewrite($view, $layout));
    }

    /** Rewrite the tags of a view's source that name a form. A verbatim block is left as it is. */
    public static function rewrite(string $source, SiteLayout $layout): string
    {
        if (! str_contains($source, 'x-form')) {
            return $source;
        }

        return (string) preg_replace_callback(
            '~@verbatim\b.*?@endverbatim(*SKIP)(*FAIL)|<(/?)x-(form[-.][a-z0-9.-]+)(?=[\s/>])~s',
            function (array $match) use ($layout) {
                $key = self::key($match[2], $layout);

                if ($key === null) {
                    return $match[0];
                }

                return $match[1] === '/' ? '</x-'.self::COMPONENT : '<x-'.self::COMPONENT.' data-design="'.$key.'"';
            },
            $source,
        );
    }

    /** What is between the tags is not printed: the form is drawn there. */
    public function render(): string
    {
        return '<form {{ $attributes }}></form>';
    }

    /** The form a component name means, or null when it means a component or no form is there. */
    private static function key(string $name, SiteLayout $layout): ?string
    {
        $key = str_replace('.', '-', substr($name, strlen('form-')));

        if (preg_match('/^[a-z][a-z0-9-]{0,59}$/', $key) !== 1 || ! is_file($layout->formsDir().'/'.$key.'.json')) {
            return null;
        }

        return is_file($layout->componentsDir().'/'.str_replace('.', '/', $name).'.blade.php') ? null : $key;
    }
}

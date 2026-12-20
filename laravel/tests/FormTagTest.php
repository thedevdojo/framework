<?php

namespace Devdojo\Framework\Tests;

use Devdojo\Framework\FormTag;
use Devdojo\Framework\SiteLayout;
use Illuminate\Filesystem\Filesystem;
use PHPUnit\Framework\TestCase;

class FormTagTest extends TestCase
{
    private string $site;

    protected function setUp(): void
    {
        $this->site = sys_get_temp_dir().'/framework-forms-'.uniqid();

        foreach (['src/pages/index.blade.php', 'src/components/form-mine.blade.php', 'src/forms/contact.json', 'src/forms/mine.json'] as $file) {
            @mkdir(dirname("{$this->site}/$file"), 0755, true);
            file_put_contents("{$this->site}/$file", 'x');
        }
    }

    protected function tearDown(): void
    {
        (new Filesystem)->deleteDirectory($this->site);
    }

    public function test_only_a_tag_that_names_a_form_is_rewritten(): void
    {
        $layout = SiteLayout::detect($this->site);
        $tag = 'x-'.FormTag::COMPONENT;

        $this->assertSame(
            "<$tag data-design=\"contact\" class=\"a\"/><$tag data-design=\"contact\"></$tag>",
            FormTag::rewrite('<x-form-contact class="a"/><x-form.contact></x-form.contact>', $layout),
        );

        // A component of the site, a form that is not there, plain text.
        foreach (['<x-form-mine />', '<x-form-gone />', '<x-formula />', '@verbatim<x-form-contact />@endverbatim'] as $left) {
            $this->assertSame($left, FormTag::rewrite($left, $layout));
        }
    }
}

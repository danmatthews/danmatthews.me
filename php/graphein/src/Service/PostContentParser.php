<?php

namespace Intrfce\Graphein\Service;

use League\CommonMark\Environment\Environment;
use League\CommonMark\Extension\CommonMark\CommonMarkCoreExtension;
use League\CommonMark\Extension\FrontMatter\FrontMatterExtension;
use League\CommonMark\Extension\GithubFlavoredMarkdownExtension;
use League\CommonMark\MarkdownConverter;
use Phiki\Adapters\CommonMark\PhikiExtension;
use Phiki\Phiki;

class PostContentParser
{
    public MarkdownConverter $converter;

    public function __construct()
    {
        $environment = new Environment([]);
        $environment->addExtension(new CommonMarkCoreExtension());
        $environment->addExtension(new FrontMatterExtension());
        // Tables, ~~strikethrough~~ (note: single ~tildes~ strike through too),
        // task lists, and bare URLs as links.
        $environment->addExtension(new GithubFlavoredMarkdownExtension());
        // ray.so's "Tailwind" themes. The light theme's colours are inlined and the
        // dark theme's are emitted as --phiki-dark-* variables, which app.css swaps
        // in when the site is in dark mode.
        $themes = dirname(__DIR__, 2).'/resources/phiki-themes';
        $phiki = (new Phiki)
            ->theme('tailwind-light', "{$themes}/tailwind-light.json")
            ->theme('tailwind-dark', "{$themes}/tailwind-dark.json");

        $environment->addExtension(new PhikiExtension(
            theme: ['light' => 'tailwind-light', 'dark' => 'tailwind-dark'],
            phiki: $phiki,
            withGutter: true,
        ));

        $this->converter = new MarkdownConverter($environment);
    }
}

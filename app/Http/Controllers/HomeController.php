<?php

namespace App\Http\Controllers;

use App\Http\Controllers\Concerns\TransformsGrapheinEntries;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;
use Intrfce\Graphein\Data\GrapheinEntry;
use Intrfce\Graphein\Enums\ContentType;
use Intrfce\Graphein\Facades\Graphein;

class HomeController extends Controller
{
    use TransformsGrapheinEntries;

    public function __invoke(Request $request): Response
    {
        // ?type=posts or ?type=links filters the list; anything else shows everything.
        // The singular forms (?type=post / ?type=link) still work for older links.
        $type = match ((string) $request->query("type")) {
            "posts", "post" => ContentType::POST,
            "links", "link" => ContentType::LINK,
            default => null,
        };

        $posts = Inertia::scroll(
            fn() => ($type
                ? Graphein::getPaginatedPostsByType($type)
                : Graphein::getPaginatedPosts())
                ->through(
                    fn(GrapheinEntry $entry) => $this->transformEntry($entry),
                )
                ->withQueryString(),
        );

        return Inertia::render("Index", [
            "posts" => $posts,
            "type" => $type?->value,
            "pageTitle" => "Welcome",
            "intro" => config("site.posts"),
            "bio" => markdown(config("site.home.bio")),
        ]);
    }
}

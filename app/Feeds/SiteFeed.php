<?php

namespace App\Feeds;

use Illuminate\Support\Collection;
use Intrfce\Graphein\Data\GrapheinEntry;
use Intrfce\Graphein\Data\GrapheinLink;
use Intrfce\Graphein\Data\GrapheinPost;
use Intrfce\Graphein\Enums\ContentType;
use Intrfce\Graphein\Facades\Graphein;
use Spatie\Feed\FeedItem;

/**
 * The site's Atom feed (/feed), built from the same Graphein content as the
 * home page: every post and link, newest first.
 */
class SiteFeed
{
    /** @return Collection<int, FeedItem> */
    public static function items(): Collection
    {
        return Graphein::getAllEntries()->map(
            fn (GrapheinEntry $entry) => match ($entry->type) {
                ContentType::POST => self::post($entry->data),
                ContentType::LINK => self::link($entry->data),
            },
        );
    }

    private static function post(GrapheinPost $post): FeedItem
    {
        return self::item()
            // Same id as the old database-backed feed, so readers don't see duplicates.
            ->id($post->id)
            ->title($post->title)
            ->summary($post->excerpt ?? '')
            ->updated($post->date)
            ->link(route('posts.show', ['blog_post' => "{$post->slug}-{$post->id}"]))
            ->category('Post');
    }

    private static function link(GrapheinLink $link): FeedItem
    {
        return self::item()
            ->id($link->url)
            ->title($link->title)
            ->summary($link->description ?: "A link to {$link->root_domain}.")
            ->updated($link->date)
            ->link($link->url)
            ->category('Link');
    }

    private static function item(): FeedItem
    {
        return FeedItem::create()
            ->authorName('Dan Matthews')
            ->authorEmail('dan@danmatthews.me');
    }
}

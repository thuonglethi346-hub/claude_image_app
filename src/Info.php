<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.claude-image.app';

    public static function getInfo(): array
    {
        return [
            'name' => 'claude_image_app',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Claude Image official website backlink helper package.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}

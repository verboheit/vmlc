#!/usr/bin/env python3
"""Apply the site's editorial colour grade and generate responsive WebP variants.

Usage (from vmlc/apps/website):
    python3 scripts/grade-and-resize.py [source-relative-path ...]

Pass source paths (for example `2026/new-photo.jpg`) to process only new or
replaced masters; running with no arguments processes every entry and re-grades
existing files. Masters live in public/assets. The script overwrites the fallback
JPEG with the graded version and writes <name>-<width>.webp variants alongside
it. Pre-crop fixed-ratio assets (for example the 8:3 `competition-2026/volunteers.jpg`)
to their display ratio before running. Requires Pillow.
"""

import sys
from pathlib import Path

from PIL import Image, ImageEnhance, ImageOps

ROOT = Path(__file__).resolve().parent.parent / "public" / "assets"

# (relative path, fallback output path, channel gains, saturation, contrast, brightness, widths)
ASSETS = [
    *[
        (
            f"2026/hero-{name}.jpg",
            f"2026/hero-{name}.jpg",
            (1.01, 0.995, 0.985),
            0.90,
            0.98,
            1.015,
            [480, 800, 1200, 1600],
        )
        for name in ("09915", "09632", "09698", "09777", "00659", "00664")
    ],
    (
        "hero.jpg",
        "hero.jpg",
        (1.02, 1.00, 0.97),
        0.88,
        0.98,
        1.01,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/waitlist.jpg",
        "2026/waitlist.jpg",
        (1.00, 1.00, 0.99),
        0.90,
        0.98,
        1.01,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/support-us.jpg",
        "2026/support-us.jpg",
        (1.02, 1.00, 0.96),
        0.88,
        0.98,
        1.01,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/edition-2026.jpg",
        "2026/edition-2026.jpg",
        (1.01, 0.995, 0.985),
        0.90,
        0.98,
        1.015,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/stages.jpg",
        "2026/stages.jpg",
        (1.01, 0.995, 0.985),
        0.90,
        0.98,
        1.015,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/volunteers-hero.jpg",
        "2026/volunteers-hero.jpg",
        (1.01, 0.995, 0.985),
        0.90,
        0.98,
        1.015,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/volunteers-working.jpg",
        "2026/volunteers-working.jpg",
        (1.01, 0.995, 0.985),
        0.90,
        0.98,
        1.015,
        [480, 800, 1200, 1600],
    ),
    (
        "competition-2026/volunteers.jpg",
        "competition-2026/volunteers.jpg",
        (1.00, 0.99, 0.98),
        0.90,
        0.98,
        1.00,
        [480, 800, 1200, 1600],
    ),
    (
        "2026/partners.jpg",
        "2026/partners.jpg",
        (1.01, 0.995, 0.985),
        0.90,
        0.98,
        1.015,
        [480, 800, 1200, 1600],
    ),
    (
        "editions/2024.jpg",
        "editions/2024.jpg",
        (1.02, 1.00, 0.96),
        0.87,
        0.96,
        1.02,
        [480, 800, 1200, 1600],
    ),
    (
        "editions/2025.jpg",
        "editions/2025.jpg",
        (1.00, 0.99, 0.98),
        0.86,
        0.98,
        1.00,
        [480, 800, 1200, 1600],
    ),
    (
        "tosin.jpg",
        "tosin.jpg",
        (1.01, 0.995, 0.98),
        0.95,
        1.00,
        1.005,
        [280, 480, 700],
    ),
]


def grade(
    image: Image.Image,
    gains: tuple[float, float, float],
    saturation: float,
    contrast: float,
    brightness: float,
) -> Image.Image:
    image = ImageOps.exif_transpose(image).convert("RGB")
    channels = image.split()
    balanced = [
        channel.point(lambda value: min(255, round(value * gain)))
        for channel, gain in zip(channels, gains)
    ]
    image = Image.merge("RGB", balanced)
    image = ImageEnhance.Color(image).enhance(saturation)
    image = ImageEnhance.Contrast(image).enhance(contrast)
    image = ImageEnhance.Brightness(image).enhance(brightness)
    return image


def main() -> None:
    requested = set(sys.argv[1:])
    for source_rel, output_rel, gains, saturation, contrast, brightness, widths in ASSETS:
        if requested and source_rel not in requested:
            continue
        source = ROOT / source_rel
        output = ROOT / output_rel
        if not source.exists():
            raise FileNotFoundError(source)
        image = grade(Image.open(source), gains, saturation, contrast, brightness)
        max_width = max(widths)
        if image.width > max_width:
            image = image.resize(
                (max_width, round(image.height * max_width / image.width)),
                Image.Resampling.LANCZOS,
            )

        output.parent.mkdir(parents=True, exist_ok=True)
        image.save(output, "JPEG", quality=82, optimize=True, progressive=True)

        stem = output.with_suffix("")
        for width in widths:
            height = round(image.height * width / image.width)
            resized = image.resize((width, height), Image.Resampling.LANCZOS)
            resized.save(stem.parent / f"{stem.name}-{width}.webp", "WEBP", quality=78, method=6)
            print(f"wrote {stem.parent.name}/{stem.name}-{width}.webp")

        if source != output:
            source.unlink()
        print(f"wrote {output.relative_to(ROOT)}")


if __name__ == "__main__":
    main()
